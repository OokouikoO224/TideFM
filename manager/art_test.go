// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"testing"
)

func verifyStationPNG(t *testing.T, data []byte) image.Image {
	t.Helper()
	img, err := png.Decode(bytes.NewReader(data))
	appOK(t, err)
	if img.Bounds() != image.Rect(0, 0, 256, 256) {
		t.Fatal("station logo must be square and 256x256")
	}
	return img
}

func TestStationArtAPI(t *testing.T) {
	api := newTestAPI(t)
	api.selectRunner(t)
	root := api.app.root
	api.send(t, api.request("GET", "station-art", nil), 204)
	api.send(t, api.request("GET", "station-art?preset=../../radio.ini", nil), 404)
	api.send(t, api.request("POST", "art?preset=sunset", nil), 400)
	api.json(t, "POST", "install", nil, nil)
	// Start from a user's unrelated custom logo file and setting.
	if exists(root, stationArtFile) {
		appOK(t, root.Remove(stationArtFile))
	}
	old := []byte("; settings\r\nstation_name=海湾\r\nstation_icon=4\r\ncustom_logo=personal.png\r\nlogo_hook=0\r\n")
	appWrite(t, root, ini, old)
	appWrite(t, root, dataDir+"/personal.png", []byte("old logo"))
	api.send(t, api.request("GET", "station-art", nil), 204)
	wrong := api.request("POST", "art?preset=sunset", nil)
	wrong.Header.Del("X-Runner")
	api.send(t, wrong, 400)
	api.send(t, api.request("POST", "art?preset=fake", nil), 400)
	api.send(t, api.request("POST", "art?preset=upload", []byte("malformed")), 400)
	appCheckFile(t, root, ini, old)
	prev := []byte(nil)
	for n, id := range []string{"sunset", "vinyl", "pulse"} {
		r := api.send(t, api.request("GET", "station-art?preset="+id, nil), 200)
		img := r.Body.Bytes()
		verifyStationPNG(t, img)
		if bytes.Equal(img, prev) {
			t.Fatal("presets must be distinct")
		}
		api.json(t, "POST", "art?preset="+id, nil, nil)
		if n == 0 {
			appBackup(t, root, "*.ini.bak", old)
		}
		if n == 1 {
			appBackup(t, root, "*.png.bak", prev)
		}
		appCheckFile(t, root, stationArtFile, img)
		appCheckFile(t, root, dataDir+"/personal.png", []byte("old logo"))
		current := api.send(t, api.request("GET", "station-art", nil), 200)
		if !bytes.Equal(img, current.Body.Bytes()) {
			t.Fatal("preview and saved logo differ")
		}
		prev = img
	}
	b, err := root.ReadFile(ini)
	appOK(t, err)
	m := getIni(b)
	if m["logo_hook"] != "0" || m["station_name"] != "海湾" || m["custom_logo"] != stationArtName || m["station_icon"] != "-1" {
		t.Fatal("unexpected settings", m)
	}
	// A non-square JPEG should be center-cropped and re-encoded as PNG.
	wide := image.NewRGBA(image.Rect(0, 0, 160, 40))
	for x := 0; x < 160; x++ {
		for y := 0; y < 40; y++ {
			col := color.RGBA{240, 10, 10, 255}
			if x >= 60 && x < 100 {
				col = color.RGBA{12, 230, 14, 255}
			}
			wide.SetRGBA(x, y, col)
		}
	}
	var jpegData bytes.Buffer
	appOK(t, jpeg.Encode(&jpegData, wide, nil))
	var preview struct{ PNG []byte }
	api.json(t, "POST", "art?preset=upload&preview=1", jpegData.Bytes(), &preview)
	appCheckFile(t, root, stationArtFile, prev)
	processed := verifyStationPNG(t, preview.PNG)
	r, g, _, a := processed.At(12, 120).RGBA()
	if g <= r || a != 65535 {
		t.Fatal("logo center crop failed")
	}
	api.json(t, "POST", "art?preset=upload", preview.PNG, nil)
	appCheckFile(t, root, stationArtFile, preview.PNG)
	api.send(t, api.request("POST", "art?preset=upload", make([]byte, stationArtLimit+1)), 400)
	appCheckFile(t, root, stationArtFile, preview.PNG)
}

func TestStationArtRejectLink(t *testing.T) {
	root := appSandbox(t)
	appWrite(t, root, plugin, []byte("existing plugin"))
	appWrite(t, root, ini, []byte("custom_logo=logo.png\n"))
	if err := os.Symlink("radio.ini", root.Name()+"/"+stationArtFile); err != nil {
		t.Skip("symlinks unavailable")
	}
	if saveStationArt(root, "pulse", nil) == nil {
		t.Fatal("accepted symlink as destination")
	}
	appCheckFile(t, root, ini, []byte("custom_logo=logo.png\n"))
}
