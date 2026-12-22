// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const archiveSearchURL = "https://musicbrainz.org/ws/2/recording/?"

var archiveID = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

type archiveSearchResult struct {
	Recordings []struct {
		Title         string
		Score, Length int
		Video         bool
		Credits       []struct {
			Name, JoinPhrase string
			Artist           struct{ Name string }
		} `json:"artist-credit"`
		Releases []struct{ ID, Title, Status string }
	}
}

// The web service parses Lucene syntax. Keep each search field quoted and
// escape user-provided quotes/backslashes before the normal URL encoding.
func archiveSearchQuery(q coverQuery) string {
	quote := func(s string) string {
		return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
	}
	title := q.Title
	if q.Version != "" {
		title += " (" + q.Version + ")"
	}
	query := "recording:" + quote(title) + " AND artist:" + quote(q.Artist)
	return archiveSearchURL + url.Values{"fmt": {"json"}, "limit": {"25"}, "query": {query}}.Encode()
}

func (p *coverProvider) searchArchive(ctx context.Context, q coverQuery) (coverCandidate, []byte, error) {
	var empty coverCandidate
	raw, err := p.fetch(ctx, archiveSearchQuery(q), "application/json", 2<<20)
	if err != nil {
		return empty, nil, err
	}
	var result archiveSearchResult
	if json.Unmarshal(raw, &result) != nil || result.Recordings == nil || len(result.Recordings) > 100 {
		return empty, nil, errCoverNetwork
	}
	var candidates []coverCandidate
	for _, rec := range result.Recordings {
		if rec.Video || rec.Score < 75 || rec.Score > 100 || len(rec.Credits) == 0 || len(rec.Title) > 1024 || len(rec.Releases) > 250 {
			continue
		}
		var credits strings.Builder
		for _, credit := range rec.Credits {
			name := credit.Name
			if name == "" {
				name = credit.Artist.Name
			}
			credits.WriteString(name)
			credits.WriteString(credit.JoinPhrase)
		}
		if credits.Len() > 1024 {
			continue
		}
		for _, release := range rec.Releases {
			if !archiveID.MatchString(release.ID) || release.Title == "" || len(release.Title) > 1024 || (release.Status != "" && release.Status != "Official") {
				continue
			}
			candidates = append(candidates, coverCandidate{
				Title: rec.Title, Artist: credits.String(), Score: rec.Score, Seconds: float64(rec.Length) / 1000,
				ReleaseID: release.ID, Album: release.Title,
			})
		}
	}
	match, ok := chooseCover(q, candidates)
	if !ok {
		return empty, nil, nil
	}
	data, err := p.archiveFront(ctx, match.ReleaseID)
	if err != nil || len(data) == 0 {
		return empty, nil, err
	}
	return match, data, nil
}

// CAA /front-500 sends a 307 to the Internet Archive, which in turn
// redirects to an item storage host. Follow only that release's JPEG.
var archiveStorage = regexp.MustCompile(`^(?:dn|ia)[0-9]{5,9}[.][a-z]{2}[.]archive[.]org$`)
var archiveItemPath = regexp.MustCompile(`^/[0-9]{1,3}/items/`)
var archiveThumbnail = regexp.MustCompile(`^[0-9]{1,20}_thumb500[.]jpg$`)

func archiveRedirectAllowed(u *url.URL, id string) bool {
	if u.Scheme != "https" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.RawPath != "" || u.Opaque != "" {
		return false
	}
	path := u.Path
	switch {
	case u.Host == "archive.org" && strings.HasPrefix(path, "/download/"):
		path = strings.TrimPrefix(path, "/download/")
	case archiveStorage.MatchString(u.Host):
		prefix := archiveItemPath.FindString(path)
		if prefix == "" {
			return false
		}
		path = strings.TrimPrefix(path, prefix)
	default:
		return false
	}
	prefix := "mbid-" + id + "/mbid-" + id + "-"
	return strings.HasPrefix(path, prefix) && archiveThumbnail.MatchString(strings.TrimPrefix(path, prefix))
}

func (p *coverProvider) archiveFront(ctx context.Context, id string) ([]byte, error) {
	if !archiveID.MatchString(id) {
		return nil, errCoverData
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://coverartarchive.org/release/"+id+"/front-500", nil)
	if err != nil {
		return nil, errCoverNetwork
	}
	req.Header.Set("User-Agent", "TideFM/0.3.3 (https://github.com/OokouikoO224/TideFM)")
	req.Header.Set("Accept", "image/jpeg, image/png")
	client := http.Client{Transport: p.transport, Timeout: 20 * time.Second, CheckRedirect: func(next *http.Request, via []*http.Request) error {
		if len(via) > 3 || !archiveRedirectAllowed(next.URL, id) {
			return http.ErrUseLastResponse
		}
		return nil
	}}
	resp, err := client.Do(req)
	if err != nil {
		return nil, errCoverNetwork
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusTooManyRequests {
		return nil, errCoverLimit
	}
	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, errCoverNetwork
	}
	if resp.ContentLength > stationArtLimit {
		return nil, errCoverData
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, stationArtLimit+1))
	if err != nil {
		return nil, errCoverNetwork
	}
	if len(b) > stationArtLimit {
		return nil, errCoverData
	}
	return cleanCoverImage(b)
}
