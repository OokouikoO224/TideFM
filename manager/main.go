// Tide FM - local music manager for Custom Radio 2.0.1
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

//go:embed ui/*
var web embed.FS

type app struct {
	sync.Mutex
	root     *os.Root
	byID     map[string]Track
	provider coverProvider
	lookups  map[string]context.CancelFunc
	last     atomic.Int64
	quit     chan struct{}
}

func prefs() string {
	d, e := os.UserConfigDir()
	if e != nil {
		return ""
	}
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		d = local
	}
	return filepath.Join(d, "TideFM", "runner.txt")
}
func (a *app) use(dir string, remember bool) error {
	if strings.EqualFold(filepath.Base(dir), "vodka.exe") {
		dir = filepath.Dir(dir)
	}
	root, e := checkRoot(dir)
	if e != nil {
		return e
	}
	a.stopCoverRequests()
	if a.root != nil {
		a.root.Close()
	}
	a.root = root
	a.byID = nil
	if remember {
		if f := prefs(); f != "" {
			if os.MkdirAll(filepath.Dir(f), 0700) == nil {
				_ = os.WriteFile(f, []byte(dir), 0600)
			}
		}
	}
	return nil
}
func (a *app) start() {
	exe, _ := os.Executable()
	if len(os.Args) > 1 {
		if dir, e := filepath.Abs(os.Args[1]); e == nil {
			if e = a.use(dir, false); e != nil {
				alert(startupLanguage().text(e.Error()))
			}
		}
		return
	}
	if a.use(filepath.Dir(exe), false) == nil {
		return
	}
	if b, e := os.ReadFile(prefs()); e == nil {
		_ = a.use(string(b), false)
	}
}
func respond(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if e, ok := v.(error); ok {
		w.WriteHeader(400)
		v = map[string]string{"error": e.Error()}
	}
	if v == nil {
		v = map[string]bool{"ok": true}
	}
	_ = json.NewEncoder(w).Encode(v)
}
func (a *app) media(w http.ResponseWriter, r *http.Request) {
	a.Lock()
	t, ok := a.byID[r.URL.Query().Get("id")]
	if a.root == nil || !ok || t.Issue != "" {
		a.Unlock()
		http.NotFound(w, r)
		return
	}
	p := t.rel
	switch r.URL.Path {
	case "/lyrics":
		if !t.LRC {
			a.Unlock()
			http.NotFound(w, r)
			return
		}
		p = path.Join(path.Dir(t.rel), "tidefm.lrc")
	case "/cover":
		if t.Cover == "" {
			a.Unlock()
			http.NotFound(w, r)
			return
		}
		p = path.Join(path.Dir(t.rel), t.Cover)
	}
	mime := map[string]string{".mp3": "audio/mpeg", ".flac": "audio/flac", ".ogg": "audio/ogg", ".wav": "audio/wav", ".lrc": "text/plain; charset=utf-8", ".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg"}[strings.ToLower(path.Ext(p))]
	if mime == "" || !exists(a.root, p) {
		a.Unlock()
		http.NotFound(w, r)
		return
	}
	f, e := a.root.Open(p)
	a.Unlock()
	if e != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil || !st.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", mime)
	http.ServeContent(w, r, path.Base(p), st.ModTime(), f)
}
func (a *app) action(r *http.Request) any {
	if r.URL.Path == "/fill-cover" {
		return a.fillCover(r)
	}
	a.Lock()
	defer a.Unlock()
	route := r.URL.Path
	q := r.URL.Query()
	switch route {
	case "/covers":
		return a.coverSettings(r)
	case "/api/language":
		return languagePreference(r)
	case "/exit":
		a.stopCoverRequests()
		select {
		case a.quit <- struct{}{}:
		default:
		}
		return nil
	case "/pick":
		dir, e := selectExe(requestLanguage(r))
		if e != nil {
			return e
		}
		if dir == "" {
			return map[string]bool{"cancel": true}
		}
		return a.use(dir, true)
	case "/state":
		if a.root == nil {
			return Status{}
		}
		return readStatus(a.root)
	}
	root := a.root
	if root == nil {
		return fmt.Errorf("请先选择 vodka.exe")
	}
	if route == "/tracks" {
		tracks, e := listTracks(root)
		if e != nil {
			return e
		}
		a.byID = map[string]Track{}
		for _, t := range tracks {
			a.byID[t.ID] = t
		}
		return tracks
	}
	if r.Header.Get("X-Runner") != base64.StdEncoding.EncodeToString([]byte(root.Name())) {
		return fmt.Errorf("启动器目录已改变，请刷新页面后重试")
	}
	switch route {
	case "/install":
		return install(root, q.Get("replace") == "1")
	case "/open":
		if err := privateDir(root, musicDir); err != nil {
			return err
		}
		return launch(filepath.Join(root.Name(), musicDir))
	case "/art":
		if q.Get("preview") == "1" && q.Get("preset") == "upload" {
			b, e := stationUpload(r.Body)
			if e != nil {
				return e
			}
			return map[string][]byte{"png": b}
		}
		return saveStationArt(root, q.Get("preset"), r.Body)
	case "/config":
		var opts Options
		if e := json.NewDecoder(r.Body).Decode(&opts); e != nil {
			return fmt.Errorf("请检查设置")
		}
		return saveConfig(root, opts)
	case "/sample", "/upload":
		var id string
		var e error
		if route == "/sample" {
			id, e = putSong(root, "海岸试音.mp3", bytes.NewReader(sample))
		} else {
			id, e = putSong(root, q.Get("name"), r.Body)
		}
		if e != nil {
			return e
		}
		return map[string]string{"id": id}
	case "/toggle", "/attach":
		t, ok := a.byID[q.Get("id")]
		if !ok || !exists(root, t.rel) {
			return fmt.Errorf("曲库已改变，请重新扫描")
		}
		if route == "/attach" {
			err := attachment(root, t, q.Get("kind"), r.Body)
			if err == nil && q.Get("kind") == "cover" {
				a.updateCover(t)
			}
			return err
		}
		e := toggleTrack(root, t)
		if e == nil {
			delete(a.byID, t.ID)
		}
		return e
	}
	return fmt.Errorf("未知请求")
}
func (a *app) handler(host, prefix string) http.Handler {
	ui, _ := fs.Sub(web, "ui")
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServer(http.FS(ui)))
	mux.HandleFunc("GET /station-art", a.stationImage)
	mux.HandleFunc("GET /album", a.albumImage)
	for _, name := range []string{"audio", "cover", "lyrics"} {
		mux.HandleFunc("GET /"+name, a.media)
	}
	for _, route := range []string{"GET /covers", "POST /covers", "POST /fill-cover", "GET /api/language", "POST /api/language", "GET /state", "GET /tracks", "POST /pick", "POST /install", "POST /open", "POST /config", "POST /art", "POST /upload", "POST /sample", "POST /toggle", "POST /attach", "POST /exit"} {
		mux.HandleFunc(route, func(w http.ResponseWriter, r *http.Request) {
			if r.Method == "POST" {
				if r.Header.Get("X-Tide") != "manager" {
					http.Error(w, "Forbidden", 403)
					return
				}
				n := int64(65536)
				if r.URL.Path == "/upload" {
					n = songLimit + 1
				} else if r.URL.Path == "/attach" || r.URL.Path == "/art" {
					n = (4 << 20) + 1
				}
				r.Body = http.MaxBytesReader(w, r.Body, n)
			}
			respond(w, requestLanguage(r).localize(a.action(r)))
		})
	}
	scoped := http.StripPrefix(strings.TrimSuffix(prefix, "/"), mux)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if r.Host != host || !strings.HasPrefix(r.URL.Path, prefix) || (origin != "" && origin != "http://"+host) {
			http.NotFound(w, r)
			return
		}
		a.last.Store(time.Now().Unix())
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'; object-src 'none'; style-src 'self' 'unsafe-inline'")
		h.Set("X-Frame-Options", "DENY")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cache-Control", "no-store")
		scoped.ServeHTTP(w, r)
	})
}
func main() {
	a := &app{quit: make(chan struct{}, 1)}
	a.start()
	defer func() {
		if a.root != nil {
			a.root.Close()
		}
	}()
	ln, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		alert(startupLanguage().text("无法启动本机管理器。") + " " + e.Error())
		return
	}
	defer ln.Close()
	host := ln.Addr().String()
	var key [24]byte
	rand.Read(key[:])
	prefix := "/" + hex.EncodeToString(key[:]) + "/"
	a.last.Store(time.Now().Unix())
	srv := &http.Server{Handler: a.handler(host, prefix), ReadHeaderTimeout: 8 * time.Second, IdleTimeout: 30 * time.Second, ReadTimeout: 15 * time.Minute}
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ln) }()
	if e = launch("http://" + host + prefix); e != nil {
		alert(startupLanguage().text(e.Error()))
		return
	}
	tick := time.NewTicker(time.Minute)
	defer tick.Stop()
	for {
		select {
		case <-a.quit:
		case e = <-done:
			if e != nil {
				alert(startupLanguage().text(e.Error()))
			}
			return
		case <-tick.C:
			if time.Now().Unix()-a.last.Load() < 1800 {
				continue
			}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		_ = srv.Shutdown(ctx)
		cancel()
		return
	}
}
