// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const onlinePreference = "cover-lookup.txt"

type sourceChoice struct {
	ID, Name string
	Enabled  bool
}
type coverPreference struct {
	Online  bool
	Sources []sourceChoice
}

func defaultSources() []string {
	ids := make([]string, 0, len(coverServices))
	for _, s := range coverServices {
		ids = append(ids, s.ID)
	}
	return ids
}
func validSources(ids []string) bool {
	if len(ids) < 1 || len(ids) > len(coverServices) {
		return false
	}
	for i, id := range ids {
		if coverServiceByID(id).ID == "" || slices.Contains(ids[:i], id) {
			return false
		}
	}
	return true
}
func coverOptions(enabled bool, ids []string) coverPreference {
	pref := coverPreference{Online: enabled}
	for _, id := range ids {
		pref.Sources = append(pref.Sources, sourceChoice{id, coverServiceByID(id).Name, true})
	}
	for _, s := range coverServices {
		if !slices.Contains(ids, s.ID) {
			pref.Sources = append(pref.Sources, sourceChoice{s.ID, s.Name, false})
		}
	}
	return pref
}

type coverResult struct {
	Status, Source  string
	Match, Provider string
}

// Default on for imports, with an explicit switch beside the import controls.
// If the saved choice is unreadable, fall back to local processing only.
func readCoverOptions() (bool, []string) {
	defaults := defaultSources()
	root, err := openPreferences(false)
	if err != nil {
		if prefs() == "" {
			return false, defaults
		}
		_, err = os.Lstat(filepath.Dir(prefs()))
		return os.IsNotExist(err), defaults
	}
	defer root.Close()
	if _, err := root.Lstat(onlinePreference); os.IsNotExist(err) {
		return true, defaults
	}
	b, err := artFileBytes(root, onlinePreference, 256)
	if err != nil {
		return false, defaults
	}
	// Read the original single-provider preview's opt-in/opt-out files.
	if string(b) == "on\n" || string(b) == "off\n" {
		return string(b) == "on\n", defaults
	}
	state, order, ok := strings.Cut(strings.TrimSuffix(string(b), "\n"), "\n")
	ids := strings.Split(order, ",")
	if !ok || (state != "on" && state != "off") || !validSources(ids) {
		return false, defaults
	}
	return state == "on", ids
}

func (a *app) coverSettings(r *http.Request) any {
	online, ids := readCoverOptions()
	if r.Method == "GET" {
		return coverOptions(online, ids)
	}
	var input struct {
		Online  *bool
		Sources []string
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if dec.Decode(&input) != nil || input.Online == nil || dec.Decode(new(any)) != io.EOF || (input.Sources != nil && !validSources(input.Sources)) {
		return errors.New("请检查封面设置")
	}
	if input.Sources != nil {
		ids = input.Sources
	}
	fail := errors.New("无法保存联网封面设置，请检查本机设置目录")
	root, err := openPreferences(true)
	if err != nil {
		return fail
	}
	defer root.Close()
	if st, e := root.Lstat(onlinePreference); !os.IsNotExist(e) && (e != nil || !st.Mode().IsRegular()) {
		return fail
	}
	value := "on"
	if !*input.Online {
		value = "off"
	}
	a.stopCoverRequests()
	if atomicWrite(root, onlinePreference, []byte(value+"\n"+strings.Join(ids, ",")+"\n")) != nil {
		return fail
	}
	return coverOptions(*input.Online, ids)
}

func (a *app) stopCoverRequests() {
	for _, cancel := range a.lookups {
		cancel()
	}
}

func (a *app) updateCover(t Track) {
	art := currentCover(a.root, t)
	t.Cover, t.CoverSource, t.Provider = art.name, art.source, art.provider
	t.Embedded = hasAlbum(a.root, t)
	a.byID[t.ID] = t
}

// The manifest and file are rechecked after the network call. The mutex is
// not held over catalog or CDN I/O, so playback, manual artwork and exit still work.
func (a *app) fillCover(r *http.Request) any {
	a.Lock()
	defer a.Unlock()
	root := a.root
	if root == nil {
		return errors.New("请先选择 vodka.exe")
	}
	if r.Header.Get("X-Runner") != base64.StdEncoding.EncodeToString([]byte(root.Name())) {
		return errors.New("启动器目录已改变，请刷新页面后重试")
	}
	id := r.URL.Query().Get("id")
	t, ok := a.byID[id]
	if !ok || !t.Owned || t.Issue != "" {
		return coverResult{Status: "skipped"}
	}
	src, err := fillLocalCover(root, t)
	if err != nil {
		return coverResult{Status: "error"}
	}
	if src == "skipped" {
		return coverResult{Status: "skipped"}
	}
	if src != "" {
		status := "existing"
		if src == "embedded" && t.CoverSource != src {
			status = src
		}
		a.updateCover(t)
		return coverResult{Status: status, Source: src, Provider: a.byID[t.ID].Provider}
	}
	query := makeCoverQuery(t)
	online, ids := readCoverOptions()
	if r.URL.Query().Get("online") != "1" || !online || query.Title == "" || query.Artist == "" {
		return coverResult{Status: "skipped"}
	}
	if a.lookups == nil {
		a.lookups = make(map[string]context.CancelFunc)
	}
	if a.lookups[id] != nil || len(a.lookups) >= 4 {
		return coverResult{Status: "skipped"}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 105*time.Second)
	a.lookups[id] = cancel
	defer func() { delete(a.lookups, id); cancel() }()
	match, data, err := func() (coverCandidate, []byte, error) {
		a.Unlock()
		defer a.Lock()
		return a.provider.lookup(ctx, query, ids)
	}()
	now, ok := a.byID[id]
	stillOn, latest := readCoverOptions()
	if ctx.Err() == context.Canceled || a.root != root || !ok || now.rel != t.rel || now.Time != t.Time || now.Size != t.Size || !stillOn || !slices.Equal(ids, latest) {
		return coverResult{Status: "skipped"}
	}
	if err == errCoverData {
		return coverResult{Status: "error"}
	}
	if err != nil || ctx.Err() != nil {
		return coverResult{Status: "offline"}
	}
	if len(data) == 0 {
		return coverResult{Status: "missing"}
	}
	src, err = saveOnlineCover(root, t, data, match.ProviderID)
	if err != nil {
		return coverResult{Status: "error"}
	}
	if src == "skipped" {
		return coverResult{Status: "skipped"}
	}
	a.updateCover(t)
	if src != "online" {
		return coverResult{Status: "existing", Source: src}
	}
	return coverResult{Status: src, Source: src, Provider: a.byID[id].Provider, Match: match.Title + " · " + match.Album}
}
