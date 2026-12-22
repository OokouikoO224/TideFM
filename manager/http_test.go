// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
)

// Exercise the same HTTP handler as the browser, without opening a port,
// launching an application, or reading/writing the user's saved preferences.
const testHost = "127.0.0.1:54321"

type testAPI struct {
	app     *app
	handler http.Handler
	prefix  string
	runner  string
}

func testPrefix() string {
	var key [24]byte
	rand.Read(key[:])
	return "/" + hex.EncodeToString(key[:]) + "/"
}

func newTestAPI(t *testing.T) *testAPI {
	t.Helper()
	a := &app{quit: make(chan struct{}, 1)}
	t.Cleanup(func() {
		if a.root != nil {
			a.root.Close()
		}
	})
	prefix := testPrefix()
	return &testAPI{app: a, handler: a.handler(testHost, prefix), prefix: prefix}
}

func (api *testAPI) selectRunner(t *testing.T) {
	t.Helper()
	root := appSandbox(t)
	appOK(t, api.app.use(filepath.Join(root.Name(), "vodka.exe"), false))
	api.runner = base64.StdEncoding.EncodeToString([]byte(root.Name()))
}

func (api *testAPI) request(method, route string, data []byte) *http.Request {
	r := httptest.NewRequest(method, "http://"+testHost+api.prefix+route, bytes.NewReader(data))
	if method == "POST" {
		r.Header.Set("Origin", "http://"+testHost)
		r.Header.Set("X-Tide", "manager")
		r.Header.Set("X-Runner", api.runner)
	}
	return r
}

func (api *testAPI) send(t *testing.T, r *http.Request, want int) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	api.handler.ServeHTTP(w, r)
	if w.Code != want {
		t.Fatalf("%s %s returned %d, want %d: %.300s", r.Method, r.URL.Path, w.Code, want, w.Body.Bytes())
	}
	return w
}

func (api *testAPI) json(t *testing.T, method, route string, body []byte, out any) {
	t.Helper()
	w := api.send(t, api.request(method, route, body), http.StatusOK)
	if !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("%s expected JSON, got %v", route, w.Header())
	}
	if out == nil {
		var reply struct{ OK bool }
		appOK(t, json.Unmarshal(w.Body.Bytes(), &reply))
		if !reply.OK {
			t.Fatalf("%s failed: %s", route, w.Body.String())
		}
		return
	}
	appOK(t, json.Unmarshal(w.Body.Bytes(), out))
}

func TestHTTPGuards(t *testing.T) {
	api := newTestAPI(t)
	var st Status
	api.json(t, "GET", "state", nil, &st)
	if st.Dir != "" || st.Installed {
		t.Fatalf("unexpected initial state %+v", st)
	}
	api.send(t, api.request("POST", "install", nil), 400)
	api.selectRunner(t)
	api.json(t, "GET", "state", nil, &st)
	if st.Dir != api.app.root.Name() || !st.Vise || st.Installed {
		t.Fatalf("unexpected selected state %+v", st)
	}

	for _, tc := range []struct {
		name   string
		change func(*http.Request)
		status int
	}{
		{"wrong_host", func(r *http.Request) { r.Host = "127.0.0.1:54322" }, 404},
		{"no_prefix", func(r *http.Request) { r.URL.Path = "/install" }, 404},
		{"different_session", func(r *http.Request) { r.URL.Path = testPrefix() + "install" }, 404},
		{"prefix_boundary", func(r *http.Request) { r.URL.Path = strings.TrimSuffix(api.prefix, "/") + "extra/install" }, 404},
		{"cross_origin", func(r *http.Request) { r.Header.Set("Origin", "http://localhost:54321") }, 404},
		{"null_origin", func(r *http.Request) { r.Header.Set("Origin", "null") }, 404},
		{"no_tide", func(r *http.Request) { r.Header.Del("X-Tide") }, 403},
		{"wrong_tide", func(r *http.Request) { r.Header.Set("X-Tide", "wrong") }, 403},
		{"no_runner", func(r *http.Request) { r.Header.Del("X-Runner") }, 400},
		{"plain_path", func(r *http.Request) { r.Header.Set("X-Runner", st.Dir) }, 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := api.request("POST", "install", nil)
			tc.change(r)
			api.send(t, r, tc.status)
			if exists(api.app.root, plugin) {
				t.Fatal("rejected request installed a plugin")
			}
		})
	}
	stale := api.request("POST", "install", nil)
	api.selectRunner(t)
	w := api.send(t, stale, 400)
	var problem struct{ Error string }
	appOK(t, json.Unmarshal(w.Body.Bytes(), &problem))
	if problem.Error == "" || exists(api.app.root, plugin) {
		t.Fatal("stale tab was not rejected cleanly")
	}
	api.json(t, "POST", "install", nil, nil)
	api.json(t, "GET", "state", nil, &st)
	if !st.Installed || st.Other || st.Dir != api.app.root.Name() {
		t.Fatalf("installation failed: %+v", st)
	}
}

