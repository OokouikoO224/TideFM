// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/jpeg"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// All connections are made by the local manager. Never use a URL supplied by
// a track or the browser. Each provider validates its own CDN paths.
const coverSearch = "https://api.deezer.com/search?"

var allowedArtwork = regexp.MustCompile(`^https://(?:e-cdns-images|cdn-images)\.dzcdn\.net/images/cover/[a-f0-9]{32}/[0-9]{2,4}x[0-9]{2,4}[-0-9]*\.jpg$`)
var errCoverNetwork = errors.New("cover service unavailable")
var errCoverLimit = errors.New("cover provider rate limit")
var errCoverData = errors.New("invalid image data")

type coverProvider struct {
	transport http.RoundTripper
	init      sync.Once
	gate      chan struct{}
	windows   map[string]coverWindow
	// Share the most recent image across adjacent tracks of an album.
	cachedURL   string
	cachedImage []byte
}
type catalogEntry struct {
	Title    string
	Version  string `json:"title_version"`
	Duration int
	Artist   struct{ Name string }
	Album    struct {
		ID     int64
		Title  string
		Big    string `json:"cover_big"`
		Medium string `json:"cover_medium"`
	}
}
type catalogResponse struct {
	Data  []catalogEntry
	Error *struct{ Code int }
}

func (p *coverProvider) fetch(ctx context.Context, raw, accept string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return nil, errCoverNetwork
	}
	req.Header.Set("User-Agent", "TideFM/0.3.3 (https://github.com/OokouikoO224/TideFM)")
	req.Header.Set("Accept", accept)
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	client := http.Client{Transport: p.transport, Timeout: 12 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	r, err := client.Do(req)
	if err != nil {
		return nil, errCoverNetwork
	}
	defer r.Body.Close()
	if r.StatusCode == http.StatusTooManyRequests {
		return nil, errCoverLimit
	}
	if r.StatusCode != http.StatusOK || r.ContentLength > limit {
		return nil, errCoverNetwork
	}
	data, err := io.ReadAll(io.LimitReader(r.Body, limit+1))
	if err != nil || int64(len(data)) > limit {
		return nil, errCoverNetwork
	}
	return data, nil
}

// A provider may perform more than one request per lookup. Windows are
// independent so a failure or rate limit cannot disable unrelated providers.
type coverWindow struct{ next, retry time.Time }

type coverService struct {
	ID, Name string
	search   func(*coverProvider, context.Context, coverQuery) (coverCandidate, []byte, error)
}

var coverServices = []coverService{
	{"deezer", "Deezer", (*coverProvider).searchDeezer},
	{"netease", "NetEase Cloud Music", (*coverProvider).searchNetEase},
	{"audiodb", "TheAudioDB", (*coverProvider).searchAudioDB},
	{"musicbrainz", "MusicBrainz", (*coverProvider).searchArchive},
}

func coverServiceByID(id string) coverService {
	for _, s := range coverServices {
		if s.ID == id {
			return s
		}
	}
	return coverService{}
}

// The queue is serial within a manager, including across open tabs. Waiting
// for another tab or a service window remains interruptible.
func (p *coverProvider) pace(ctx context.Context, id string) error {
	if p.windows == nil {
		p.windows = make(map[string]coverWindow)
	}
	w := p.windows[id]
	if time.Now().Before(w.retry) {
		return errCoverNetwork
	}
	if delay := time.Until(w.next); delay > 0 {
		timer := time.NewTimer(delay)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
		}
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	gap := time.Second
	if id == "audiodb" {
		gap = 2100 * time.Millisecond
	}
	if id == "musicbrainz" {
		gap = 1100 * time.Millisecond
	}
	w.next = time.Now().Add(gap)
	p.windows[id] = w
	return nil
}

