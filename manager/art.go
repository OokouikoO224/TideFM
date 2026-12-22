// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg"
	"image/png"
	"io"
	"math"
	"net/http"
	"os"
	"sync"
	"unicode/utf8"
)

const stationArtName = "TideFM-station.png"
const stationArtFile = dataDir + "/" + stationArtName
const stationArtLimit = 4 << 20
const stationArtSide = 256

// Presets are rendered offline by the manager. No fonts, external files or web services.
type artRGB struct{ r, g, b float64 }

func (a artRGB) blend(b artRGB, t float64) artRGB {
	t = math.Max(0, math.Min(t, 1))
	return artRGB{a.r + (b.r-a.r)*t, a.g + (b.g-a.g)*t, a.b + (b.b-a.b)*t}
}

func sunsetPixel(x, y float64) artRGB {
	u := math.Abs(x - 128)
	sky := artRGB{13, 31, 62}.blend(artRGB{171, 78, 112}, y/110)
	sky = sky.blend(artRGB{255, 143, 81}, (y-36)/96)
	dist := math.Hypot(u, y-106)
	c := sky.blend(artRGB{255, 173, 94}, 0.66*(1-dist/127))
	if dist < 69 && (y < 90 || math.Mod(y-90, 11) < 10-(y-90)*0.073) {
		c = artRGB{255, 246, 167}.blend(artRGB{255, 108, 62}, (y-51)/92)
	}
	if y > 145 {
		c = artRGB{46, 93, 122}.blend(artRGB{16, 24, 47}, (y-145)/100)
		wave := math.Sin(y*.574) + .4*math.Sin(y*.832)
		if u < (32+wave*17)*(1-(y-145)/82) && math.Mod(y-145, 8) < 4 {
			c = artRGB{255, 178, 110}.blend(artRGB{216, 70, 90}, (y-145)/83)
		} else if math.Mod(y+7*math.Sin(x*.018+y*.02), 16) < 1.5 {
			c = c.blend(artRGB{116, 212, 204}, .28)
		}
	} else if y > 158-u*.39+math.Sin(.054*x)*5 {
		c = artRGB{46, 46, 84}
	}
	if y > 183-u*.41+math.Sin(.057*x)*6 {
		c = artRGB{23, 33, 57}
	}
	if y > 227-u*.45+math.Sin(.052*x)*8 {
		c = artRGB{8, 26, 41}
	}
	// Two cut-paper palm silhouettes.
	for _, p := range [][4]float64{{53, 74, 1, 1}, {203, 115, .69, -1}} {
		X := (x - p[0]) * p[3] / p[2]
		Y := (y - p[1]) / p[2]
		if Y > 0 && Y < 161 && math.Abs(X+Y*.38-Y*Y*.0013) < 2.0+Y*.022 {
			return artRGB{10, 24, 40}
		}
		if math.Abs(X) > 70 || math.Abs(Y) > 65 {
			continue
		}
		for _, v := range [][3]float64{{-59, 17, 22}, {-37, -27, 9}, {-22, 39, 24}, {33, -31, 14}, {65, 4, 21}, {46, 33, 18}, {19, 46, 13}} {
			t := X / v[0]
			if t <= 0 || t >= 1 {
				continue
			}
			h := t*v[1] - 4*t*(1-t)*v[2]
			if math.Abs(Y-h) < (6.0+math.Cos(X*1.5))*math.Pow(4*t*(1-t), .68)+.75 {
				return artRGB{10, 24, 40}
			}
		}
	}
	return c
}

