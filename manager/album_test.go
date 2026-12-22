// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"image/jpeg"
	"os"
	"testing"
)

func testTagLen(n int, syncSafe bool) []byte {
	if syncSafe {
		return []byte{byte(n>>21) & 127, byte(n>>14) & 127, byte(n>>7) & 127, byte(n) & 127}
	}
	return probeBE.AppendUint32(nil, uint32(n))
}

func testID3Picture(version byte, img []byte) []byte {
	raw := []byte("\x01image/jpeg\x00\x03\xff\xfeA\x00\x00\x00")
	raw = append(raw, img...)
	name := "APIC"
	if version == 2 {
		name = "PIC"
		raw = append([]byte("\x00JPG\x03\x00"), img...)
	}
	frame := []byte(name)
	if version == 2 {
		frame = append(frame, testTagLen(len(raw), false)[1:]...)
	} else {
		frame = append(frame, testTagLen(len(raw), version == 4)...)
		frame = append(frame, 0, 0)
	}
	frame = append(frame, raw...)
	full := []byte{'I', 'D', '3', version, 0, 0}
	full = append(full, testTagLen(len(frame), true)...)
	return append(full, frame...)
}

func testFLACPicture(img []byte) []byte {
	body := []byte{}
	body = probeBE.AppendUint32(body, 3)
	body = probeBE.AppendUint32(body, 9)
	body = append(body, "image/png"...)
	body = probeBE.AppendUint32(body, 0)
	for _, n := range []int{256, 256, 24, 0, len(img)} {
		body = probeBE.AppendUint32(body, uint32(n))
	}
	body = append(body, img...)
	head := []byte{'f', 'L', 'a', 'C', 0x86}
	head = append(head, testTagLen(len(body), false)[1:]...)
	return append(head, body...)
}

func TestAlbumPictures(t *testing.T) {
	preset, e := stationPreset("pulse")
	appOK(t, e)
	var jpg bytes.Buffer
	appOK(t, jpeg.Encode(&jpg, verifyStationPNG(t, preset), nil))
	f, err := os.CreateTemp(t.TempDir(), "meta")
	appOK(t, err)
	defer f.Close()
	for _, fixture := range []struct{ meta, expected []byte }{
		{testID3Picture(2, jpg.Bytes()), jpg.Bytes()},
		{testID3Picture(3, jpg.Bytes()), jpg.Bytes()},
		{testID3Picture(4, jpg.Bytes()), jpg.Bytes()},
		{testFLACPicture(preset), preset},
		{testFLACPicture(jpg.Bytes()), jpg.Bytes()},
		{testID3Picture(3, []byte("<svg onload='evil()'/>")), nil},
		{testFLACPicture([]byte("not an image")), nil},
		{testFLACPicture(preset)[:32], nil},
		{testID3Picture(4, preset)[:51], nil},
		{[]byte("ID3\x04\x00\x00\x7f\x7f\x7f\x7f"), nil},
		{[]byte("fLaC\x86\xff\xff\xff\x01\x02"), nil},
	} {
		appOK(t, f.Truncate(0))
		_, err = f.WriteAt(fixture.meta, 0)
		appOK(t, err)
		got := embeddedPicture(f)
		if got.size != int64(len(fixture.expected)) {
			t.Fatalf("wrong image size %d, want %d", got.size, len(fixture.expected))
		}
		if got.size > 0 && !bytes.Equal(fixture.meta[got.left:got.left+got.size], fixture.expected) {
			t.Fatal("incorrect album image offset")
		}
	}
}

func TestEmbeddedAlbumAPI(t *testing.T) {
	api := newTestAPI(t)
	api.selectRunner(t)
	api.json(t, "POST", "install", nil, nil)
	cover, e := stationPreset("pulse")
	appOK(t, e)
	mp3 := sample
	if bytes.HasPrefix(mp3, []byte("ID3")) {
		mp3 = mp3[10+probeSync(mp3[6:10]):]
	}
	mp3 = append(testID3Picture(4, cover), mp3...)
	var upload struct{ ID string }
	api.json(t, "POST", "upload?name=Song.mp3", mp3, &upload)
	var tracks []Track
	api.json(t, "GET", "tracks", nil, &tracks)
	if len(tracks) != 1 || !tracks[0].Embedded || tracks[0].Cover != "cover.png" || tracks[0].CoverSource != "embedded" {
		t.Fatal("embedded art not detected")
	}
	api.send(t, api.request("GET", "album?id=..%2Fvodka.exe", nil), 404)
	img := api.send(t, api.request("GET", "album?id="+upload.ID, nil), 200)
	verifyStationPNG(t, img.Body.Bytes())
	if img.Header().Get("Content-Type") != "image/png" {
		t.Fatal("expected PNG content type")
	}
	api.json(t, "POST", "attach?id="+upload.ID+"&kind=cover", cover, nil)
	api.json(t, "GET", "tracks", nil, &tracks)
	if tracks[0].Embedded || tracks[0].Cover != "cover.png" {
		t.Fatal("a user's sidecar should take priority")
	}
	api.send(t, api.request("GET", "album?id="+upload.ID, nil), 404)
}
