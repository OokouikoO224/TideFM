// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"path"
	"testing"
)

func coverTestImages(t *testing.T) (jpg, pngData []byte) {
	t.Helper()
	im := image.NewRGBA(image.Rect(0, 0, 12, 12))
	var j, p bytes.Buffer
	appOK(t, jpeg.Encode(&j, im, nil))
	appOK(t, png.Encode(&p, im))
	return j.Bytes(), p.Bytes()
}

func coverTestMP3(img []byte) []byte {
	audio := sample
	if bytes.HasPrefix(audio, []byte("ID3")) {
		audio = audio[10+probeSync(audio[6:10]):]
	}
	tag := testID3Picture(4, img)
	album := []byte("\x03海岸")
	tag = append(tag, "TALB"...)
	tag = append(tag, testTagLen(len(album), true)...)
	tag = append(tag, 0, 0)
	tag = append(tag, album...)
	copy(tag[6:], testTagLen(len(tag)-10, true))
	return append(tag, audio...)
}

func coverTestFLAC(img []byte) []byte {
	// STREAMINFO + a mono 16 kHz constant frame of 128 zero samples.
	out := []byte("fLaC\x00\x00\x00\x22\x00\x80\x00\x80\x00\x00\x0c\x00\x00\x0c\x03\xe8\x00\xf0\x00\x00\x00\x80")
	out = append(out, make([]byte, 16)...)
	key := []byte("album=海岸")
	comment := probeLE.AppendUint32(nil, 0)
	comment = probeLE.AppendUint32(comment, 1)
	comment = probeLE.AppendUint32(comment, uint32(len(key)))
	comment = append(comment, key...)
	out = append(out, 4, 0, 0, byte(len(comment)))
	out = append(out, comment...)
	out = append(out, testFLACPicture(img)[4:]...)
	return append(out, "\xff\xf8\x65\x08\x00\x7f\x8f\x00\x00\x00\x9c\x1e"...)
}

func TestCoverStoreImport(t *testing.T) {
	j, p := coverTestImages(t)
	for _, tc := range []struct {
		song, name string
		audio, art []byte
	}{
		{"海岸.mp3", "cover.jpg", coverTestMP3(j), j},
		{"海岸.flac", "cover.png", coverTestFLAC(p), p},
	} {
		t.Run(tc.song, func(t *testing.T) {
			r := appSandbox(t)
			appWrite(t, r, plugin, []byte("marker"))
			_, err := putSong(r, tc.song, bytes.NewReader(tc.audio))
			appOK(t, err)
			tr := appOnlyTrack(t, r)
			if tr.CoverSource != "embedded" || !tr.Embedded || tr.Cover != tc.name || tr.Album != "海岸" {
				t.Fatalf("bad import: %+v", tr)
			}
			appCheckFile(t, r, tr.rel, tc.audio)
			appCheckFile(t, r, path.Dir(tr.rel)+"/"+tc.name, tc.art)
			appOK(t, toggleTrack(r, tr))
			off := appOnlyTrack(t, r)
			if off.On || off.CoverSource != "embedded" {
				t.Fatal("lost source moving to parked list")
			}
			// Simulate an older installation before bulk backfill.
			dir := path.Dir(off.rel) + "/"
			appOK(t, r.Remove(dir+tc.name))
			appOK(t, r.Remove(dir+coverMarker))
			if src, e := saveOnlineCover(r, off, p, "deezer"); e != nil || src != "embedded" {
				t.Fatalf("embedded must precede online: %q %v", src, e)
			}
			appCheckFile(t, r, dir+tc.name, tc.art)
			appOK(t, toggleTrack(r, off))
			if got := appOnlyTrack(t, r); !got.On || got.CoverSource != "embedded" {
				t.Fatal("lost source on restore")
			}
		})
	}
}

func TestCoverStorePriorityAndBackups(t *testing.T) {
	j, p := coverTestImages(t)
	r := appSandbox(t)
	tr := appImport(t, r)
	dir := path.Dir(tr.rel) + "/"
	if src, e := fillLocalCover(r, tr); src != "" || e != nil {
		t.Fatalf("unexpected local artwork %q %v", src, e)
	}
	if src, e := saveOnlineCover(r, tr, p, "deezer"); src != "online" || e != nil {
		t.Fatalf("save %q %v", src, e)
	}
	if src, e := saveOnlineCover(r, tr, j, "deezer"); src != "online" || e != nil {
		t.Fatalf("retry %q %v", src, e)
	}
	appCheckFile(t, r, dir+"cover.png", p)
	// A tag editor added artwork while an earlier query was in flight.
	appWrite(t, r, tr.rel, coverTestMP3(j))
	if src, e := saveOnlineCover(r, tr, j, "deezer"); src != "skipped" || e != nil {
		t.Fatalf("stale song %q %v", src, e)
	}
	tr = appOnlyTrack(t, r)
	if src, e := fillLocalCover(r, tr); src != "embedded" || e != nil {
		t.Fatalf("upgrade %q %v", src, e)
	}
	if exists(r, dir+"cover.png") {
		t.Fatal("stale online art remains")
	}
	appCheckFile(t, r, dir+"cover.jpg", j)
	appOK(t, attachment(r, tr, "cover", bytes.NewReader(p)))
	appBackup(t, r, "*_cover.jpg", j)
	if exists(r, dir+"cover.jpg") || exists(r, dir+coverMarker) {
		t.Fatal("manual replacement retained auto files")
	}
	if src, e := fillLocalCover(r, tr); src != "manual" || e != nil {
		t.Fatalf("manual override %q %v", src, e)
	}
	tr = appOnlyTrack(t, r)
	if tr.CoverSource != "manual" || tr.Embedded || tr.Cover != "cover.png" {
		t.Fatalf("manual priority %+v", tr)
	}
	appCheckFile(t, r, dir+"cover.png", p)
}