func (p *coverProvider) lookup(ctx context.Context, q coverQuery, sources []string) (coverCandidate, []byte, error) {
	var none coverCandidate
	if q.Artist == "" || q.Title == "" {
		return none, nil, nil
	}
	p.init.Do(func() { p.gate = make(chan struct{}, 1) })
	select {
	case p.gate <- struct{}{}:
		defer func() { <-p.gate }()
	case <-ctx.Done():
		return none, nil, ctx.Err()
	}
	var failure error
	for _, id := range sources {
		service := coverServiceByID(id)
		if service.ID == "" {
			continue
		}
		if err := p.pace(ctx, id); err != nil {
			if ctx.Err() != nil {
				return none, nil, ctx.Err()
			}
			if failure == nil {
				failure = errCoverNetwork
			}
			continue
		}
		// Give each search an independent deadline, including its artwork CDN.
		budget := 22 * time.Second
		if id == "musicbrainz" {
			budget = 32 * time.Second
		}
		child, cancel := context.WithTimeout(ctx, budget)
		c, data, err := service.search(p, child, q)
		if child.Err() != nil {
			err = errCoverNetwork
		}
		cancel()
		if ctx.Err() != nil {
			return none, nil, ctx.Err()
		}
		if err == nil && len(data) > 0 {
			c.ProviderID = id
			return c, data, nil
		}
		if err == errCoverData {
			failure = errCoverData
			continue
		}
		if err != nil {
			w := p.windows[id]
			pause := 15 * time.Second
			if err == errCoverLimit {
				pause = time.Minute
			}
			w.retry = time.Now().Add(pause)
			p.windows[id] = w
			if failure == nil {
				failure = errCoverNetwork
			}
		}
	}
	return none, nil, failure
}

func searchTerms(q coverQuery) string {
	return strings.TrimSpace(q.Artist + " " + q.Title + " " + q.Version)
}

func (p *coverProvider) searchDeezer(ctx context.Context, q coverQuery) (coverCandidate, []byte, error) {
	var empty coverCandidate
	text := searchTerms(q)
	params := url.Values{"q": {text}, "limit": {"25"}}
	b, err := p.fetch(ctx, coverSearch+params.Encode(), "application/json", 1<<20)
	if err != nil {
		return empty, nil, err
	}
	var result catalogResponse
	if json.Unmarshal(b, &result) != nil || result.Error != nil || result.Data == nil || len(result.Data) > 100 {
		return empty, nil, errCoverNetwork
	}
	options := make([]coverCandidate, 0, len(result.Data))
	urls := make(map[string]string)
	for _, r := range result.Data {
		if r.Album.ID <= 0 || r.Duration <= 0 || r.Album.Title == "" {
			continue
		}
		id := strconv.FormatInt(r.Album.ID, 10)
		for _, u := range []string{r.Album.Big, r.Album.Medium} {
			if allowedArtwork.MatchString(u) {
				urls[id] = u
				break
			}
		}
		options = append(options, coverCandidate{Artist: r.Artist.Name, Title: r.Title, Album: r.Album.Title, Version: r.Version, Seconds: float64(r.Duration), ReleaseID: id})
	}
	chosen, ok := chooseCover(q, options)
	if !ok {
		return empty, nil, nil
	}
	u := urls[chosen.ReleaseID]
	if u == "" {
		return empty, nil, errCoverData
	}
	data, err := p.downloadCover(ctx, u)
	return chosen, data, err
}

// Call only after validating the provider-specific host and path.
func (p *coverProvider) downloadCover(ctx context.Context, u string) ([]byte, error) {
	if p.cachedURL == u {
		return p.cachedImage, nil
	}
	b, err := p.fetch(ctx, u, "image/jpeg, image/png", stationArtLimit)
	if err != nil {
		return nil, err
	}
	clean, err := cleanCoverImage(b)
	if err != nil {
		return nil, err
	}
	p.cachedURL, p.cachedImage = u, clean
	return clean, nil
}

func cleanCoverImage(b []byte) ([]byte, error) {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil || (format != "jpeg" && format != "png") || cfg.Width < 32 || cfg.Height < 32 || cfg.Width > 1500 || cfg.Height > 1500 {
		return nil, errCoverData
	}
	img, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, errCoverData
	}
	// Re-encode decoded pixels so provider metadata and any trailing bytes
	// never reach the game's image decoder.
	var clean bytes.Buffer
	if jpeg.Encode(&clean, img, &jpeg.Options{Quality: 94}) != nil || clean.Len() > stationArtLimit {
		return nil, errCoverData
	}
	return clean.Bytes(), nil
}
