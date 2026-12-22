package main

// This is a bounded container preflight, not a replacement for the game's decoder.
import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

type AudioInfo struct {
	Title    string
	Artist   string
	Album    string
	Seconds  float64
	Channels int
	Format   string
}

// Allow a 4 MiB image ahead of text tags, including base64 in Vorbis comments.
const probeMaxTag = 8 << 20

var probeBad = errors.New("音频头、数据长度或编码异常，请重新导出歌曲")
var probeBE = binary.BigEndian
var probeLE = binary.LittleEndian

type probeFile struct {
	f    *os.File
	size int64
}

func (f probeFile) read(off int64, n int) []byte {
	if off < 0 || n <= 0 || n > probeMaxTag || off > f.size-int64(n) {
		return nil
	}
	b := make([]byte, n)
	if _, err := f.f.ReadAt(b, off); err != nil {
		return nil
	}
	return b
}

func probeAudio(path string) (AudioInfo, error) {
	var a AudioInfo
	f, e := os.Open(path)
	if e != nil {
		return a, e
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil {
		return a, e
	}
	if !st.Mode().IsRegular() || st.Size() < 32 {
		return a, probeBad
	}
	r := probeFile{f, st.Size()}
	switch strings.ToLower(filepath.Ext(path)) {
	case ".wav":
		a.Format = "WAV"
		e = r.wave(&a)
	case ".mp3":
		a.Format = "MP3"
		e = r.mp3(&a)
	case ".flac":
		a.Format = "FLAC"
		e = r.flac(&a)
	case ".ogg":
		a.Format = "OGG"
		e = r.ogg(&a)
	default:
		return a, errors.New("请使用 MP3、FLAC、WAV 或 OGG Vorbis 文件")
	}
	if e != nil {
		return a, e
	}
	if a.Channels < 1 || a.Channels > 2 {
		return a, errors.New("车载电台只支持单声道和双声道音频")
	}
	if a.Seconds <= 0 {
		return a, probeBad
	}
	return a, nil
}

func probeText(b []byte) string {
	if len(b) > 4096 || !utf8.Valid(b) {
		return ""
	}
	s, _, _ := strings.Cut(string(b), "\x00")
	return strings.TrimSpace(strings.Map(func(c rune) rune {
		if unicode.IsControl(c) || c == '\uFEFF' {
			return -1
		}
		return c
	}, s))
}
func probeTags(a *AudioInfo, k, v string) {
	switch strings.ToUpper(k) {
	case "ALBUM", "IPRD", "TALB", "TAL":
		if a.Album == "" {
			a.Album = strings.TrimSpace(v)
		}
	case "ARTIST", "IART", "TPE1", "TP1":
		if a.Artist == "" {
			a.Artist = v
		}
	case "TITLE", "INAM", "TIT2", "TT2":
		if a.Title == "" {
			a.Title = v
		}
	}
}
func probeVorbisTags(a *AudioInfo, b []byte) {
	if len(b) < 8 {
		return
	}
	n := int(probeLE.Uint32(b))
	if n > len(b)-8 {
		return
	}
	b = b[4+n:]
	m := probeLE.Uint32(b)
	b = b[4:]
	for i := uint32(0); i < m && i < 4096 && len(b) >= 4; i++ {
		n = int(probeLE.Uint32(b))
		b = b[4:]
		if n > len(b) {
			return
		}
		if n <= 4096 {
			k, v, _ := strings.Cut(probeText(b[:n]), "=")
			probeTags(a, k, v)
		}
		b = b[n:]
	}
}

func probeSync(v []byte) int {
	n := 0
	for _, x := range v {
		if x >= 128 {
			return -1
		}
		n = n<<7 | int(x)
	}
	return n
}
func probeID3(a *AudioInfo, b []byte, ver byte) {
	for i := 0; i < 2048; i++ {
		k := ""
		n := 0
		if ver == 2 {
			if len(b) < 6 {
				return
			}
			k = string(b[:3])
			n = int(probeBE.Uint16(b[3:5]))<<8 | int(b[5])
			b = b[6:]
		} else {
			if len(b) < 10 {
				return
			}
			k = string(b[:4])
			n = int(probeBE.Uint32(b[4:8]))
			if ver == 4 {
				n = probeSync(b[4:8])
			}
			b = b[10:]
		}
		if n < 1 || n > len(b) {
			return
		}
		p := b[:n]
		b = b[n:]
		if n > 4096 || k[0] != 'T' {
			continue
		}
		raw := p[1:]
		var v string
		switch p[0] {
		case 0, 3:
			if p[0] == 0 && !utf8.Valid(raw) {
				var sb strings.Builder
				for _, x := range raw {
					sb.WriteRune(rune(x))
				}
				raw = []byte(sb.String())
			}
			v = probeText(raw)
		case 1, 2:
			var order binary.ByteOrder = probeBE
			if p[0] == 1 && !bytes.HasPrefix(raw, []byte{254, 255}) {
				order = probeLE
			}
			var u []uint16
			for len(raw) >= 2 {
				x := order.Uint16(raw)
				raw = raw[2:]
				if x == 0 {
					break
				}
				u = append(u, x)
			}
			v = probeText([]byte(string(utf16.Decode(u))))
		}
		probeTags(a, k, v)
	}
}

func (r probeFile) skipID3(a *AudioInfo) int64 {
	h := r.read(0, 10)
	if h == nil || string(h[:3]) != "ID3" {
		return 0
	}
	n := probeSync(h[6:])
	if n < 0 || h[3] < 2 || h[3] > 4 {
		return -1
	}
	if h[5]&0xc0 == 0 {
		probeID3(a, r.read(10, min(n, probeMaxTag)), h[3])
	}
	off := int64(n + 10)
	if h[3] == 4 && h[5]&16 != 0 {
		off += 10
	}
	return off
}

func (r probeFile) wave(a *AudioInfo) error {
	b := r.read(0, 12)
	if b == nil || string(b[:4]) != "RIFF" || string(b[8:]) != "WAVE" {
		return probeBad
	}
	end := int64(probeLE.Uint32(b[4:])) + 8
	if end > r.size {
		return probeBad
	}
	rate, block := 0, 0
	var size int64
	metaLeft := int64(probeMaxTag)
	pos := int64(12)
	for i := 0; pos+8 <= end && i < 1024; i++ {
		h := r.read(pos, 8)
		if h == nil {
			return probeBad
		}
		n := int64(probeLE.Uint32(h[4:]))
		pos += 8
		if n > end-pos {
			return probeBad
		}
		switch string(h[:4]) {
		case "fmt ":
			p := r.read(pos, int(min(n, 40)))
			if len(p) < 16 {
				return probeBad
			}
			enc := probeLE.Uint16(p)
			if enc == 65534 && len(p) == 40 {
				enc = probeLE.Uint16(p[24:])
			}
			a.Channels = int(probeLE.Uint16(p[2:]))
			rate = int(probeLE.Uint32(p[4:]))
			block = int(probeLE.Uint16(p[12:]))
			bits := int(probeLE.Uint16(p[14:]))
			if (enc != 1 && enc != 3) || bits < 8 || bits%8 != 0 || bits > 32 || enc == 3 && bits != 32 {
				return errors.New("请将 WAV 转换为标准 PCM 或 32 位浮点格式")
			}
			if rate < 1000 || rate > 768000 || block != a.Channels*bits/8 {
				return probeBad
			}
		case "data":
			size = n
		case "LIST":
			take := min(metaLeft, n, 65536)
			metaLeft -= take
			p := r.read(pos, int(take))
			if len(p) >= 4 && string(p[:4]) == "INFO" {
				for p = p[4:]; len(p) >= 8; {
					d := int(probeLE.Uint32(p[4:]))
					if d > len(p)-8 {
						break
					}
					probeTags(a, string(p[:4]), probeText(p[8:8+d]))
					p = p[min(len(p), 8+d+d%2):]
				}
			}
		case "id3 ", "ID3 ":
			take := min(metaLeft, n)
			metaLeft -= take
			if p := r.read(pos, int(take)); len(p) >= 10 && string(p[:3]) == "ID3" {
				probeID3(a, p[10:], p[3])
			}
		}
		pos += n + n%2
	}
	if block < 1 || rate == 0 || size < int64(block) || size%int64(block) != 0 {
		return probeBad
	}
	a.Seconds = float64(size) / float64(block*rate)
	return nil
}

func (r probeFile) flac(a *AudioInfo) error {
	p := r.skipID3(a)
	if string(r.read(p, 4)) != "fLaC" {
		return probeBad
	}
	p += 4
	var minFrame, maxFrame, maxBlock, samples int64
	var tagsRead bool
	for i := 0; i < 4096; i++ {
		h := r.read(p, 4)
		if h == nil {
			return probeBad
		}
		n := int(probeBE.Uint32(h) & 0xffffff)
		p += 4
		if int64(n) > r.size-p {
			return probeBad
		}
		kind := h[0] & 127
		if i == 0 {
			b := r.read(p, 34)
			if kind != 0 || n != 34 || b == nil || probeBE.Uint16(b) < 16 {
				return probeBad
			}
			maxBlock = int64(probeBE.Uint16(b[2:]))
			if maxBlock < int64(probeBE.Uint16(b)) {
				return probeBad
			}
			minFrame = int64(probeBE.Uint32(b[4:]) >> 8)
			maxFrame = int64(probeBE.Uint32(b[7:]) >> 8)
			x := probeBE.Uint64(b[10:])
			rate := x >> 44
			if rate == 0 {
				return probeBad
			}
			a.Channels = int(x>>41&7) + 1
			samples = int64(x & 0xfffffffff)
			a.Seconds = float64(samples) / float64(rate)
		} else if kind == 4 && !tagsRead {
			tagsRead = true
			probeVorbisTags(a, r.read(p, int(min(n, probeMaxTag))))
		}
		p += int64(n)
		if h[0]&128 != 0 {
			if r.size-p < minFrame*((samples+maxBlock-1)/maxBlock) {
				return probeBad
			}
			first := r.read(p, int(min(20, r.size-p)))
			if _, _, ok := probeFLACFrame(first, maxBlock); !ok {
				return probeBad
			}
			// A known maximum frame size bounds the final frame so an incomplete file
			// can be rejected without scanning the entire track.
			if maxFrame > 0 && maxFrame < 131072 && samples > 0 {
				tail := r.read(r.size-min(maxFrame, r.size-p), int(min(maxFrame, r.size-p)))
				found := false
				for j := len(tail) - 10; j >= 0; j-- {
					if tail[j] != 255 {
						continue
					}
					at, count, ok := probeFLACFrame(tail[j:], maxBlock)
					if ok && at+count == samples {
						found = true
						break
					}
				}
				if !found {
					return probeBad
				}
			}
			return nil
		}
	}
	return probeBad
}

// A FLAC frame has a variable-length sample or frame number and an 8-bit
// integrity check covering the header. Fixed-block files number frames.
func probeFLACFrame(b []byte, maxBlock int64) (int64, int64, bool) {
	if len(b) < 10 || b[0] != 255 || b[1]&254 != 248 || b[2]>>4 == 0 || b[2]&15 == 15 || b[3]&1 != 0 || b[3]>>4 > 10 {
		return 0, 0, false
	}
	n := 1
	value := int64(b[4])
	if value >= 128 {
		for n < 8 && b[4]&(128>>n) != 0 {
			n++
		}
		if n < 2 || n > 7 || len(b) < n+6 {
			return 0, 0, false
		}
		value &= int64(127 >> n)
		for i := 1; i < n; i++ {
			if b[4+i]&192 != 128 {
				return 0, 0, false
			}
			value = value<<6 | int64(b[4+i]&63)
		}
	}
	if b[1]&1 == 0 {
		value *= maxBlock
	}
	pos := 4 + n
	var count int64
	switch code := b[2] >> 4; code {
	case 1:
		count = 192
	case 2, 3, 4, 5:
		count = 576 << (code - 2)
	case 6:
		count = int64(b[pos]) + 1
		pos++
	case 7:
		count = int64(probeBE.Uint16(b[pos:])) + 1
		pos += 2
	default:
		count = 256 << (code - 8)
	}
	switch b[2] & 15 {
	case 12:
		pos++
	case 13, 14:
		pos += 2
	}
	if pos >= len(b) {
		return 0, 0, false
	}
	var crc byte
	for _, x := range b[:pos] {
		crc ^= x
		for i := 0; i < 8; i++ {
			if crc&128 == 0 {
				crc <<= 1
			} else {
				crc = crc<<1 ^ 7
			}
		}
	}
	return value, count, crc == b[pos]
}

type probeFrame struct{ rate, size, samples, channels int }

func probeMP3Frame(b []byte) (f probeFrame) {
	if len(b) < 4 || b[0] != 255 || b[1]&0xe6 != 0xe2 {
		return
	}
	ver := b[1] >> 3 & 3
	ri := b[2] >> 2 & 3
	bi := b[2] >> 4
	if ver == 1 || ri == 3 || bi == 0 || bi == 15 {
		return
	}
	f.rate = []int{44100, 48000, 32000}[ri]
	br := []int{0, 32, 40, 48, 56, 64, 80, 96, 112, 128, 160, 192, 224, 256, 320}[bi]
	f.samples = 1152
	if ver != 3 {
		f.rate /= 2
		if ver == 0 {
			f.rate /= 2
		}
		f.samples = 576
		br = []int{0, 8, 16, 24, 32, 40, 48, 56, 64, 80, 96, 112, 128, 144, 160}[bi]
	}
	f.channels = 2
	if b[3]>>6 == 3 {
		f.channels = 1
	}
	f.size = f.samples*125*br/f.rate + int(b[2]>>1&1)
	return
}

func (r probeFile) mp3(a *AudioInfo) error {
	off := r.skipID3(a)
	end := r.size
	if off < 0 || end-off < 8 {
		return probeBad
	}
	if tail := r.read(end-128, 128); tail != nil && string(tail[:3]) == "TAG" {
		end -= 128
		probeTags(a, "Title", probeText(tail[3:33]))
		probeTags(a, "Artist", probeText(tail[33:63]))
		probeTags(a, "Album", probeText(tail[63:93]))
	}
	b := r.read(off, int(min(end-off, 65536)))
	for i := 0; i < len(b)-4; i++ {
		f := probeMP3Frame(b[i:])
		if f.size == 0 || i+f.size >= len(b) {
			continue
		}
		g := probeMP3Frame(b[i+f.size:])
		if g.rate != f.rate || i+f.size+g.size > len(b) {
			continue
		}
		a.Channels = f.channels
		first := b[i : i+f.size]
		start := 36
		if f.channels == 1 {
			start = 21
		}
		if f.samples == 576 {
			start = 21
			if f.channels == 1 {
				start = 13
			}
		}
		var frames, trim int64
		if len(first) >= start+12 && (string(first[start:start+4]) == "Xing" || string(first[start:start+4]) == "Info") {
			flags := probeBE.Uint32(first[start+4:])
			if flags&1 != 0 {
				frames = int64(probeBE.Uint32(first[start+8:]))
			}
			if flags&3 == 3 && len(first) >= start+16 && int64(probeBE.Uint32(first[start+12:])) > end-off-int64(i)+16 {
				return probeBad
			}
			// Xing tags may store encoder priming and trailing padding in their LAME extension.
			ext := start + 8
			for bit, width := range []int{4, 4, 100, 4} {
				if flags&(1<<bit) != 0 {
					ext += width
				}
			}
			if ext+24 <= len(first) {
				switch string(first[ext : ext+4]) {
				case "LAME", "Lavc", "Lavf":
					tag := first[ext+21 : ext+24]
					trim = int64(tag[0])*16 + int64(tag[1]>>4) + int64(tag[1]&15)*256 + int64(tag[2])
				}
			}
		} else if len(first) >= 54 && string(first[36:40]) == "VBRI" {
			frames = int64(probeBE.Uint32(first[50:]))
		}
		if frames > 0 {
			if frames*24 > end-off || frames*int64(f.samples) <= trim {
				return probeBad
			}
			a.Seconds = float64(frames*int64(f.samples)-trim) / float64(f.rate)
		} else {
			pos := i
			count := 0
			for pos < len(b)-4 {
				curr := probeMP3Frame(b[pos:])
				if curr.rate != f.rate || pos+curr.size > len(b) {
					break
				}
				count++
				pos += curr.size
			}
			if count < 2 {
				return probeBad
			}
			a.Seconds = float64(end-off-int64(i)) * float64(count*f.samples) / float64(pos-i) / float64(f.rate)
		}
		return nil
	}
	return probeBad
}

// Verify the checksums on the Ogg pages read here, including the final
// granule position used as the duration.
var probeOGGTable = func() [256]uint32 {
	var table [256]uint32
	for i := range table {
		x := uint32(i) << 24
		for j := 0; j < 8; j++ {
			if x>>31 == 0 {
				x <<= 1
			} else {
				x = (x << 1) ^ 0x04c11db7
			}
		}
		table[i] = x
	}
	return table
}()

func probeOGGPage(h, segments, payload []byte) bool {
	want := probeLE.Uint32(h[22:])
	var got uint32
	for _, part := range [][]byte{h[:22], {0, 0, 0, 0}, h[26:], segments, payload} {
		for _, x := range part {
			got = (got << 8) ^ probeOGGTable[byte(got>>24)^x]
		}
	}
	return got == want
}

func (r probeFile) ogg(a *AudioInfo) error {
	var pos int64
	var serial, rate uint32
	var packet []byte
	packets := 0
	for page := 0; page < 256 && pos < probeMaxTag && packets < 4; page++ {
		h := r.read(pos, 27)
		if h == nil || string(h[:5]) != "OggS\x00" {
			return probeBad
		}
		if page == 0 {
			serial = probeLE.Uint32(h[14:])
			if h[5]&2 == 0 {
				return probeBad
			}
		}
		if probeLE.Uint32(h[14:]) != serial {
			return probeBad
		}
		pos += 27
		seg := r.read(pos, int(h[26]))
		pos += int64(len(seg))
		length := 0
		for _, v := range seg {
			length += int(v)
		}
		p := r.read(pos, length)
		if p == nil || !probeOGGPage(h, seg, p) {
			return probeBad
		}
		pos += int64(length)
		for _, v := range seg {
			packet = append(packet, p[:int(v)]...)
			p = p[int(v):]
			if v == 255 {
				continue
			}
			if packets < 3 {
				if len(packet) < 7 || string(packet[1:7]) != "vorbis" || int(packet[0]) != 1+packets*2 {
					return errors.New("OGG 需要使用 Vorbis 编码，请检查文件或转换为 MP3")
				}
				if packets == 0 {
					if len(packet) != 30 || packet[29]&1 == 0 {
						return probeBad
					}
					a.Channels = int(packet[11])
					rate = probeLE.Uint32(packet[12:])
				} else if packets == 1 {
					probeVorbisTags(a, packet[7:])
				}
			} else if len(packet) == 0 || packet[0]&1 != 0 {
				return probeBad
			}
			packets++
			packet = packet[:0]
			if packets >= 4 {
				break
			}
		}
	}
	if packets < 4 || rate < 1000 || rate > 768000 {
		return probeBad
	}
	n := int(min(r.size, 65536))
	last := r.read(r.size-int64(n), n)
	for i := len(last) - 27; i >= 0; i-- {
		h := last[i:]
		if string(h[:5]) != "OggS\x00" || h[5]&4 == 0 || probeLE.Uint32(h[14:]) != serial {
			continue
		}
		size := 27 + int(h[26])
		if size > len(h) {
			continue
		}
		for _, x := range h[27:size] {
			size += int(x)
		}
		if size != len(h) || !probeOGGPage(h, nil, nil) {
			continue
		}
		a.Seconds = float64(int64(probeLE.Uint64(h[6:]))) / float64(rate)
		return nil
	}
	return probeBad
}
