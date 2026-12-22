package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io/fs"
	"os"
	"path"
	"strings"
	"testing"
)

func appOK(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func appWrite(t *testing.T, r *os.Root, name string, data []byte) {
	t.Helper()
	appOK(t, r.MkdirAll(path.Dir(name), 0755))
	appOK(t, r.WriteFile(name, data, 0644))
}

func appCheckFile(t *testing.T, r *os.Root, name string, want []byte) {
	t.Helper()
	got, err := r.ReadFile(name)
	appOK(t, err)
	if !bytes.Equal(got, want) {
		t.Fatalf("contents of %s differ, got %d bytes, want %d", name, len(got), len(want))
	}
}

func appBackup(t *testing.T, r *os.Root, pattern string, want []byte) {
	t.Helper()
	matches, err := fs.Glob(r.FS(), backupDir+"/"+pattern)
	appOK(t, err)
	if len(matches) != 1 {
		t.Fatalf("expected one backup for %s, got %v", pattern, matches)
	}
	appCheckFile(t, r, matches[0], want)
}

// All marker files are inert. The tests never search for or launch a real game.
func appSandbox(t *testing.T) *os.Root {
	t.Helper()
	r, err := os.OpenRoot(t.TempDir())
	appOK(t, err)
	t.Cleanup(func() { r.Close() })
	for _, name := range []string{"vodka.exe", "vise_core.dll", "xinput1_4.dll"} {
		appWrite(t, r, name, []byte("test marker"))
	}
	return r
}

func TestInstallAndRepair(t *testing.T) {
	r := appSandbox(t)
	if invalid, err := checkRoot(t.TempDir()); err == nil {
		invalid.Close()
		t.Fatal("accepted directory without vodka.exe")
	}
	good, err := checkRoot(r.Name())
	appOK(t, err)
	good.Close()
	appOK(t, r.Remove("vise_core.dll"))
	if install(r, false) == nil || exists(r, plugin) {
		t.Fatal("installed without VISE")
	}
	appWrite(t, r, "vise_core.dll", []byte("marker"))
	extras := map[string][]byte{
		"plugins/other.asi":       []byte("other plugin"),
		musicDir + "/旧歌/keep.mp3": sample,
		musicDir + "/album.lnk":   []byte("user shortcut"),
		dataDir + "/streams.txt":  []byte("custom stream"),
	}
	for name, data := range extras {
		appWrite(t, r, name, data)
	}
	appOK(t, install(r, false))
	b, err := r.ReadFile(plugin)
	appOK(t, err)
	if got := fmt.Sprintf("%x", sha256.Sum256(b)); got != pluginSHA {
		t.Fatalf("wrong installed plugin %s", got)
	}
	st := readStatus(r)
	if !st.Vise || !st.Installed || !st.MenuReady || st.Other || st.Error != "" {
		t.Fatalf("bad status %+v", st)
	}
	appCheckFile(t, r, menuFile, menuProgram)
	for k, v := range map[string]string{"mode": "wheel", "game_sound": "1", "show_custom": "1", "separate_stations": "0", "station_name": "Custom"} {
		if st.Settings[k] != v {
			t.Errorf("setting %s = %q, want %q", k, st.Settings[k], v)
		}
	}
	extras[ini] = []byte("; user config\r\nvolume=45\r\n")
	appWrite(t, r, ini, extras[ini])
	appOK(t, r.Remove(dataDir+"/LICENSE.txt"))
	appOK(t, r.Remove(menuFile))
	if st := readStatus(r); st.MenuReady || st.Error != "" || !st.Installed || st.Other {
		t.Fatalf("missing helper must be repairable: %+v", st)
	}
	appOK(t, install(r, false))
	appCheckFile(t, r, menuFile, menuProgram)
	appCheckFile(t, r, plugin, b)
	if !exists(r, dataDir+"/LICENSE.txt") {
		t.Fatal("repair failed to restore license")
	}
	oldPlugin := []byte("existing different plugin")
	appWrite(t, r, plugin, oldPlugin)
	if install(r, false) == nil {
		t.Fatal("replaced third-party version without confirmation")
	}
	appCheckFile(t, r, plugin, oldPlugin)
	appOK(t, install(r, true))
	appBackup(t, r, "*.asi.bak", oldPlugin)
	appCheckFile(t, r, plugin, b)
	for name, data := range extras {
		appCheckFile(t, r, name, data)
	}
}

func TestMenuConflictStopsUpgrade(t *testing.T) {
	r := appSandbox(t)
	previous := []byte("existing radio")
	appWrite(t, r, plugin, previous)
	changed := bytes.Clone(menuProgram)
	changed[0] ^= 1
	appWrite(t, r, menuFile, changed)
	st := readStatus(r)
	if st.MenuReady || st.Error != menuConflict || !strings.Contains(english.text(st.Error), "Check again") {
		t.Fatalf("modified helper not flagged: %+v", st)
	}
	if install(r, true) == nil {
		t.Fatal("upgraded with an unverified helper")
	}
	appCheckFile(t, r, menuFile, changed)
	appCheckFile(t, r, plugin, previous)
	if exists(r, ini) {
		t.Fatal("upgrade changed settings before verifying the menu")
	}
	appOK(t, r.Remove(menuFile))
	appOK(t, r.Mkdir(menuFile, 0755))
	if install(r, true) == nil {
		t.Fatal("accepted a directory in place of the helper")
	}
	appCheckFile(t, r, plugin, previous)
}

func TestFailedInstallRollsBackMenu(t *testing.T) {
	r := appSandbox(t)
	appOK(t, r.MkdirAll(plugin, 0755))
	if install(r, false) == nil || exists(r, menuFile) {
		t.Fatal("failed plugin install left behind a new helper")
	}
	appWrite(t, r, menuFile, menuProgram)
	if install(r, false) == nil {
		t.Fatal("accepted a directory in place of the plugin")
	}
	appCheckFile(t, r, menuFile, menuProgram)
}

func TestConfigPreservesUserSettings(t *testing.T) {
	r := appSandbox(t)
	old := []byte("\ufeff; 原来的注释\r\nstation_name=Custom\r\nvolume=90\r\ncustom_key=yes\r\n")
	appWrite(t, r, ini, old)
	opts := Options{Name: "电台\nvolume=0", Volume: 58}
	if saveConfig(r, opts) == nil {
		t.Fatal("accepted multiline name")
	}
	appCheckFile(t, r, ini, old)
	opts.Name = "海岸 FM"
	opts.Shuffle = true
	opts.Resume = true
	appOK(t, saveConfig(r, opts))
	appBackup(t, r, "*.ini.bak", old)
	b, e := r.ReadFile(ini)
	appOK(t, e)
	if !bytes.HasPrefix(b, []byte("\ufeff; 原来的注释\r\n")) || strings.Contains(strings.ReplaceAll(string(b), "\r\n", ""), "\n") {
		t.Fatal("lost BOM, comment or CRLF")
	}
	values := getIni(b)
	for k, v := range map[string]string{"volume": "58", "station_name": "海岸 FM", "shuffle": "1", "remember_position": "1", "custom_key": "yes", "mode": "wheel", "game_sound": "1"} {
		if values[k] != v {
			t.Errorf("%s = %q, want %q", k, values[k], v)
		}
	}
	appOK(t, saveConfig(r, opts))
	appBackup(t, r, "*.ini.bak", old)
}

func appOnlyTrack(t *testing.T, r *os.Root) Track {
	t.Helper()
	tracks, e := listTracks(r)
	appOK(t, e)
	if len(tracks) != 1 {
		t.Fatalf("wanted one track, got %+v", tracks)
	}
	return tracks[0]
}

func appImport(t *testing.T, r *os.Root) Track {
	t.Helper()
	appWrite(t, r, plugin, []byte("marker"))
	id, e := putSong(r, "中文 试音.mp3", bytes.NewReader(sample))
	appOK(t, e)
	tr := appOnlyTrack(t, r)
	if tr.ID != id || tr.Issue != "" || !tr.Owned || !tr.On || tr.Format != "MP3" || tr.Seconds <= 0 || tr.File != "中文 试音.mp3" {
		t.Fatalf("bad imported song %+v", tr)
	}
	appCheckFile(t, r, tr.rel, sample)
	return tr
}

func TestImportAndToggle(t *testing.T) {
	r := appSandbox(t)
	if _, e := putSong(r, "premature.mp3", bytes.NewReader(sample)); e == nil {
		t.Fatal("accepted import without plugin")
	}
	tr := appImport(t, r)
	for _, tc := range []struct {
		name string
		b    []byte
	}{
		{"duplicate.MP3", sample}, {"broken.mp3", bytes.Repeat([]byte("invalid "), 32)}, {"../escape.mp3", sample}, {"invalid.exe", sample}, {"fake.flac", sample},
	} {
		if _, e := putSong(r, tc.name, bytes.NewReader(tc.b)); e == nil {
			t.Errorf("accepted %s", tc.name)
		}
	}
	temps, e := fs.Glob(r.FS(), dataDir+"/.import-*")
	appOK(t, e)
	if len(temps) != 0 {
		t.Fatalf("staging files leaked: %v", temps)
	}
	extra := path.Dir(tr.rel) + "/别动.txt"
	appWrite(t, r, extra, []byte("user file"))
	if toggleTrack(r, tr) == nil {
		t.Fatal("moved a directory containing unrelated files")
	}
	appCheckFile(t, r, extra, []byte("user file"))
	appOK(t, r.Remove(extra))
	appOK(t, toggleTrack(r, tr))
	off := appOnlyTrack(t, r)
	if off.ID != tr.ID || off.On || !off.Owned || exists(r, tr.rel) || !strings.HasPrefix(off.rel, parked+"/") {
		t.Fatalf("bad parked song %+v", off)
	}
	appCheckFile(t, r, off.rel, sample)
	if _, e := putSong(r, "same.mp3", bytes.NewReader(sample)); e == nil {
		t.Fatal("reimported parked duplicate")
	}
	appOK(t, toggleTrack(r, off))
	on := appOnlyTrack(t, r)
	if !on.On || on.rel != tr.rel || exists(r, off.rel) {
		t.Fatalf("failed to restore song %+v", on)
	}
	appCheckFile(t, r, tr.rel, sample)
}

func TestManualSongIsReadOnly(t *testing.T) {
	r := appSandbox(t)
	name := musicDir + "/我的歌曲.mp3"
	appWrite(t, r, name, sample)
	tr := appOnlyTrack(t, r)
	if !tr.On || tr.Owned || tr.Issue != "" || toggleTrack(r, tr) == nil || attachment(r, tr, "lyrics", strings.NewReader("[00:01]Hi")) == nil {
		t.Fatalf("manual track not protected %+v", tr)
	}
	appCheckFile(t, r, name, sample)
}

// Golden names from v2.0.1 src/lyrics.cpp make_key and hash_hex.
// FNV offset = 1469598103934665603, fields separated by byte 0x1f.
func TestUpstreamLyricNames(t *testing.T) {
	for _, tc := range []struct {
		title, artist string
		sec           float64
		key           string
	}{
		{"海岸试音", "Radio Demo", 6.02, "A4CDD2412B95E3DD"},
		{"Drive", "", 0, "796968BFBB0B7377"},
		{"Clip", "Artist", 3.5, "0FE218336987558A"},
	} {
		tr := Track{AudioInfo: AudioInfo{Title: tc.title, Artist: tc.artist, Seconds: tc.sec}}
		if got := lyricName(tr); got != dataDir+"/lyrics/"+tc.key+".lrc" {
			t.Errorf("lyrics path for %q = %q", tc.title, got)
		}
	}
}

func TestTrackAttachments(t *testing.T) {
	r := appSandbox(t)
	tr := appImport(t, r)
	folder := path.Dir(tr.rel)
	for _, kind := range []string{"lyrics", "cover", "unknown"} {
		if attachment(r, tr, kind, strings.NewReader("invalid")) == nil {
			t.Errorf("accepted malformed %s", kind)
		}
	}
	lrc := "[00:00.00]海岸试音\n"
	appOK(t, attachment(r, tr, "lyrics", strings.NewReader("\ufeff"+lrc)))
	appCheckFile(t, r, lyricName(tr), []byte(lrc))
	appCheckFile(t, r, folder+"/tidefm.lrc", []byte(lrc))
	edited := "[00:01.50]第二版\n"
	appOK(t, attachment(r, tr, "lyrics", strings.NewReader(edited)))
	appBackup(t, r, "*_*.lrc", []byte(lrc))
	appCheckFile(t, r, lyricName(tr), []byte(edited))
	var art bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 12, 12))
	img.Set(4, 4, color.RGBA{R: 150, A: 255})
	appOK(t, png.Encode(&art, img))
	appOK(t, attachment(r, tr, "cover", bytes.NewReader(art.Bytes())))
	tr = appOnlyTrack(t, r)
	if !tr.LRC || tr.Cover != "cover.png" {
		t.Fatalf("missing attachments %+v", tr)
	}
	appOK(t, toggleTrack(r, tr))
	off := appOnlyTrack(t, r)
	appCheckFile(t, r, path.Dir(off.rel)+"/cover.png", art.Bytes())
	appCheckFile(t, r, path.Dir(off.rel)+"/tidefm.lrc", []byte(edited))
}