func TestHTTPMusic(t *testing.T) {
	api := newTestAPI(t)
	api.selectRunner(t)
	api.send(t, api.request("POST", "sample", nil), 400)
	api.json(t, "POST", "install", nil, nil)
	var tracks []Track
	api.json(t, "GET", "tracks", nil, &tracks)
	if len(tracks) != 0 {
		t.Fatal("expected empty library")
	}

	var demo, song struct{ ID string }
	api.json(t, "POST", "sample", nil, &demo)
	name := "夜晚 + 海岸 & FM.WAV"
	upload := "upload?name=" + url.QueryEscape(name)
	wave := probeTestWave(2)
	api.send(t, api.request("POST", "upload?name=..%2Funsafe.wav", wave), 400)
	api.send(t, api.request("POST", upload, []byte("invalid audio")), 400)
	api.json(t, "POST", upload, wave, &song)
	api.send(t, api.request("POST", upload, wave), 400)
	api.json(t, "GET", "tracks", nil, &tracks)
	if len(tracks) != 2 || song.ID == demo.ID {
		t.Fatalf("unexpected library %+v", tracks)
	}
	byID := map[string]Track{}
	for _, tr := range tracks {
		if tr.Issue != "" || !tr.Owned || !tr.On || tr.Seconds <= 0 {
			t.Fatalf("unplayable track %+v", tr)
		}
		byID[tr.ID] = tr
	}
	if byID[song.ID].File != name || byID[song.ID].Channels != 2 || byID[demo.ID].File != "海岸试音.mp3" {
		t.Fatalf("metadata mismatch %+v", tracks)
	}
	for _, tc := range []struct {
		id, mime string
		data     []byte
	}{
		{demo.ID, "audio/mpeg", sample}, {song.ID, "audio/wav", wave},
	} {
		route := "audio?id=" + tc.id
		r := api.request("GET", route, nil)
		r.Header.Set("Range", "bytes=8-31")
		w := api.send(t, r, 206)
		if w.Header().Get("Content-Type") != tc.mime || w.Header().Get("Content-Range") != fmt.Sprintf("bytes 8-31/%d", len(tc.data)) || !bytes.Equal(w.Body.Bytes(), tc.data[8:32]) {
			t.Fatalf("bad preview range for %s: %v %x", tc.id, w.Header(), w.Body.Bytes())
		}
		r = api.request("GET", route, nil)
		r.Header.Set("Range", fmt.Sprintf("bytes=%d-", len(tc.data)))
		api.send(t, r, 416)
	}
	api.send(t, api.request("GET", "audio?id=..%2Fvodka.exe", nil), 404)
	lyrics := []byte("[00:00.00]海边\n")
	api.json(t, "POST", "attach?kind=lyrics&id="+song.ID, lyrics, nil)
	api.json(t, "GET", "tracks", nil, &tracks)
	w := api.send(t, api.request("GET", "lyrics?id="+song.ID, nil), 200)
	if !bytes.Equal(w.Body.Bytes(), lyrics) {
		t.Fatal("lyrics changed in transit")
	}
	api.json(t, "POST", "toggle?id="+song.ID, nil, nil)
	api.send(t, api.request("GET", "audio?id="+song.ID, nil), 404)
	api.send(t, api.request("POST", "toggle?id="+song.ID, nil), 400)
	api.json(t, "GET", "tracks", nil, &tracks)
	if len(tracks) != 2 || tracks[0].On == tracks[1].On {
		t.Fatalf("toggle failed %+v", tracks)
	}
	api.json(t, "POST", "toggle?id="+song.ID, nil, nil)
	api.json(t, "GET", "tracks", nil, &tracks)
	if len(tracks) != 2 || !tracks[0].On || !tracks[1].On {
		t.Fatalf("restore failed %+v", tracks)
	}
	api.selectRunner(t)
	api.send(t, api.request("GET", "audio?id="+demo.ID, nil), 404)
}
