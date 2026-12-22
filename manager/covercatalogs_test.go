// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"context"
	"image/jpeg"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const cloudTestArt = "p2.music.126.net/abcdefghijklmnopqrstuv==/12345678901234.jpg"
const cloudTestResult = `{"code":200,"result":{"songs":[
 {"name":"Waves","ar":[{"name":"Tide"}],"dt":180000,"al":{"id":83,"name":"Waves EP","picUrl":"https://example.invalid/studio.jpg"}},
 {"name":"Waves (Ocean Remix)","ar":[{"name":"Tide"},{"name":"Ocean"}],"dt":180340,"al":{"id":84,"name":"Waves (Ocean Remix)","picUrl":"https://example.invalid/single.jpg"}},
 {"name":"Waves (Ocean Remix)","ar":[{"name":"Tide"},{"name":"Ocean"}],"dt":180340,"al":{"id":85,"name":"Waves","picUrl":"http://` + cloudTestArt + `"}}]}}`

func TestCoverFallbackAndAttribution(t *testing.T) {
	for _, why := range []string{"empty", "invalid-image", "throttled", "unavailable", "disabled"} {
		t.Run(why, func(t *testing.T) {
			api, song, route := prepareCoverAPI(t)
			song.Album = "Waves EP"
			api.app.byID[song.ID] = song
			png, err := stationPreset("pulse")
			appOK(t, err)
			var providers []string
			api.app.provider.transport = artRoundTrip(func(req *http.Request) (*http.Response, error) {
				if req.Method != "GET" || req.Body != nil || req.URL.Scheme != "https" || req.Header.Get("X-Runner") != "" {
					t.Fatal("unsafe request", req.URL)
				}
				providers = append(providers, req.URL.Host)
				switch req.URL.Host {
				case "api.deezer.com":
					switch why {
					case "empty":
						return artReply([]byte(`{"data":[]}`))
					case "invalid-image":
						return artReply([]byte(strings.Replace(testSearch, "Island EP", "Waves EP", 1)))
					case "throttled":
						r, _ := artReply(nil)
						r.StatusCode = 429
						return r, nil
					case "unavailable":
						return nil, errCoverNetwork
					}
				case "e-cdns-images.dzcdn.net":
					return artReply([]byte("broken"))
				case "music.163.com":
					if req.URL.Query().Get("s") != "Tide Waves Ocean Remix" || len(req.URL.Query()) != 4 {
						t.Fatal(req.URL)
					}
					return artReply([]byte(cloudTestResult))
				case "p2.music.126.net":
					if req.URL.String() != "https://"+cloudTestArt+"?param=500y500" {
						t.Fatal(req.URL)
					}
					return artReply(png)
				}
				t.Fatal("unexpected lookup", req.URL)
				return nil, errCoverNetwork
			})
			if why == "disabled" {
				var prefs coverPreference
				api.json(t, "POST", "covers", []byte(`{"Online":true,"Sources":["netease"]}`), &prefs)
			}
			var result coverResult
			api.json(t, "POST", route, nil, &result)
			if result.Status != "online" || result.Provider != "NetEase Cloud Music" || result.Match != "Waves (Ocean Remix) · Waves" {
				t.Fatal(result)
			}
			if (why == "disabled") != (providers[0] == "music.163.com") {
				t.Fatal(providers)
			}
			if why == "throttled" && time.Until(api.app.provider.windows["deezer"].retry) < 50*time.Second {
				t.Fatal("short throttle window")
			}
			rows := []Track{}
			api.json(t, "GET", "tracks", nil, &rows)
			if len(rows) != 1 || rows[0].Provider != result.Provider || rows[0].CoverSource != "online" {
				t.Fatal(rows)
			}
			before := len(providers)
			api.json(t, "POST", route, nil, &result)
			if result.Status != "existing" || result.Provider != rows[0].Provider || len(providers) != before {
				t.Fatal(result, providers)
			}
			api.json(t, "POST", "attach?kind=cover&id="+song.ID, png, nil)
			if tr := appOnlyTrack(t, api.app.root); tr.Provider != "" || tr.CoverSource != "manual" {
				t.Fatal("stale attribution", tr)
			}
		})
	}
}

