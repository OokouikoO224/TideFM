// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"context"
	"image/jpeg"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

const archiveTestID = "12345678-1234-4567-89ab-123456789abc"
const archiveTestResult = `{"recordings":[{"title":"Waves (Ocean Remix)","length":180000,"score":100,"artist-credit":[{"artist":{"name":"Tide"}}],"releases":[{"id":"` + archiveTestID + `","title":"Island EP","status":"Official"}]}]}`
const archiveTestPath = "mbid-" + archiveTestID + "/mbid-" + archiveTestID + "-123456789_thumb500.jpg"

func TestArchiveCoverChain(t *testing.T) {
	q := coverQuery{Artist: "Tide", Title: "Waves", Version: "Ocean Remix", Album: "Island EP", Seconds: 180.32}
	png, err := stationPreset("pulse")
	appOK(t, err)
	chain := []string{archiveSearchQuery(q), "https://coverartarchive.org/release/" + archiveTestID + "/front-500", "https://archive.org/download/" + archiveTestPath, "https://dn711000.ca.archive.org/0/items/" + archiveTestPath}
	calls := 0
	provider := coverProvider{transport: artRoundTrip(func(req *http.Request) (*http.Response, error) {
		if calls >= len(chain) || req.URL.String() != chain[calls] || req.Method != "GET" || req.Body != nil {
			t.Fatalf("unexpected request: %s", req.URL)
		}
		calls++
		switch calls {
		case 1:
			query := req.URL.Query()
			if len(query) != 3 || query.Get("query") != `recording:"Waves (Ocean Remix)" AND artist:"Tide"` || query.Get("fmt") != "json" || query.Get("limit") != "25" {
				t.Fatal("unexpected fields", query)
			}
			return artReply([]byte(archiveTestResult))
		case 2, 3:
			res, _ := artReply(nil)
			res.StatusCode = 307
			if calls == 3 {
				res.StatusCode = 302
			}
			res.Header.Set("Location", chain[calls])
			return res, nil
		}
		return artReply(append(png, "suffix"...))
	})}
	c, art, err := provider.searchArchive(context.Background(), q)
	appOK(t, err)
	if calls != 4 || c.ReleaseID != archiveTestID || c.Seconds != 180 || bytes.Contains(art, []byte("suffix")) {
		t.Fatal(c, calls)
	}
	_, err = jpeg.Decode(bytes.NewReader(art))
	appOK(t, err)
}

func TestArchiveCoverGuards(t *testing.T) {
	const prefix = "https://archive.org/download/"
	for _, raw := range []string{
		"http://archive.org/download/" + archiveTestPath,
		"https://user@archive.org/download/" + archiveTestPath,
		"https://archive.org:3456/download/" + archiveTestPath,
		"https://archive.org.example.invalid/download/" + archiveTestPath,
		"https://arbitrary.archive.org/0/items/" + archiveTestPath,
		prefix + archiveTestPath + "?next=1",
		prefix + strings.Replace(archiveTestPath, "/", "%2f", 1),
		prefix + strings.ReplaceAll(archiveTestPath, "12345678-", "87654321-"),
		prefix + "../" + archiveTestPath,
		prefix + archiveTestPath + "/../../other",
	} {
		u, err := url.Parse(raw)
		appOK(t, err)
		if archiveRedirectAllowed(u, archiveTestID) {
			t.Fatalf("unsafe redirect: %s", raw)
		}
	}
	qry, err := url.Parse(archiveSearchQuery(coverQuery{Title: `A "song"`, Artist: "潮汐"}))
	appOK(t, err)
	if qry.Query().Get("query") != `recording:"A \"song\"" AND artist:"潮汐"` {
		t.Fatal(qry)
	}
	q := coverQuery{Artist: "Tide", Title: "Waves", Version: "Ocean Remix", Seconds: 180}
	for _, tc := range []struct {
		reply string
		code  int
		want  error
	}{
		{strings.Replace(archiveTestResult, "Ocean Remix", "Live", 1), 0, nil},
		{strings.Replace(archiveTestResult, archiveTestID, "../../evil", 1), 0, nil},
		{strings.Replace(archiveTestResult, "180000", "300000", 1), 0, nil},
		{`{"error":"busy"}`, 0, errCoverNetwork},
		{archiveTestResult, 404, nil},
		{archiveTestResult, 503, errCoverNetwork},
		{archiveTestResult, 302, errCoverNetwork},
		{archiveTestResult, 200, errCoverData},
	} {
		p := coverProvider{transport: artRoundTrip(func(req *http.Request) (*http.Response, error) {
			switch req.URL.Host {
			case "musicbrainz.org":
				return artReply([]byte(tc.reply))
			case "coverartarchive.org":
				if tc.code == 0 {
					t.Fatal("unexpected image lookup")
				}
				resp, _ := artReply([]byte("not an image"))
				resp.StatusCode = tc.code
				resp.Header.Set("Location", "https://example.invalid/bad")
				return resp, nil
			}
			t.Fatal("unsafe redirect followed")
			return nil, errCoverNetwork
		})}
		if _, img, err := p.searchArchive(context.Background(), q); img != nil || err != tc.want {
			t.Fatal(tc, err)
		}
	}
}
