// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"fmt"
	"image"
	"io"
	"io/fs"
	"os"
	"path"
	"regexp"
)

const (
	trackMarker = "Tide FM 0.2\n" // unchanged since the original importer
	coverMarker = "tidefm.cover"
)

// Match the native player's search order, including older Windows Media
// Player names. Never shadow another picture by adding a higher-priority file.
var coverNames = [...]string{
	"cover.jpg", "cover.jpeg", "cover.png", "folder.jpg", "folder.jpeg",
	"folder.png", "front.jpg", "front.png", "albumart.jpg", "albumartsmall.jpg",
}

func hasTrackMarker(root *os.Root, dir string) bool {
	b, err := artFileBytes(root, dir+"/tidefm.track", int64(len(trackMarker)))
	return err == nil && string(b) == trackMarker
}

// Track values can be stale when a lookup finishes. Restrict every write to
// the current, single-song import directory, even for tracks in the off list.
func currentTrack(root *os.Root, t Track) bool {
	if root == nil || !t.Owned || !idPattern.MatchString(t.ID) || !safeSong(t.File) {
		return false
	}
	parent := ownDir
	if !t.On {
		parent = parked
	}
	dir := parent + "/" + t.ID
	if t.rel != dir+"/"+t.File || privateDir(root, dir) != nil || !hasTrackMarker(root, dir) {
		return false
	}
	st, err := root.Lstat(t.rel)
	if err != nil || !st.Mode().IsRegular() || (t.Size != 0 && (t.Size != st.Size() || t.Time != st.ModTime().UnixMilli())) {
		return false
	}
	files, err := fs.ReadDir(root.FS(), dir)
	if err != nil {
		return false
	}
	for _, f := range files {
		if f.Name() != t.File && allowed(f.Name()) {
			return false
		}
	}
	return true
}

type coverState struct {
	name, source, provider string
	marked, blocked        bool
}

var coverStamp = regexp.MustCompile("^(embedded|online) ([0-9a-f]{32}) (cover[.](jpg|png)) ([0-9a-f]{64})(?: ([a-z]{1,20}))?\n$")

// Only a marker bound to this song, filename AND the current bytes confers
// automatic ownership. A user can always replace an image in Explorer.
func currentCover(root *os.Root, t Track) coverState {
	dir := path.Dir(t.rel) + "/"
	var c coverState
	for _, name := range coverNames {
		st, err := root.Lstat(dir + name)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil || !st.Mode().IsRegular() || c.name != "" {
			c.blocked = true
			continue
		}
		c.name, c.source = name, "manual"
	}
	if !t.Owned || c.blocked {
		return c
	}
	b, err := artFileBytes(root, dir+coverMarker, 256)
	if os.IsNotExist(err) {
		return c
	}
	fields := coverStamp.FindStringSubmatch(string(b))
	if err != nil || fields == nil || fields[2] != t.ID {
		c.blocked = true
		return c
	}
	c.marked = true
	if c.name == fields[3] {
		img, err := artFileBytes(root, dir+c.name, stationArtLimit)
		if err == nil && fields[5] == hash(img) {
			c.source = fields[1]
			if c.source == "online" {
				id := fields[6]
				if id == "" {
					id = "deezer"
				} // original preview used only Deezer
				c.provider = coverServiceByID(id).Name
			}
		}
	}
	return c
}

func readCoverSource(root *os.Root, t Track) string {
	return currentCover(root, t).source
}

// DecodeConfig caps allocations. Decode also checks the compressed pixels,
// so a plausible PNG/JPEG header alone cannot become a permanent sidecar.
func validatedCoverName(data []byte) (string, error) {
	if len(data) <= stationArtLimit {
		cfg, typ, err := image.DecodeConfig(bytes.NewReader(data))
		if err == nil && (typ == "jpeg" || typ == "png") && cfg.Width > 0 && cfg.Height > 0 && cfg.Width <= 3000 && cfg.Height <= 3000 {
			if _, _, err := image.Decode(bytes.NewReader(data)); err != nil {
				return "", fmt.Errorf("图片文件损坏")
			}
			if typ == "jpeg" {
				return "cover.jpg", nil
			}
			return "cover.png", nil
		}
	}
	return "", fmt.Errorf("只接受不超过 4 MB、3000 × 3000 的 JPG 或 PNG")
}