func TestCoverStoreProtectManual(t *testing.T) {
	j, p := coverTestImages(t)
	for _, name := range coverNames {
		t.Run(name, func(t *testing.T) {
			r := appSandbox(t)
			tr := appImport(t, r)
			dir := path.Dir(tr.rel) + "/"
			if name == "cover.png" {
				if _, err := saveOnlineCover(r, tr, p, "deezer"); err != nil {
					t.Fatal(err)
				}
			}
			appWrite(t, r, dir+name, j)
			if src, e := saveOnlineCover(r, tr, p, "deezer"); src != "manual" || e != nil {
				t.Fatalf("late manual cover %q %v", src, e)
			}
			if got := readCoverSource(r, tr); got != "manual" {
				t.Fatalf("source %q", got)
			}
			appCheckFile(t, r, dir+name, j)
			if name != "cover.png" && exists(r, dir+"cover.png") {
				t.Fatal("manual picture shadowed")
			}
		})
	}
}

func TestCoverStoreInvalid(t *testing.T) {
	_, p := coverTestImages(t)
	r := appSandbox(t)
	appWrite(t, r, plugin, []byte("marker"))
	audio := coverTestMP3(p[:len(p)-15])
	_, err := putSong(r, "broken-picture.mp3", bytes.NewReader(audio))
	appOK(t, err)
	tr := appOnlyTrack(t, r)
	if tr.Cover != "" || tr.Embedded || tr.Issue != "" {
		t.Fatalf("invalid image affected import %+v", tr)
	}
	dir := path.Dir(tr.rel) + "/"
	var big bytes.Buffer
	appOK(t, png.Encode(&big, image.NewRGBA(image.Rect(0, 0, 3001, 1))))
	for _, b := range [][]byte{nil, []byte("<svg/>"), p[:len(p)-15], big.Bytes(), make([]byte, stationArtLimit+1)} {
		if _, e := saveOnlineCover(r, tr, b, "deezer"); e == nil {
			t.Fatal("accepted bad online image")
		}
	}
	if exists(r, dir+coverMarker) || exists(r, dir+"cover.png") {
		t.Fatal("partial image left behind")
	}
	appCheckFile(t, r, tr.rel, audio)
}

func TestCoverStoreOwnership(t *testing.T) {
	_, p := coverTestImages(t)
	for _, tc := range []string{"unowned", "other-dir", "lost-marker", "mixed-folder", "link", "bad-marker", "moved"} {
		t.Run(tc, func(t *testing.T) {
			r := appSandbox(t)
			tr := appImport(t, r)
			dir := path.Dir(tr.rel) + "/"
			switch tc {
			case "unowned":
				tr.Owned = false
			case "other-dir":
				dir = "other/" + tr.ID + "/"
				tr.rel = dir + tr.File
				appWrite(t, r, tr.rel, sample)
				appWrite(t, r, dir+"tidefm.track", []byte(trackMarker))
			case "lost-marker":
				appOK(t, r.Remove(dir+"tidefm.track"))
			case "mixed-folder":
				appWrite(t, r, dir+"another.mp3", sample)
			case "link":
				if err := r.Symlink("tidefm.track", dir+"cover.jpg"); err != nil {
					t.Skip(err)
				}
			case "bad-marker":
				appWrite(t, r, dir+coverMarker, []byte("online ../../other"))
			case "moved":
				appOK(t, toggleTrack(r, tr))
			}
			if src, e := saveOnlineCover(r, tr, p, "deezer"); src != "skipped" || e != nil {
				t.Fatalf("unsafe write %q %v", src, e)
			}
			if attachment(r, tr, "cover", bytes.NewReader(p)) == nil || exists(r, dir+"cover.png") {
				t.Fatal("unsafe manual write")
			}
			if tc == "bad-marker" {
				appCheckFile(t, r, dir+coverMarker, []byte("online ../../other"))
			}
			if tc == "link" {
				appCheckFile(t, r, dir+"tidefm.track", []byte(trackMarker))
			}
		})
	}
}

func TestCoverStoreLargeID3(t *testing.T) {
	// Keep reading text metadata after a multi-megabyte APIC frame.
	b := coverTestMP3(make([]byte, (2<<20)+10))
	p := path.Join(t.TempDir(), "song.mp3")
	appOK(t, os.WriteFile(p, b, 0600))
	got, e := probeAudio(p)
	appOK(t, e)
	if got.Album != "海岸" {
		t.Fatalf("missing album %+v", got)
	}
}
