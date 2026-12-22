// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"image"
	"io"
	"net/http"
	"os"
)

// Album art is read from bounded metadata blocks only. Skip unknown picture
// encodings rather than guessing image offsets from arbitrary audio bytes.
const (
	maxAlbumTag    = probeMaxTag
	maxAlbumHeader = 128 << 10
	maxAlbumFrames = 128
)

type albumBlock struct {
	left, size int64
}

func (b albumBlock) read(f *os.File, off, n int64) []byte {
	if off < 0 || n <= 0 || n > maxAlbumHeader || off > b.size-n {
		return nil
	}
	buf := make([]byte, n)
	if _, err := f.ReadAt(buf, b.left+off); err != nil {
		return nil
	}
	return buf
}

func (b albumBlock) valid(f *os.File) bool {
	if b.size <= 0 || b.size > stationArtLimit {
		return false
	}
	cfg, typ, err := image.DecodeConfig(io.NewSectionReader(f, b.left, min(b.size, maxAlbumHeader)))
	return err == nil && (typ == "png" || typ == "jpeg") && cfg.Width > 0 && cfg.Height > 0 && cfg.Width <= 3000 && cfg.Height <= 3000
}

func (b albumBlock) apic(f *os.File, legacy bool) (albumBlock, bool) {
	if b.size > stationArtLimit+maxAlbumHeader {
		return albumBlock{}, false
	}
	h := b.read(f, 0, min(b.size, maxAlbumHeader))
	if len(h) < 6 || h[0] > 3 {
		return albumBlock{}, false
	}
	pos := 4 // ID3v2.2 PIC uses a fixed 3 byte format, later APIC uses a MIME string.
	if !legacy {
		n := bytes.IndexByte(h[1:], 0)
		if n < 0 || n > 255 {
			return albumBlock{}, false
		}
		pos = 2 + n
	}
	if pos >= len(h) {
		return albumBlock{}, false
	}
	front := h[pos] == 3
	pos++
	stride := 1
	if h[0] == 1 || h[0] == 2 {
		stride = 2
	}
	for ; pos+stride <= len(h); pos += stride {
		if h[pos] == 0 && (stride == 1 || h[pos+1] == 0) {
			skip := int64(pos + stride)
			return albumBlock{b.left + skip, b.size - skip}, front
		}
	}
	return albumBlock{}, false
}

func (b albumBlock) id3Picture(f *os.File, version byte, ext bool) albumBlock {
	start := int64(0)
	if ext {
		h := b.read(f, 0, 4)
		if len(h) != 4 || version == 2 {
			return albumBlock{}
		}
		start = int64(probeBE.Uint32(h)) + 4
		if version == 4 {
			start = int64(probeSync(h))
		}
		if start < 6 || start >= b.size {
			return albumBlock{}
		}
	}
	var other albumBlock
	for i := 0; i < maxAlbumFrames; i++ {
		h := b.read(f, start, 10)
		if h == nil || h[0] == 0 {
			break
		}
		frameLen, headerLen := int64(probeBE.Uint32(h[4:8])), int64(10)
		picture := string(h[:4]) == "APIC" && h[9] == 0
		if version == 4 {
			frameLen = int64(probeSync(h[4:8]))
		}
		if version == 2 {
			frameLen = int64(probeBE.Uint32(h[2:6]) & 0xffffff)
			headerLen = 6
			picture = string(h[:3]) == "PIC"
		}
		start += headerLen
		if frameLen <= 0 || frameLen > b.size-start {
			break
		}
		if picture {
			frame := albumBlock{b.left + start, frameLen}
			candidate, front := frame.apic(f, version == 2)
			if (front || other.size == 0) && candidate.valid(f) {
				if front {
					return candidate
				}
				other = candidate
			}
		}
		start += frameLen
	}
	return other
}

func (b albumBlock) flacPicture(f *os.File) (albumBlock, bool) {
	h := b.read(f, 0, 8)
	if h == nil {
		return albumBlock{}, false
	}
	front := probeBE.Uint32(h[:4]) == 3
	index := 8 + int64(probeBE.Uint32(h[4:]))
	desc := b.read(f, index, 4)
	if desc == nil {
		return albumBlock{}, false
	}
	index += 4 + int64(probeBE.Uint32(desc)) + 16 // skip dimension, depth and palette fields
	rawLen := b.read(f, index, 4)
	if rawLen == nil {
		return albumBlock{}, false
	}
	index += 4
	length := int64(probeBE.Uint32(rawLen))
	if length != b.size-index {
		return albumBlock{}, false
	}
	return albumBlock{b.left + index, length}, front
}

func embeddedPicture(f *os.File) albumBlock {
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return albumBlock{}
	}
	head := albumBlock{0, min(info.Size(), maxAlbumTag)}
	h := head.read(f, 0, 10)
	if h == nil {
		return albumBlock{}
	}
	offset := int64(0)
	if string(h[:3]) == "ID3" && h[3] >= 2 && h[3] <= 4 {
		n := int64(probeSync(h[6:]))
		if n < 0 || n > head.size-10 {
			return albumBlock{}
		}
		if h[5]&0x80 == 0 {
			tag := albumBlock{10, n}
			if pic := tag.id3Picture(f, h[3], h[5]&0x40 != 0); pic.size > 0 {
				return pic
			}
		}
		offset = 10 + n
		if h[3] == 4 && h[5]&0x10 != 0 {
			offset += 10
		}
	}
	if string(head.read(f, offset, 4)) != "fLaC" {
		return albumBlock{}
	}
	offset += 4
	var other albumBlock
	for i := 0; i < maxAlbumFrames; i++ {
		v := head.read(f, offset, 4)
		if v == nil {
			break
		}
		size := int64(probeBE.Uint32(v) & 0xffffff)
		offset += 4
		if size > head.size-offset {
			break
		}
		if v[0]&0x7f == 6 {
			block := albumBlock{offset, size}
			candidate, front := block.flacPicture(f)
			if (front || other.size == 0) && candidate.valid(f) {
				if front {
					return candidate
				}
				other = candidate
			}
		}
		if v[0]&0x80 != 0 {
			break
		}
		offset += size
	}
	return other
}

func hasAlbum(root *os.Root, track Track) bool {
	if track.Issue != "" || (track.Format != "MP3" && track.Format != "FLAC") {
		return false
	}
	if track.Cover != "" {
		return track.CoverSource == "embedded"
	}
	f, e := root.Open(track.rel)
	if e != nil {
		return false
	}
	defer f.Close()
	pic := embeddedPicture(f)
	if pic.size == 0 {
		return false
	}
	// Do not advertise a broken preview for a truncated picture with a
	// structurally valid header. Imported artwork usually has a sidecar.
	_, _, err := image.Decode(io.NewSectionReader(f, pic.left, pic.size))
	return err == nil
}

func (a *app) albumImage(w http.ResponseWriter, r *http.Request) {
	a.Lock()
	t, ok := a.byID[r.URL.Query().Get("id")]
	if a.root == nil || !ok || !t.Embedded || !exists(a.root, t.rel) {
		a.Unlock()
		http.NotFound(w, r)
		return
	}
	f, e := a.root.Open(t.rel)
	a.Unlock()
	if e != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	// Recheck offsets after open in case a different file replaced the song.
	b := embeddedPicture(f)
	if b.size <= 0 {
		http.NotFound(w, r)
		return
	}
	// A fresh PNG excludes tag metadata, JPEG application markers and suffixes.
	img, e := stationUpload(io.NewSectionReader(f, b.left, b.size))
	if e != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	_, _ = w.Write(img)
}
