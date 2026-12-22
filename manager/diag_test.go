package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func diagReadSample(t *testing.T, body string) Diagnostic {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "radio.log")
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	stamp := time.Date(2026, 12, 22, 14, 27, 20, 0, time.Local)
	if err := os.Chtimes(path, stamp, stamp); err != nil {
		t.Fatal(err)
	}
	d := readDiagnostic(dir)
	if d.At != "2026-12-22 14:27:20" || d.Hint == "" {
		t.Fatalf("bad timestamp or hint: %+v", d)
	}
	return d
}

func TestDiagnosticLatest(t *testing.T) {
	log := "[11:11:11] custom-radio: session started\r\n" +
		"[11:11:12] custom-radio: 11 music files, mode=wheel, data folder D:\\foo\r\n" +
		"[11:11:13] custom-radio: game audio requested 1, attached 1, auto car 0, tap count 2\r\n" +
		"[11:11:14] custom-radio: [Local Music] 测试曲目 ﹝Live﹞\r\n" +
		"[11:11:15] native radio: Custom's voice plays your music (song 2F, buffer 0)\r\n"
	d := diagReadSample(t, log)
	if d.Count != 11 || !d.Attached || !d.Native || d.Local != "测试曲目 ﹝Live﹞" || d.Warning != "" {
		t.Fatalf("%+v", d)
	}
	d = diagReadSample(t, log+"[12:12:12] custom-radio: session started\r\n[12:12:13] custom-radio: [Spotify] Song\r\n")
	if d.Count != -1 || d.Attached || d.Native || d.Local != "" {
		t.Fatalf("stale session %+v", d)
	}
}
func TestDiagnosticAttachAndScan(t *testing.T) {
	log := "custom-radio: game audio requested 1, attached 0, auto car 0, tap count 1\n" +
		"custom-radio: 0 music files, mode=wheel, data folder x\n" +
		"custom-radio: music folder changed: 32 songs (32 new, 0 removed)\n" +
		"game-sound: hooked on a later try\n" +
		"custom-radio: [Local Music] Track\n" +
		"native radio: Custom's voice playing\n" +
		"native radio: 0 s of music played; music in 0.0/s\n"
	d := diagReadSample(t, log)
	if d.Native || !d.Attached || d.Count != 32 || d.Local != "Track" {
		t.Fatalf("%+v", d)
	}
	d = diagReadSample(t, log+"native radio: 69 s of music played; music in 2.5/s, taken 2.5/s\n")
	if !d.Native {
		t.Fatal(d)
	}
}
func TestDiagnosticIssues(t *testing.T) {
	for _, s := range []string{
		"custom-radio: game audio requested 0, attached 0, auto car 0, tap count 2",
		"custom-radio: skipped unreadable file D:\\private\\file.m4a",
		"custom-radio: host has no natives capability; plugin idle",
		"game-sound: gave up; Custom uses the plugin's own player",
		"custom-radio: the old plugins\\gta6-fm.asi is still installed. Delete it and restart;",
	} {
		d := diagReadSample(t, s+"\n")
		if d.Warning == "" || d.Native || strings.Contains(d.Warning, "private") {
			t.Fatal(s, d)
		}
	}
}
func TestDiagnosticAbsentSymlink(t *testing.T) {
	dir := t.TempDir()
	old := filepath.Join(dir, "radio.log.1")
	if err := os.WriteFile(old, []byte("native radio: 67 s of music played\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if d := readDiagnostic(dir); d.At != "" || d.Native || d.Count != -1 || d.Hint == "" {
		t.Fatal(d)
	}
	if err := os.Symlink(old, filepath.Join(dir, "radio.log")); err != nil {
		t.Skip(err)
	}
	if d := readDiagnostic(dir); d.At != "" || d.Native || d.Warning == "" {
		t.Fatal(d)
	}
}
func TestDiagnosticBounded(t *testing.T) {
	d := diagReadSample(t, "native radio: 83 s of music played\n"+strings.Repeat("a", diagWindow+1)+"\ncustom-radio: music folder changed: 4 songs (4 new, 0 removed)\n")
	if d.Native || d.Count != 4 {
		t.Fatal(d)
	}
}