// Explicit packaging action only. Never replace files in an existing installation.
func TestExportManual(t *testing.T) {
	dest := os.Getenv("TIDE_EXPORT")
	if dest == "" {
		t.Skip("set TIDE_EXPORT to an empty release staging directory to export")
	}
	files, e := payload()
	appOK(t, e)
	appOK(t, os.MkdirAll(dest, 0755))
	root, e := os.OpenRoot(dest)
	appOK(t, e)
	defer root.Close()
	entries, e := fs.ReadDir(root.FS(), ".")
	appOK(t, e)
	if len(entries) != 0 {
		t.Fatalf("manual export requires an empty directory: %s", dest)
	}
	files[musicDir+"/把音乐放在这里.txt"] = []byte("\ufeff把本地 MP3、FLAC、WAV 或 OGG Vorbis 音乐文件复制到这个 music 文件夹。\r\n请使用可正常播放、未加密的单声道或双声道文件。\r\n进入故事模式，开一辆有收音机的车，在电台轮盘里选择 Custom。\r\n如果没有发现新歌，请退出游戏后重新进入。\r\n")
	for name, data := range files {
		appOK(t, mkdir(root, path.Dir(name)))
		appOK(t, writeNew(root, name, data))
		appCheckFile(t, root, name, data)
	}
	t.Logf("exported %d files to %s", len(files), dest)
}

func TestIncompatibleHost(t *testing.T) {
	r := appSandbox(t)
	appOK(t, r.Remove("xinput1_4.dll"))
	appWrite(t, r, "vise.log", []byte("old"))
	if install(r, false) == nil || exists(r, plugin) {
		t.Fatal("stale VISE log treated as a loader")
	}
	appWrite(t, r, "xinput1_4.dll", []byte("marker"))
	appOK(t, r.Mkdir("script-host", 0755))
	if install(r, false) == nil || exists(r, plugin) {
		t.Fatal("mixed VISE installation allowed")
	}
	appOK(t, r.Remove("script-host"))
	appWrite(t, r, "plugins/gta6-fm.asi", []byte("marker"))
	if install(r, false) == nil || exists(r, plugin) {
		t.Fatal("legacy plugin conflict ignored")
	}
}