func fillLocalCover(root *os.Root, t Track) (string, error) {
	if t.Issue != "" || !currentTrack(root, t) {
		return "skipped", nil
	}
	c := currentCover(root, t)
	if c.source == "manual" || c.source == "embedded" {
		return c.source, nil
	}
	if c.blocked {
		return "skipped", nil
	}
	if t.Format != "MP3" && t.Format != "FLAC" {
		return c.source, nil
	}
	f, err := root.Open(t.rel)
	if err != nil {
		return "", err
	}
	defer f.Close()
	b := embeddedPicture(f)
	if b.size == 0 {
		return c.source, nil
	}
	data := make([]byte, b.size)
	if _, err = io.ReadFull(io.NewSectionReader(f, b.left, b.size), data); err != nil {
		return "", err
	}
	// An invalid tag should not prevent a separate online or manual match.
	name, err := validatedCoverName(data)
	if err != nil {
		return c.source, nil
	}
	return commitCover(root, t, "embedded", name, data, "")
}

func saveOnlineCover(root *os.Root, t Track, data []byte, providerID string) (string, error) {
	if src, err := fillLocalCover(root, t); err != nil || src != "" {
		return src, err
	}
	if coverServiceByID(providerID).ID == "" {
		return "", errCoverData
	}
	return storeCover(root, t, "online", data, providerID)
}

func storeCover(root *os.Root, t Track, source string, data []byte, providerID string) (string, error) {
	name, err := validatedCoverName(data)
	if err != nil {
		return "", err
	}
	return commitCover(root, t, source, name, data, providerID)
}

func commitCover(root *os.Root, t Track, source, name string, data []byte, providerID string) (string, error) {
	manual := source == "manual"
	if t.Issue != "" || !currentTrack(root, t) {
		if manual {
			return "", fmt.Errorf("曲库已改变，请重新扫描")
		}
		return "skipped", nil
	}
	c := currentCover(root, t)
	if !manual && c.source != "" && !(source == "embedded" && c.source == "online") {
		return c.source, nil
	}
	if c.blocked {
		if manual {
			return "", fmt.Errorf("封面或来源记录存在冲突，请先检查歌曲文件夹")
		}
		return "skipped", nil
	}
	dir := path.Dir(t.rel) + "/"
	if manual && c.name != "" {
		if c.source == "manual" && c.name != name {
			return "", fmt.Errorf("已有不同格式的封面，请选择同格式替换")
		}
		old, err := artFileBytes(root, dir+c.name, stationArtLimit)
		if err != nil {
			return "", err
		}
		if err = mkdir(root, backupDir); err != nil {
			return "", err
		}
		if err = writeNew(root, backupDir+"/"+stamp()+"_"+c.name, old); err != nil {
			return "", err
		}
	}
	// Missing destinations use exclusive creation. A format switch only
	// retires the old auto image after the replacement is fully written.
	write := writeNew
	if c.name == name {
		write = atomicWrite
	}
	if err := write(root, dir+name, data); err != nil {
		return "", err
	}
	if c.name != "" && c.name != name {
		if err := root.Remove(dir + c.name); err != nil {
			_ = root.Remove(dir + name)
			return "", err
		}
	}
	if manual {
		if c.marked {
			if err := root.Remove(dir + coverMarker); err != nil {
				return "", err
			}
		}
		return source, nil
	}
	suffix := ""
	if source == "online" && providerID != "deezer" {
		suffix = " " + providerID
	}
	marker := []byte(fmt.Sprintf("%s %s %s %s%s\n", source, t.ID, name, hash(data), suffix))
	write = writeNew
	if c.marked {
		write = atomicWrite
	}
	if err := write(root, dir+coverMarker, marker); err != nil {
		// Without a valid marker the new picture is protected as manual.
		return "", err
	}
	return source, nil
}