func TestCoverPreferencesMigration(t *testing.T) {
	dir := filepath.Dir(languageSandbox(t))
	api := newTestAPI(t)
	appOK(t, os.MkdirAll(dir, 0700))
	file := filepath.Join(dir, onlinePreference)
	for _, legacy := range []string{"on\n", "off\n", "invalid", "on\nnetease,netease\n", "on\nunknown\n"} {
		appOK(t, os.WriteFile(file, []byte(legacy), 0600))
		on, sources := readCoverOptions()
		if on != (legacy == "on\n") || !slices.Equal(sources, defaultSources()) {
			t.Fatal(legacy, sources)
		}
	}
	var prefs coverPreference
	api.json(t, "POST", "covers", []byte(`{"Online":true,"Sources":["musicbrainz","netease"]}`), &prefs)
	if len(prefs.Sources) != 4 || prefs.Sources[0].ID != "musicbrainz" || prefs.Sources[2].Enabled {
		t.Fatal(prefs)
	}
	for _, bad := range []string{`[]`, `["external"]`, `["deezer","deezer"]`, `["https://example.invalid"]`} {
		api.send(t, api.request("POST", "covers", []byte(`{"Online":true,"Sources":`+bad+`}`)), 400)
	}
	api.json(t, "POST", "covers", []byte(`{"Online":false}`), &prefs)
	if enabled, ids := readCoverOptions(); enabled || !slices.Equal(ids, []string{"musicbrainz", "netease"}) {
		t.Fatal(enabled, ids)
	}
}

func TestAudioDBAlbum(t *testing.T) {
	png, err := stationPreset("pulse")
	appOK(t, err)
	n := 0
	const art = "https://r2.theaudiodb.com/images/media/album/thumb/album123.jpg"
	p := coverProvider{transport: artRoundTrip(func(req *http.Request) (*http.Response, error) {
		n++
		switch req.URL.String() {
		case audioDBEndpoint + "searchtrack.php?s=Tide&t=Waves+%28Ocean+Remix%29":
			return artReply([]byte(`{"track":[{"strArtist":"Tide","strTrack":"Waves (Ocean Remix)","intDuration":"180000","strAlbum":"Island EP","idAlbum":"123","strTrackThumb":"https://example.invalid/wrong.jpg"}]}`))
		case audioDBEndpoint + "album.php?m=123":
			return artReply([]byte(`{"album":[{"idAlbum":"123","strArtist":"Tide","strAlbum":"Island EP","strAlbumThumb":"` + art + `"}]}`))
		case art:
			return artReply(png)
		}
		t.Fatal(req.URL)
		return nil, errCoverNetwork
	})}
	q := coverQuery{Artist: "Tide", Title: "Waves", Version: "Ocean Remix", Seconds: 180.3, Album: "Island EP"}
	match, data, err := p.lookup(context.Background(), q, []string{"audiodb", "deezer"})
	appOK(t, err)
	if n != 3 || match.ProviderID != "audiodb" {
		t.Fatal(n, match)
	}
	_, err = jpeg.Decode(bytes.NewReader(data))
	appOK(t, err)
}

func TestCoverSourceGuards(t *testing.T) {
	for _, url := range []string{"http://localhost/unsafe.jpg", "https://p1.music.126.net.example.invalid/123.jpg", "https://" + cloudTestArt + "?params=hidden", "https://www.theaudiodb.com/images/media/album/thumb/../escape.jpg", "https://r2.theaudiodb.com.evil.example/images/media/album/thumb/test.jpg"} {
		if audioDBArt.MatchString(url) || netEaseArt.MatchString(url) {
			t.Fatal(url)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	p := coverProvider{transport: artRoundTrip(func(req *http.Request) (*http.Response, error) {
		if req.URL.Host != "api.deezer.com" {
			t.Fatal("searched after cancellation")
		}
		cancel()
		return artReply([]byte(`{"data":[]}`))
	})}
	_, _, err := p.lookup(ctx, coverQuery{Artist: "Tide", Title: "Waves"}, defaultSources())
	if err != context.Canceled {
		t.Fatal(err)
	}
}