func vinylPixel(x, y float64) artRGB {
	x -= 128
	y -= 128
	d := math.Hypot(x, y)
	a := math.Atan2(y, x)
	c := artRGB{252, 120, 134}.blend(artRGB{115, 69, 198}, (x+y+150)/285)
	if math.Mod(x*.65+y+460, 71) < 2 {
		c = c.blend(artRGB{255, 211, 166}, .24)
	}
	if d < 98 {
		c = artRGB{13, 15, 46}
		glint := math.Pow(math.Abs(math.Sin(a+.79)), 12)
		c = c.blend(artRGB{93, 104, 207}, glint*.73)
		if d > 47 && d < 92 && math.Mod(d-47, 5) < 1.6 {
			c = c.blend(artRGB{214, 163, 253}, .31+glint*.15)
		}
		if d > 96.5 {
			return artRGB{220, 178, 255}
		}
		if d < 40 {
			c = artRGB{255, 231, 150}.blend(artRGB{255, 94, 124}, (y+27)/65)
			if d < 32 && d > 29 {
				c = artRGB{135, 45, 103}
			}
			if d < 8 {
				c = artRGB{18, 16, 44}
			}
		}
	}
	// A turquoise orbital arc passes behind the upper half of the record.
	u := x*.866 - y*.5
	v := x*.5 + y*.866
	if (v > 0 || d > 98) && math.Abs(math.Hypot(u/124, v/52)-1) < .038 {
		c = artRGB{123, 246, 234}
	}
	if math.Hypot(x-102, y+37) < 8 {
		return artRGB{253, 252, 202}
	}
	for _, p := range [][3]float64{{-83, -80, 14}, {69, 91, 16}, {86, 73, 7}} {
		if math.Sqrt(math.Abs(x-p[0]))+math.Sqrt(math.Abs(y-p[1])) < math.Sqrt(p[2]) {
			return artRGB{255, 252, 214}
		}
	}
	return c
}

func pulsePixel(x, y float64) artRGB {
	x -= 128
	y -= 128
	d := math.Hypot(x, y)
	c := artRGB{12, 33, 53}.blend(artRGB{8, 141, 140}, 1-d/200)
	if d > 33 && d < 146 && math.Mod(d, 13) < 1.8 {
		c = c.blend(artRGB{71, 239, 216}, .22)
	}
	if d > 97 && d < 101 {
		return artRGB{107, 239, 221}
	}
	if d > 86 && d < 90 && math.Mod(math.Atan2(y, x)+math.Pi, math.Pi/12) < .18 {
		return artRGB{121, 243, 213}
	}
	for n, height := range [...]float64{8, 27, 16, 48, 69, 39, 20, 36, 8} {
		if math.Hypot(x-float64(n-4)*18, math.Max(0, math.Abs(y)-height)) < 6 {
			return artRGB{252, 245, 172}.blend(artRGB{104, 255, 210}, (y+58)/112)
		}
	}
	return c
}

func encodeArt(pixel func(float64, float64) artRGB) ([]byte, error) {
	im := image.NewRGBA(image.Rect(0, 0, stationArtSide, stationArtSide))
	// Four subpixel samples per pixel keep curved details clean on the radio wheel.
	for y := 0; y < stationArtSide; y++ {
		for x := 0; x < stationArtSide; x++ {
			var sum artRGB
			for _, u := range [...]float64{.25, .75} {
				for _, v := range [...]float64{.25, .75} {
					p := pixel(float64(x)+u, float64(y)+v)
					sum.r += p.r
					sum.g += p.g
					sum.b += p.b
				}
			}
			im.SetRGBA(x, y, color.RGBA{uint8(sum.r/4 + .5), uint8(sum.g/4 + .5), uint8(sum.b/4 + .5), 255})
		}
	}
	var b bytes.Buffer
	err := png.Encode(&b, im)
	return b.Bytes(), err
}

func cachedArt(pixel func(float64, float64) artRGB) func() ([]byte, error) {
	return sync.OnceValues(func() ([]byte, error) { return encodeArt(pixel) })
}

var stationPresets = map[string]func() ([]byte, error){
	"sunset": cachedArt(sunsetPixel),
	"vinyl":  cachedArt(vinylPixel),
	"pulse":  cachedArt(pulsePixel),
}

func stationPreset(id string) ([]byte, error) {
	render, ok := stationPresets[id]
	if !ok {
		return nil, fmt.Errorf("未知台标，请重新选择")
	}
	return render()
}

