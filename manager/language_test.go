// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func languageSandbox(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("LOCALAPPDATA", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	return filepath.Join(dir, "TideFM", languageFile)
}

func TestLanguagePreference(t *testing.T) {
	file := languageSandbox(t)
	api := newTestAPI(t)
	const endpoint = "api/language"
	var value languageChoice
	api.json(t, "GET", endpoint, nil, &value)
	if value.Language != "" {
		t.Fatal("first run must use the browser language")
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatal("GET must not persist a preference")
	}
	en := []byte(`{"language":"en"}`)
	bad := api.request("POST", endpoint, en)
	bad.Header.Del("X-Tide")
	api.send(t, bad, 403)
	bad = api.request("POST", endpoint, en)
	bad.Header.Set("Origin", "https://example.invalid")
	api.send(t, bad, 404)
	if savedLanguage() != "" {
		t.Fatal("guarded request changed preferences")
	}
	// The picker is available before selecting any launcher.
	api.json(t, "POST", endpoint, en, &value)
	if value.Language != english || startupLanguage() != english {
		t.Fatal("English preference was not applied")
	}
	api = newTestAPI(t)
	value = languageChoice{}
	api.json(t, "GET", endpoint, nil, &value)
	if value.Language != english {
		t.Fatal("new session lost the preference")
	}
	for _, body := range []string{`{}`, `null`, `{"language":""}`, `{"language":"EN"}`, `{"language":"../runner.txt"}`, `{"language":"zh-CN","file":"runner.txt"}`, `{"language":"zh-CN"}{}`} {
		r := api.request("POST", endpoint, []byte(body))
		r.Header.Set("X-TideFM-Language", "en")
		w := api.send(t, r, 400)
		if !strings.Contains(w.Body.String(), "Choose Simplified Chinese or English") || savedLanguage() != english {
			t.Fatalf("bad language request %q was not safely rejected: %s", body, w.Body.String())
		}
	}

	api.selectRunner(t)
	root := api.app.root
	config := []byte("station_name=我的电台\n")
	appWrite(t, root, ini, config)
	appWrite(t, root, dataDir+"/TideFM-language.txt", []byte("en\n"))
	appWrite(t, root, musicDir+"/音乐.mp3", sample)
	appOK(t, os.WriteFile(prefs(), []byte(root.Name()), 0600))
	api.json(t, "POST", endpoint, []byte(`{"language":"zh-CN"}`), &value)
	if value.Language != chinese || savedLanguage() != chinese || startupLanguage() != chinese {
		t.Fatal("changing language failed")
	}
	previous, e := os.ReadFile(prefs())
	appOK(t, e)
	if string(previous) != root.Name() {
		t.Fatal("language change overwrote runner.txt")
	}
	appCheckFile(t, root, ini, config)
	appCheckFile(t, root, dataDir+"/TideFM-language.txt", []byte("en\n"))
	appCheckFile(t, root, musicDir+"/音乐.mp3", sample)
	// A damaged preference must not lock the user out of the UI.
	appOK(t, os.WriteFile(file, []byte("unsupported-language"), 0600))
	if savedLanguage() != "" {
		t.Fatal("bad preference did not fall back to browser language")
	}
}

func TestLanguageRejectsLinks(t *testing.T) {
	file := languageSandbox(t)
	appOK(t, os.MkdirAll(filepath.Dir(file), 0700))
	appOK(t, os.WriteFile(prefs(), []byte("en"), 0600))
	if err := os.Symlink(prefs(), file); err != nil {
		t.Skipf("cannot create symlink: %v", err)
	}
	if savedLanguage() != "" {
		t.Fatal("read preference through a symlink")
	}
	api := newTestAPI(t)
	api.send(t, api.request("POST", "api/language", []byte(`{"language":"zh-CN"}`)), 400)
	p, e := os.ReadFile(prefs())
	appOK(t, e)
	if string(p) != "en" {
		t.Fatal("symlink target changed")
	}
}

