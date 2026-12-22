package main

import (
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestProbeRealFixtures(t *testing.T) {
	for _, ext := range []string{".wav", ".mp3", ".flac", ".ogg"} {
		p := filepath.Join("..", "codec-test", "fixtures", "Drive"+ext)
		if _, err := os.Stat(p); os.IsNotExist(err) {
			t.Skip("Optional generated codec fixtures unavailable")
		}
		a, err := probeAudio(p)
		t.Logf("%s %+v %v", p, a, err)
		if err != nil || a.Channels != 2 || math.Abs(a.Seconds-6) > .08 || a.Format != strings.ToUpper(ext[1:]) {
			t.Errorf("bad audio info %+v", a)
		}
		if ext != ".wav" && (a.Title != "海岸试音" || a.Artist != "Radio Demo") {
			t.Errorf("bad metadata %+v", a)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		trunc := filepath.Join(t.TempDir(), "截断"+ext)
		if err = os.WriteFile(trunc, b[:32], 0600); err != nil {
			t.Fatal(err)
		}
		if _, err = probeAudio(trunc); err == nil {
			t.Errorf("%s accepted truncated header", trunc)
		}
		if err = os.WriteFile(trunc, b[:len(b)/2], 0600); err != nil {
			t.Fatal(err)
		}
		if _, err = probeAudio(trunc); err == nil {
			t.Errorf("%s accepted partial file", trunc)
		}
	}
	if _, err := probeAudio(filepath.Join("..", "codec-test", "fixtures", "broken.mp3")); err == nil {
		t.Error("accepted broken MP3")
	}
}

func probeTestWave(ch int) []byte {
	p := make([]byte, 44+320*ch)
	copy(p, "RIFF")
	binary.LittleEndian.PutUint32(p[4:], uint32(len(p)-8))
	copy(p[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(p[16:], 16)
	binary.LittleEndian.PutUint16(p[20:], 1)
	binary.LittleEndian.PutUint16(p[22:], uint16(ch))
	binary.LittleEndian.PutUint32(p[24:], 16000)
	binary.LittleEndian.PutUint32(p[28:], uint32(ch*32000))
	binary.LittleEndian.PutUint16(p[32:], uint16(ch*2))
	binary.LittleEndian.PutUint16(p[34:], 16)
	copy(p[36:], "data")
	binary.LittleEndian.PutUint32(p[40:], uint32(320*ch))
	return p
}

func TestProbeWaveAndInvalid(t *testing.T) {
	for _, tc := range []struct {
		name string
		data []byte
		ok   bool
	}{
		{"带空格 录音.WAV", probeTestWave(1), true},
		{"valid.wav", probeTestWave(2), true},
		{"invalid.wav", probeTestWave(6), false},
		{"short.wav", probeTestWave(2)[:80], false},
		{"wrong.mp3", probeTestWave(2), false},
		{"fake.mp3", append([]byte("ID3\x04\x00\x00\x7F\x7F\x7F\x7F"), make([]byte, 70)...), false},
		{"fake.ogg", append([]byte("OggS\x00\x02"), bytes.Repeat([]byte{1}, 80)...), false},
		{"fake.flac", append([]byte("fLaC\x80\x00\x00\x22"), bytes.Repeat([]byte{1}, 90)...), false},
		{"fake.QMC", probeTestWave(2), false},
	} {
		p := filepath.Join(t.TempDir(), tc.name)
		if err := os.WriteFile(p, tc.data, 0600); err != nil {
			t.Fatal(err)
		}
		a, err := probeAudio(p)
		if tc.ok != (err == nil) {
			t.Errorf("%s info=%+v err=%v", tc.name, a, err)
		}
		if tc.ok && (a.Seconds != .01 || a.Title != "" || a.Artist != "" || a.Format != "WAV") {
			t.Errorf("%s unexpected info %+v", tc.name, a)
		}
	}
}

func TestProbeID3Unicode(t *testing.T) {
	var a AudioInfo
	p := []byte("TIT2\x00\x00\x00\x07\x00\x00\x01\xff\xfe\x2d\x4e\x87\x65")
	probeID3(&a, p, 3)
	if a.Title != "中文" {
		t.Fatal(a)
	}
}

// If FFmpeg is on the development machine, make additional independent files.
// The Windows manager does not run or require FFmpeg.
func TestProbeGenerated(t *testing.T) {
	ff, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("Optional FFmpeg fixtures unavailable")
	}
	for _, tc := range []struct {
		ext, rate string
		channels  int
		extra     []string
	}{
		{"flac", "44100", 1, nil},
		{"wav", "44100", 2, []string{"-c:a", "pcm_s24le"}},
		{"mp3", "32000", 1, []string{"-q:a", "3", "-id3v2_version", "3"}},
		{"mp3", "44100", 2, []string{"-b:a", "192k", "-write_xing", "0"}},
		{"mp3", "22050", 1, nil},
		{"ogg", "48000", 1, []string{"-c:a", "libvorbis"}},
	} {
		p := filepath.Join(t.TempDir(), "自制音频."+tc.ext)
		args := []string{"-v", "error", "-nostdin", "-f", "lavfi", "-i", "sine=frequency=430:duration=1.8:sample_rate=" + tc.rate, "-ac", strconv.Itoa(tc.channels), "-metadata", "title=蓝色海岸", "-metadata", "artist=试音"}
		args = append(args, tc.extra...)
		out, err := exec.Command(ff, append(args, p)...).CombinedOutput()
		if err != nil {
			t.Logf("Optional encoder unavailable %v %s", err, out)
			continue
		}
		a, err := probeAudio(p)
		t.Logf("%s %s %+v %v", tc.ext, tc.rate, a, err)
		if err != nil || a.Channels != tc.channels || math.Abs(a.Seconds-1.8) > .1 || a.Title != "蓝色海岸" || a.Artist != "试音" {
			t.Errorf("invalid info for %s %s", tc.ext, tc.rate)
		}
	}
}
