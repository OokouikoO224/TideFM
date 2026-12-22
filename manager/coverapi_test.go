// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"image/jpeg"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// No production catalog or music files are used in this suite.
type artRoundTrip func(*http.Request) (*http.Response, error)

func (f artRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func artReply(data []byte) (*http.Response, error) {
	return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(data)), Header: http.Header{}}, nil
}

const testCDN = "https://e-cdns-images.dzcdn.net/images/cover/0123456789abcdef0123456789abcdef/500x500-000000-80-0-0.jpg"
const testSearch = `{"data":[{"title":"Waves (Ocean Remix)","artist":{"name":"Tide"},"duration":180,"album":{"id":123,"title":"Island EP","cover_big":"` + testCDN + `"}}]}`

func prepareCoverAPI(t *testing.T) (*testAPI, Track, string) {
	t.Helper()
	languageSandbox(t)
	api := newTestAPI(t)
	api.selectRunner(t)
	api.json(t, "POST", "install", nil, nil)
	var id struct{ ID string }
	api.json(t, "POST", "upload?name=Tide+-+Waves+%28Ocean+Remix%29.wav", probeTestWave(2), &id)
	var rows []Track
	api.json(t, "GET", "tracks", nil, &rows)
	if len(rows) != 1 || rows[0].ID != id.ID {
		t.Fatal(rows)
	}
	song := api.app.byID[id.ID]
	song.Title, song.Artist, song.Album, song.Seconds = "Waves", "Tide", "Island EP", 180.32
	api.app.byID[song.ID] = song
	return api, song, "fill-cover?id=" + song.ID + "&online=1"
}
func TestCoverAPIAndPreference(t *testing.T) {
	api, song, route := prepareCoverAPI(t)
	png, err := stationPreset("pulse")
	appOK(t, err)
	calls := 0
	api.app.provider.transport = artRoundTrip(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Method != "GET" || r.Body != nil || r.Header.Get("X-Runner") != "" || r.Header.Get("Cookie") != "" {
			t.Fatal("unexpected private request fields")
		}
		switch r.URL.String() {
		case coverSearch + "limit=25&q=Tide+Waves+Ocean+Remix":
			return artReply([]byte(testSearch))
		case testCDN:
			return artReply(append(png, "test trailer"...))
		}
		t.Fatal("unexpected endpoint or fields", r.URL)
		return nil, errCoverData
	})
	stale := api.request("POST", route, nil)
	stale.Header.Del("X-Runner")
	api.send(t, stale, 400)
	api.send(t, api.request("POST", "covers", []byte(`{"Online":null}`)), 400)
	var settings coverPreference
	var result coverResult
	api.json(t, "GET", "covers", nil, &settings)
	if !settings.Online {
		t.Fatal("missing default")
	}
	api.json(t, "POST", "covers", []byte(`{"Online":false}`), &settings)
	newTestAPI(t).json(t, "GET", "covers", nil, &settings)
	if settings.Online {
		t.Fatal("opt-out lost")
	}
	for _, enable := range []bool{false, true} {
		if enable {
			api.json(t, "POST", "covers", []byte(`{"Online":true}`), &settings)
		}
		testRoute := route
		if enable {
			testRoute = strings.Replace(route, "online=1", "online=0", 1)
		}
		api.json(t, "POST", testRoute, nil, &result)
		if result.Status != "skipped" || calls != 0 {
			t.Fatal("lookup without both permissions")
		}
	}
	api.json(t, "POST", route, nil, &result)
	if calls != 2 || result.Status != "online" || result.Match != "Waves (Ocean Remix) · Island EP" || result.Provider != "Deezer" {
		t.Fatal(result, calls)
	}
	img := api.send(t, api.request("GET", "cover?id="+song.ID, nil), 200).Body.Bytes()
	_, err = jpeg.Decode(bytes.NewReader(img))
	appOK(t, err)
	if bytes.Contains(img, []byte("test trailer")) {
		t.Fatal("trailing data retained")
	}
	api.json(t, "POST", route, nil, &result)
	if calls != 2 || result.Status != "existing" || result.Source != "online" {
		t.Fatal(result, calls)
	}
	appOK(t, os.WriteFile(filepath.Join(filepath.Dir(prefs()), onlinePreference), []byte("invalid"), 0600))
	if online, _ := readCoverOptions(); online {
		t.Fatal("bad preferences must opt out")
	}
}