func TestManagerLocalization(t *testing.T) {
	languageSandbox(t)
	api := newTestAPI(t)
	request := func(method, path string, lang locale, want int, dst any) {
		t.Helper()
		r := api.request(method, path, nil)
		r.Header.Set("X-TideFM-Language", string(lang))
		w := api.send(t, r, want)
		appOK(t, json.Unmarshal(w.Body.Bytes(), dst))
	}
	var problem struct{ Error string }
	request("POST", "install", english, http.StatusBadRequest, &problem)
	if problem.Error != "Select vodka.exe first." {
		t.Fatal(problem.Error)
	}
	request("POST", "install", chinese, http.StatusBadRequest, &problem)
	if problem.Error != "请先选择 vodka.exe" {
		t.Fatal(problem.Error)
	}

	api.selectRunner(t)
	api.json(t, "POST", "install", nil, nil)
	root := api.app.root
	// Use words that are valid translations to prove user fields remain unchanged.
	const station = "其他版本"
	const title = "请检查设置"
	appWrite(t, root, ini, []byte("station_name="+station+"\n"))
	appWrite(t, root, dataDir+"/radio.log", []byte("custom-radio: session started\ncustom-radio: [Local Music] "+title+"\nnative radio: off\n"))
	appWrite(t, root, musicDir+"/"+title+".mp3", []byte("invalid"))
	for _, lang := range []locale{english, chinese, english} {
		var st Status
		var tracks []Track
		request("GET", "state", lang, 200, &st)
		request("GET", "tracks", lang, 200, &tracks)
		if st.Diag.Local != title || st.Settings["station_name"] != station || len(tracks) != 1 || tracks[0].Title != title || tracks[0].File != title+".mp3" {
			t.Fatalf("localized user data: %+v, %+v", st, tracks)
		}
		if st.Version != "2.0.1 · Tide FM 0.3.2" || !st.MenuReady || st.Other || st.Diag.Hint == "" || st.Diag.Warning == "" || tracks[0].Issue == "" {
			t.Fatal(st, tracks)
		}
		if lang == english {
			if !strings.Contains(st.Diag.Hint, "compatibility") || !strings.Contains(st.Diag.Warning, "Native audio") || !strings.Contains(tracks[0].Issue, "Invalid audio") {
				t.Fatal(st, tracks)
			}
		} else if !strings.Contains(st.Diag.Hint, "兼容性") || !strings.Contains(st.Diag.Warning, "音频") || !strings.Contains(tracks[0].Issue, "音频") {
			t.Fatal(st, tracks)
		}
		if tracks[0].Issue != lang.text(api.app.byID[tracks[0].ID].Issue) {
			t.Fatal("the playback registry changed with the display language")
		}
	}
	appOK(t, root.Remove("vise_core.dll"))
	var st Status
	request("GET", "state", english, 200, &st)
	if !strings.Contains(st.Error, "Standalone VISE") {
		t.Fatal(st.Error)
	}
	request("POST", "install", english, 400, &problem)
	if problem.Error != st.Error {
		t.Fatal(problem.Error)
	}
	for _, message := range []string{"无法安全读取 音乐，请先备份并检查文件", "此目录是链接或文件，请改用普通目录：音乐", "配置写入及恢复失败，请检查 TideFM-backup。音乐"} {
		if translated := english.text(message); translated == message || !strings.Contains(translated, "音乐") {
			t.Fatal(translated)
		}
	}
}

func TestPluginVersions(t *testing.T) {
	current := hash([]byte("v0.3.2 test fixture"))
	for _, tc := range []struct {
		digest, label string
		other         bool
	}{
		{current, "2.0.1 · Tide FM 0.3.2", false},
		{v031PluginSHA, "2.0.1 · Tide FM 0.3.1", true},
		{v030PluginSHA, "2.0.1 · Tide FM 0.3.0", true},
		{originalPluginSHA, "Original Custom Radio 2.0.1", true},
		{hash([]byte("unknown plugin")), "Other version", true},
	} {
		version, other := pluginVersion(tc.digest, current)
		if english.text(version) != tc.label || other != tc.other {
			t.Fatalf("version %q other=%t for %s", version, other, tc.digest)
		}
	}
}