func stationUpload(r io.Reader) ([]byte, error) {
	raw, e := io.ReadAll(io.LimitReader(r, stationArtLimit+1))
	if e != nil || len(raw) > stationArtLimit {
		return nil, fmt.Errorf("台标文件不能超过 4 MB")
	}
	cfg, format, e := image.DecodeConfig(bytes.NewReader(raw))
	if e != nil || (format != "jpeg" && format != "png") || cfg.Width > 3000 || cfg.Height > 3000 || cfg.Width < 1 || cfg.Height < 1 {
		return nil, fmt.Errorf("请选择长边不超过 3000 像素的 JPG 或 PNG")
	}
	im, _, e := image.Decode(bytes.NewReader(raw))
	if e != nil {
		return nil, fmt.Errorf("无法读取台标图片，请检查文件")
	}
	side := min(cfg.Width, cfg.Height)
	return encodeArt(func(x, y float64) artRGB {
		px, py := (cfg.Width-side)/2+int(x*float64(side)/stationArtSide), (cfg.Height-side)/2+int(y*float64(side)/stationArtSide)
		r, g, b, a := im.At(px, py).RGBA()
		alpha := float64(65535-a) / 65535
		return artRGB{float64(r)/257 + alpha*12, float64(g)/257 + alpha*24, float64(b)/257 + alpha*31}
	})
}

func artFileBytes(root *os.Root, p string, limit int64) ([]byte, error) {
	fi, e := root.Lstat(p)
	if e != nil {
		return nil, e
	}
	if !fi.Mode().IsRegular() || fi.Size() > limit {
		return nil, fmt.Errorf("无法安全读取 %s，请先备份并检查文件", p)
	}
	return root.ReadFile(p)
}

func saveStationArt(root *os.Root, id string, r io.Reader) error {
	if running() {
		return fmt.Errorf("请退出游戏后再更换电台封面")
	}
	if !exists(root, plugin) || !exists(root, ini) {
		return fmt.Errorf("请先安装或修复电台")
	}
	if e := privateDir(root, dataDir); e != nil {
		return e
	}
	var img []byte
	var e error
	if id == "upload" {
		img, e = stationUpload(r)
	} else {
		img, e = stationPreset(id)
	}
	if e != nil {
		return e
	}
	original, e := artFileBytes(root, ini, 1<<20)
	if e != nil {
		return e
	}
	if !utf8.Valid(original) {
		return fmt.Errorf("radio.ini 编码异常，请检查 UTF-8 设置")
	}
	revised := patchIni(original, map[string]string{"custom_logo": stationArtName, "station_icon": "-1"})
	old, e := artFileBytes(root, stationArtFile, stationArtLimit)
	hadFile := e == nil
	if e != nil && !os.IsNotExist(e) {
		return e
	}
	changeImage, changeConfig := !bytes.Equal(old, img), !bytes.Equal(original, revised)
	if !changeImage && !changeConfig {
		return nil
	}
	if e = mkdir(root, backupDir); e != nil {
		return e
	}
	stampID := stamp()
	if changeConfig {
		if e = writeNew(root, backupDir+"/radio-"+stampID+".ini.bak", original); e != nil {
			return e
		}
	}
	if changeImage && hadFile {
		if e = writeNew(root, backupDir+"/station-"+stampID+".png.bak", old); e != nil {
			return e
		}
	}
	if changeImage {
		if hadFile {
			e = atomicWrite(root, stationArtFile, img)
		} else {
			e = writeNew(root, stationArtFile, img)
		}
		if e != nil {
			return e
		}
	}
	if changeConfig {
		if e = atomicWrite(root, ini, revised); e != nil && changeImage {
			var undo error
			if hadFile {
				undo = atomicWrite(root, stationArtFile, old)
			} else {
				undo = root.Remove(stationArtFile)
			}
			if undo != nil {
				return fmt.Errorf("配置写入及恢复失败，请检查 TideFM-backup。%w", e)
			}
		}
	}
	return e
}

// Only reveal the managed image. Never resolve an arbitrary path from the ini or request.
func (a *app) stationImage(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("preset")
	var data []byte
	var e error
	if id != "" {
		data, e = stationPreset(id)
	} else {
		a.Lock()
		if a.root != nil && exists(a.root, ini) && exists(a.root, stationArtFile) {
			config, err := artFileBytes(a.root, ini, 1<<20)
			if err == nil && getIni(config)["custom_logo"] == stationArtName {
				data, e = artFileBytes(a.root, stationArtFile, stationArtLimit)
			}
		}
		a.Unlock()
	}
	if e != nil {
		http.NotFound(w, r)
		return
	}
	if len(data) == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	_, _ = w.Write(data)
}