func TestCoverLookupConcurrentEdits(t *testing.T) {
	for _, action := range []string{"manual", "opt-out", "abort", "rescan-and-park"} {
		t.Run(action, func(t *testing.T) {
			api, song, route := prepareCoverAPI(t)
			png, err := stationPreset("pulse")
			appOK(t, err)
			started, release := make(chan struct{}), make(chan struct{})
			api.app.provider.transport = artRoundTrip(func(r *http.Request) (*http.Response, error) {
				if r.URL.String() == testCDN {
					return artReply(png)
				}
				close(started)
				select {
				case <-r.Context().Done():
					return nil, r.Context().Err()
				case <-release:
					return artReply([]byte(testSearch))
				}
			})
			ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
			defer cancel()
			req := api.request("POST", route, nil).WithContext(ctx)
			done := make(chan struct{})
			rec := httptest.NewRecorder()
			go func() { defer close(done); api.handler.ServeHTTP(rec, req) }()
			select {
			case <-started:
			case <-ctx.Done():
				t.Fatal("no request started")
			}
			switch action {
			case "manual":
				api.json(t, "POST", "attach?id="+song.ID+"&kind=cover", png, nil)
				close(release)
			case "opt-out":
				var s coverPreference
				api.json(t, "POST", "covers", []byte(`{"Online":false}`), &s)
			case "abort":
				cancel()
			case "rescan-and-park":
				api.json(t, "POST", "toggle?id="+song.ID, nil, nil)
				var rows []Track
				api.json(t, "GET", "tracks", nil, &rows)
				close(release)
			}
			select {
			case <-done:
			case <-time.After(time.Second):
				t.Fatal("lookup did not finish")
			}
			var result coverResult
			appOK(t, json.Unmarshal(rec.Body.Bytes(), &result))
			row := appOnlyTrack(t, api.app.root)
			if action == "manual" {
				if result.Source != "manual" || row.CoverSource != "manual" {
					t.Fatal(result, row)
				}
			} else if row.Cover != "" || result.Status != "skipped" {
				t.Fatal(result, row)
			}
		})
	}
}

func TestCoverProviderBoundaries(t *testing.T) {
	for _, test := range []struct {
		name, body string
		want       error
	}{
		{"no-result", `{"data":[]}`, nil},
		{"provider-failure", `{"error":{"code":4}}`, errCoverNetwork},
		{"too-large", strings.Repeat(" ", (1<<20)+1), errCoverNetwork},
		{"invalid-domain", strings.Replace(testSearch, testCDN, "https://example.invalid/image.jpg", 1), errCoverData},
		{"invalid-image", testSearch, errCoverData},
		{"redirect", "", errCoverNetwork},
	} {
		t.Run(test.name, func(t *testing.T) {
			calls := 0
			p := coverProvider{transport: artRoundTrip(func(r *http.Request) (*http.Response, error) {
				calls++
				if r.URL.String() == testCDN {
					return artReply([]byte("invalid"))
				}
				if r.URL.Host != "api.deezer.com" {
					t.Fatal("followed unsafe link")
				}
				res, _ := artReply([]byte(test.body))
				if test.name == "redirect" {
					res.StatusCode = 302
					res.Header.Set("Location", "https://example.invalid/")
				}
				return res, nil
			})}
			q := coverQuery{Artist: "Tide", Title: "Waves", Version: "Ocean Remix", Seconds: 180}
			_, b, err := p.lookup(context.Background(), q, []string{"deezer"})
			if err != test.want || b != nil {
				t.Fatal("unexpected lookup", err)
			}
			if err == errCoverNetwork {
				_, _, err = p.lookup(context.Background(), q, []string{"deezer"})
				if calls != 1 || err != errCoverNetwork {
					t.Fatal("failed cooldown")
				}
			}
		})
	}
}
