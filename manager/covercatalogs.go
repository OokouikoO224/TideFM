// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"context"
	"encoding/json"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

const netEaseEndpoint = "https://music.163.com/api/cloudsearch/pc?"
const audioDBEndpoint = "https://www.theaudiodb.com/api/v1/json/123/"

var netEaseArt = regexp.MustCompile(`^https?://(p[0-9]{1,3}\.music\.126\.net/[A-Za-z0-9_-]{22}==/[0-9]{6,22}\.jpg)$`)
var audioDBArt = regexp.MustCompile(`^https://(?:r2|www)\.theaudiodb\.com/images/media/album/thumb/[a-zA-Z0-9_-]{1,128}\.(?:jpg|png)$`)

type netEaseSongs struct {
	Code   int
	Result *struct {
		Songs []struct {
			Name string
			Ar   []struct{ Name string }
			Dt   int64
			Al   struct {
				ID           int64
				Name, PicURL string
			}
		}
	}
}

func (p *coverProvider) searchNetEase(ctx context.Context, q coverQuery) (coverCandidate, []byte, error) {
	var none coverCandidate
	// Only a text search for a recording. No logged-in requests or music URLs.
	endpoint := netEaseEndpoint + "s=" + url.QueryEscape(searchTerms(q)) + "&type=1&offset=0&limit=15"
	b, err := p.fetch(ctx, endpoint, "application/json", 1<<20)
	if err != nil {
		return none, nil, err
	}
	var result netEaseSongs
	if json.Unmarshal(b, &result) != nil || result.Code != 200 || result.Result == nil || len(result.Result.Songs) > 100 {
		return none, nil, errCoverNetwork
	}
	var candidates []coverCandidate
	urls := make(map[string]string)
	for _, row := range result.Result.Songs {
		if row.Al.ID <= 0 || row.Al.Name == "" || row.Dt <= 0 || len(row.Ar) == 0 || row.Ar[0].Name == "" {
			continue
		}
		id := strconv.FormatInt(row.Al.ID, 10)
		// Keep all credited artists for exact collaborations while allowing a
		// track tagged with just the primary performer.
		artists := make([]string, 0, len(row.Ar))
		for _, a := range row.Ar {
			if a.Name != "" {
				artists = append(artists, a.Name)
			}
		}
		candidates = append(candidates, coverCandidate{Title: row.Name, Artist: strings.Join(artists, " & "), Album: row.Al.Name, ReleaseID: id, Seconds: float64(row.Dt) / 1000})
		if parts := netEaseArt.FindStringSubmatch(row.Al.PicURL); parts != nil {
			// Some entries still advertise http. Always use the approved HTTPS CDN.
			urls[id] = "https://" + parts[1] + "?param=500y500"
		}
	}
	chosen, ok := chooseCover(q, candidates)
	if !ok {
		return none, nil, nil
	}
	u := urls[chosen.ReleaseID]
	if u == "" {
		return none, nil, errCoverData
	}
	img, err := p.downloadCover(ctx, u)
	return chosen, img, err
}

type audioDBRecord struct {
	IDAlbum                                                   string
	StrArtist, StrTrack, StrAlbum, IntDuration, StrAlbumThumb string
}

func (p *coverProvider) searchAudioDB(ctx context.Context, q coverQuery) (coverCandidate, []byte, error) {
	var none coverCandidate
	title := q.Title
	if q.Version != "" {
		title += " (" + q.Version + ")"
	}
	b, err := p.fetch(ctx, audioDBEndpoint+"searchtrack.php?"+url.Values{"s": {q.Artist}, "t": {title}}.Encode(), "application/json", 1<<20)
	if err != nil {
		return none, nil, err
	}
	var result struct{ Track json.RawMessage }
	var tracks []audioDBRecord
	if json.Unmarshal(b, &result) != nil || json.Unmarshal(result.Track, &tracks) != nil || len(tracks) > 100 {
		return none, nil, errCoverNetwork
	}
	var candidates []coverCandidate
	for _, t := range tracks {
		id, e := strconv.ParseUint(t.IDAlbum, 10, 63)
		ms, d := strconv.ParseUint(t.IntDuration, 10, 40)
		if e != nil || id == 0 || d != nil || ms == 0 || t.StrAlbum == "" {
			continue
		}
		candidates = append(candidates, coverCandidate{Title: t.StrTrack, Artist: t.StrArtist, Album: t.StrAlbum, Seconds: float64(ms) / 1000, ReleaseID: strconv.FormatUint(id, 10)})
	}
	chosen, ok := chooseCover(q, candidates)
	if !ok {
		return none, nil, nil
	}
	// A track thumbnail is not necessarily its album cover. Resolve the
	// matched album by numeric ID, verify both fields again and take its front.
	if err = p.pace(ctx, "audiodb"); err != nil {
		return none, nil, err
	}
	b, err = p.fetch(ctx, audioDBEndpoint+"album.php?m="+chosen.ReleaseID, "application/json", 1<<20)
	if err != nil {
		return none, nil, err
	}
	var albums struct{ Album []audioDBRecord }
	if json.Unmarshal(b, &albums) != nil || len(albums.Album) > 100 {
		return none, nil, errCoverNetwork
	}
	for _, album := range albums.Album {
		if album.IDAlbum != chosen.ReleaseID || coverKey(album.StrAlbum) != coverKey(chosen.Album) || coverKey(album.StrArtist) != coverKey(chosen.Artist) {
			continue
		}
		if album.StrAlbumThumb == "" {
			continue
		}
		if !audioDBArt.MatchString(album.StrAlbumThumb) {
			return none, nil, errCoverData
		}
		img, err := p.downloadCover(ctx, album.StrAlbumThumb)
		return chosen, img, err
	}
	return none, nil, nil
}
