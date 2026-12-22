package main

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"io/fs"
	"math"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

//go:embed soundcheck.mp3
var sample []byte

const songLimit = 512 << 20

type Track struct {
	AudioInfo
	ID, File, Issue, Cover   string
	On, Owned, LRC, Embedded bool
	Size                     int64
	Time                     int64
	rel                      string
}

var idPattern = regexp.MustCompile("^[0-9a-f]{32}$")
var timedLine = regexp.MustCompile("\\[[0-9]{1,3}:[0-5][0-9](?:\\.[0-9]{1,3})?\\]")

func allowed(s string) bool {
	switch strings.ToLower(filepath.Ext(s)) {
	case ".mp3", ".flac", ".ogg", ".wav":
		return true
	}
	return false
}
func safeSong(s string) bool {
	return allowed(s) && filepath.IsLocal(s) && filepath.Base(s) == s && utf8.ValidString(s) && !strings.ContainsAny(s, "\\/:*?\"<>|") && strings.IndexFunc(s, unicode.IsControl) < 0 && len(s) <= 245 && strings.TrimSpace(s) == s
}
func findArt(root *os.Root, folder string) string {
	for _, name := range []string{"cover.jpg", "cover.jpeg", "cover.png", "folder.jpg", "folder.png", "front.jpg", "front.png"} {
		if exists(root, folder+"/"+name) {
			return name
		}
	}
	return ""
}
func listTracks(root *os.Root) ([]Track, error) {
	out := []Track{}
	for _, top := range []string{musicDir, parked} {
		if _, err := root.Stat(top); os.IsNotExist(err) {
			continue
		}
		err := fs.WalkDir(root.FS(), top, func(p string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.Type()&os.ModeSymlink != 0 {
				return nil
			}
			if d.IsDir() {
				if strings.Count(strings.TrimPrefix(p, top), "/") > 8 {
					return fs.SkipDir
				}
				return nil
			}
			if !allowed(p) || !d.Type().IsRegular() {
				return nil
			}
			st, err := d.Info()
			if err != nil {
				return err
			}
			t := Track{ID: hash([]byte(p))[:32], File: d.Name(), On: top == musicDir, Size: st.Size(), Time: st.ModTime().UnixMilli(), rel: p}
			sub := path.Dir(p)
			t.Owned = (path.Dir(sub) == ownDir || path.Dir(sub) == parked) && idPattern.MatchString(path.Base(sub)) && exists(root, sub+"/tidefm.track")
			if t.Owned {
				t.ID = path.Base(sub)
			}
			t.AudioInfo, err = probeAudio(filepath.Join(root.Name(), p))
			if err != nil {
				t.Issue = err.Error()
			}
			if strings.TrimSpace(t.Title) == "" {
				t.Title = strings.TrimSuffix(t.File, filepath.Ext(t.File))
			}
			t.Cover = findArt(root, sub)
			t.Embedded = hasAlbum(root, t)
			t.LRC = exists(root, sub+"/tidefm.lrc") && t.Owned
			out = append(out, t)
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Time == out[j].Time {
			return out[i].File < out[j].File
		}
		return out[i].Time > out[j].Time
	})
	return out, nil
}
func putSong(root *os.Root, name string, body io.Reader) (string, error) {
	if !safeSong(name) {
		return "", fmt.Errorf("请选择普通 MP3、FLAC、WAV 或 OGG Vorbis 文件，路径中不要含特殊字符")
	}
	if !exists(root, plugin) {
		return "", fmt.Errorf("请先安装电台")
	}
	if err := mkdir(root, ownDir); err != nil {
		return "", err
	}
	if len(utf16.Encode([]rune(filepath.Join(root.Name(), ownDir, strings.Repeat("a", 32), name)))) > 255 {
		return "", fmt.Errorf("路径太长，请缩短文件名")
	}
	// Stage outside every directory the in-game music watcher can see.
	tmp := dataDir + "/.import-" + stamp() + strings.ToLower(filepath.Ext(name))
	f, e := root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if e != nil {
		return "", e
	}
	defer root.Remove(tmp)
	h := sha256.New()
	n, e := io.Copy(io.MultiWriter(f, h), io.LimitReader(body, songLimit+1))
	ce := f.Close()
	if e != nil {
		return "", e
	}
	if ce != nil {
		return "", ce
	}
	if n > songLimit {
		return "", fmt.Errorf("单曲超过 512 MB 上限")
	}
	if _, e := probeAudio(filepath.Join(root.Name(), tmp)); e != nil {
		return "", e
	}
	id := fmt.Sprintf("%x", h.Sum(nil))[:32]
	dest := ownDir + "/" + id
	if _, e := root.Lstat(dest); e == nil {
		return "", fmt.Errorf("曲库中已有相同内容，已跳过")
	}
	if _, e := root.Lstat(parked + "/" + id); e == nil {
		return "", fmt.Errorf("歌曲已在「已移出」中，请重新加入")
	}
	if e = root.Mkdir(dest, 0755); e != nil {
		return "", e
	}
	if e = writeNew(root, dest+"/tidefm.track", []byte("Tide FM 0.2\n")); e != nil {
		root.Remove(dest)
		return "", e
	}
	if e = root.Rename(tmp, dest+"/"+name); e != nil {
		root.Remove(dest + "/tidefm.track")
		root.Remove(dest)
		return "", e
	}
	return id, nil
}
func toggleTrack(root *os.Root, t Track) error {
	if !t.Owned || !idPattern.MatchString(t.ID) {
		return fmt.Errorf("仅能移动由本工具导入的曲目")
	}
	to := parked
	if !t.On {
		to = ownDir
	}
	from := path.Dir(t.rel)
	if err := mkdir(root, to); err != nil {
		return err
	}
	if _, e := root.Lstat(to + "/" + t.ID); !os.IsNotExist(e) {
		return fmt.Errorf("目标位置已有同名目录，请在资源管理器检查")
	}
	// Do not move a folder containing unrelated user files.
	files, e := fs.ReadDir(root.FS(), from)
	if e != nil {
		return e
	}
	for _, d := range files {
		switch d.Name() {
		case t.File, "tidefm.track", "tidefm.lrc", "cover.png", "cover.jpg":
		default:
			return fmt.Errorf("歌曲文件夹包含额外文件，请手动整理")
		}
	}
	if e = root.Rename(from, to+"/"+t.ID); e != nil {
		return fmt.Errorf("歌曲正被占用或无法移动，请退出游戏后再试")
	}
	return nil
}
func lyricName(t Track) string {
	sec := ""
	if t.Seconds > 0 {
		sec = fmt.Sprintf("%.0f", math.Round(t.Seconds))
	}
	k := t.Title + "\x1f" + t.Artist + "\x1f" + sec
	// Custom Radio 2.0.1 lyrics.cpp: the decimal offset differs from standard FNV.
	h := uint64(1469598103934665603)
	for _, v := range []byte(k) {
		h = (h ^ uint64(v)) * 1099511628211
	}
	return fmt.Sprintf("%s/lyrics/%016X.lrc", dataDir, h)
}
func attachment(root *os.Root, t Track, kind string, r io.Reader) error {
	if !t.Owned || t.Issue != "" {
		return fmt.Errorf("请先导入可播放的音乐")
	}
	folder := path.Dir(t.rel)
	if kind == "lyrics" {
		b, e := io.ReadAll(io.LimitReader(r, 256*1024+1))
		if e != nil {
			return e
		}
		b = bytes.TrimPrefix(b, []byte("\xef\xbb\xbf"))
		if !utf8.Valid(b) || bytes.IndexByte(b, 0) >= 0 || !timedLine.Match(b) || len(b) > 256*1024 {
			return fmt.Errorf("请使用带 [00:01.00] 时间戳的 UTF-8 LRC，最大 256 KB")
		}
		if e = mkdir(root, dataDir+"/lyrics"); e != nil {
			return e
		}
		file := lyricName(t)
		if exists(root, file) {
			old, e := root.ReadFile(file)
			if e != nil {
				return e
			}
			if !bytes.Equal(b, old) && len(old) > 0 {
				if e = mkdir(root, backupDir); e != nil {
					return e
				}
				if e = writeNew(root, backupDir+"/"+stamp()+"_"+path.Base(file), old); e != nil {
					return e
				}
			}
		}
		if e = atomicWrite(root, file, b); e != nil {
			return e
		}
		return atomicWrite(root, folder+"/tidefm.lrc", b)
	}
	if kind != "cover" {
		return fmt.Errorf("未知附件")
	}
	b, e := io.ReadAll(io.LimitReader(r, (4<<20)+1))
	if e != nil {
		return e
	}
	cfg, f, e := image.DecodeConfig(bytes.NewReader(b))
	if e != nil || cfg.Width > 3000 || cfg.Height > 3000 || len(b) > 4<<20 || (f != "png" && f != "jpeg") {
		return fmt.Errorf("只接受不超过 4 MB、3000 × 3000 的 JPG 或 PNG")
	}
	if _, _, e = image.Decode(bytes.NewReader(b)); e != nil {
		return fmt.Errorf("图片文件损坏")
	}
	name := "cover.png"
	if f == "jpeg" {
		name = "cover.jpg"
	}
	if t.Cover != "" && t.Cover != name {
		return fmt.Errorf("已有不同格式的封面，请选择同格式替换")
	}
	file := folder + "/" + name
	if exists(root, file) {
		old, e := root.ReadFile(file)
		if e != nil {
			return e
		}
		if e = mkdir(root, backupDir); e != nil {
			return e
		}
		if e = writeNew(root, backupDir+"/"+stamp()+"_"+name, old); e != nil {
			return e
		}
	}
	return atomicWrite(root, file, b)
}
