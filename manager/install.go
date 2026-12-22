package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	_ "embed"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

//go:embed upstream.zip
var release []byte

//go:embed tidefm-menu.exe
var menuProgram []byte

const zipSHA = "6fe468cde5f7fbe552edf93fdc7f360854b806df27ddb4df58964282d329ead0"
const originalPluginSHA = "fca78779360ea39888144c0dc15765fa3ea50242b06afac4357c69f6b723ce34"
const v030PluginSHA = "62fc0ba34f4a8ffdda401ca7d9369e5ac92000305af265ddaf2334256160eea2"
const v031PluginSHA = "6c6af3c57895351645f2eadbbabe5064391fa80efebabcd5a7a05ce925724a16"
const dataDir = "plugins/gta6-custom-radio"
const plugin = dataDir + ".asi"
const menuFile = "plugins/tidefm-menu-032.exe"
const menuConflict = "无法验证 " + menuFile + "。请先退出游戏，将原文件移出 plugins 文件夹，再点击「重新检查」。"
const ini = dataDir + "/radio.ini"
const musicDir = dataDir + "/music"
const ownDir = musicDir + "/TideFM"
const parked = dataDir + "/TideFM-off"
const backupDir = dataDir + "/TideFM-backup"

func hash(sum []byte) string { return fmt.Sprintf("%x", sha256.Sum256(sum)) }
func exists(root *os.Root, path string) bool {
	s, e := root.Lstat(path)
	return e == nil && s.Mode().IsRegular()
}
func digest(root *os.Root, path string) string {
	f, e := root.Open(path)
	if e != nil {
		return ""
	}
	defer f.Close()
	h := sha256.New()
	if _, e = io.Copy(h, io.LimitReader(f, 48<<20)); e != nil {
		return ""
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}
func privateDir(root *os.Root, name string) error {
	if !filepath.IsLocal(name) {
		return fmt.Errorf("目录无效")
	}
	for p := filepath.Clean(name); p != "."; p = filepath.Dir(p) {
		st, err := root.Lstat(p)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		if !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("此目录是链接或文件，请改用普通目录：%s", p)
		}
	}
	return nil
}
func mkdir(root *os.Root, name string) error {
	if err := privateDir(root, name); err != nil {
		return err
	}
	return root.MkdirAll(name, 0755)
}
func stamp() string { return time.Now().Format("20060102-150405.000000000") }
func checkRoot(dir string) (*os.Root, error) {
	if !filepath.IsAbs(dir) {
		return nil, fmt.Errorf("请选择启动程序所在文件夹")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	if !exists(root, "vodka.exe") {
		root.Close()
		return nil, fmt.Errorf("找不到 vodka.exe。请在实际使用的 Vodka 目录里选择该文件")
	}
	for _, p := range []string{ownDir, parked, backupDir, dataDir + "/lyrics"} {
		if err := privateDir(root, p); err != nil {
			root.Close()
			return nil, err
		}
	}
	return root, nil
}
func getIni(b []byte) map[string]string {
	m := map[string]string{}
	for _, line := range strings.Split(strings.TrimPrefix(string(b), "\ufeff"), "\n") {
		s := strings.TrimSpace(line)
		if s == "" || strings.HasPrefix(s, ";") || strings.HasPrefix(s, "#") {
			continue
		}
		if k, v, ok := strings.Cut(s, "="); ok {
			m[strings.ToLower(strings.TrimSpace(k))] = strings.Trim(strings.TrimSpace(v), "\"")
		}
	}
	return m
}
func patchIni(b []byte, values map[string]string) []byte {
	s := string(b)
	bom := ""
	if strings.HasPrefix(s, "\ufeff") {
		bom = "\ufeff"
		s = strings.TrimPrefix(s, bom)
	}
	nl := "\n"
	if strings.Contains(s, "\r\n") {
		nl = "\r\n"
	}
	lines := strings.Split(strings.ReplaceAll(strings.TrimSuffix(s, nl), "\r\n", "\n"), "\n")
	seen := map[string]bool{}
	for i, l := range lines {
		if k, _, ok := strings.Cut(l, "="); ok {
			key := strings.ToLower(strings.TrimSpace(k))
			if val, found := values[key]; found {
				lines[i] = key + "=" + val
				seen[key] = true
			}
		}
	}
	keys := []string{}
	for k := range values {
		if !seen[k] {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	for _, k := range keys {
		lines = append(lines, k+"="+values[k])
	}
	return []byte(bom + strings.Join(lines, nl) + nl)
}
func payload() (map[string][]byte, error) {
	if hash(release) != zipSHA {
		return nil, fmt.Errorf("内置上游压缩包校验失败")
	}
	r, err := zip.NewReader(bytes.NewReader(release), int64(len(release)))
	if err != nil {
		return nil, err
	}
	m := map[string][]byte{}
	for _, f := range r.File {
		name := strings.TrimPrefix(f.Name, "GTA6-Custom-Radio/")
		if !f.Mode().IsRegular() {
			continue
		}
		switch {
		case name == plugin, name == ini, strings.HasPrefix(name, dataDir+"/fonts/"), strings.HasPrefix(name, dataDir+"/radio-menu-theme/"):
		case name == "README.txt", name == "SOURCE.txt", strings.HasPrefix(name, "LICENSE"):
			name = dataDir + "/" + name
		default:
			continue
		}
		h, err := f.Open()
		if err != nil {
			return nil, err
		}
		b, err := io.ReadAll(h)
		h.Close()
		if err != nil {
			return nil, err
		}
		if name == ini {
			b = patchIni(b, map[string]string{
				"station_name": "Custom", "mode": "wheel", "game_sound": "1", "show_custom": "1",
				"separate_stations": "0", "spotify": "0", "tidal": "0", "media_app": "0", "apple_music": "0",
				"youtube_auto_download": "0", "youtube_auto_update": "0", "world_share": "0", "key_scrub_back": "",
				"custom_logo": stationArtName, "station_icon": "-1", "logo_hook": "0", "now_playing": "2", "now_playing_seconds": "6",
				"lyrics": "0", "cover_art": "1", "radio_clock": "1", "shuffle": "1", "ad_breaks": "0",
			})
		}
		m[name] = b
	}
	if hash(m[plugin]) != originalPluginSHA || len(m[ini]) < 1000 || len(m) < 35 {
		return nil, fmt.Errorf("电台组件不完整")
	}
	if hash(nativeRadio) != pluginSHA || pluginSHA == originalPluginSHA {
		return nil, fmt.Errorf("双语播放插件校验失败")
	}
	if len(menuProgram) == 0 || hash(menuProgram) != menuSHA {
		return nil, fmt.Errorf("F7 菜单程序校验失败")
	}
	m[plugin] = nativeRadio
	m[menuFile] = menuProgram
	art, err := stationPreset("sunset")
	if err != nil {
		return nil, err
	}
	m[stationArtFile] = art
	m[dataDir+"/TIDE-FM.txt"] = []byte("Tide FM 0.3.2 (2026-12-22) | Modified build of GTA6 Custom Radio v2.0.1 by kunaiss and contributors. GPL-3.0-or-later.\r\nChanges: English and Simplified Chinese menus and help, separate F7 menu process, artwork and now-playing card. See Source in the Tide FM archive.\r\n")
	return m, nil
}
func writeNew(root *os.Root, p string, b []byte) error {
	f, err := root.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	ce := f.Close()
	if err == nil {
		err = ce
	}
	if err != nil {
		root.Remove(p)
	}
	return err
}
func atomicWrite(root *os.Root, p string, b []byte) error {
	temp := p + "." + stamp() + ".tmp"
	if e := writeNew(root, temp, b); e != nil {
		return e
	}
	if e := root.Rename(temp, p); e != nil {
		root.Remove(temp)
		return e
	}
	return nil
}

type Status struct {
	Dir, Error, Version            string
	Vise, Installed, Other, Active bool
	MenuReady                      bool
	Settings                       map[string]string
	Diag                           Diagnostic
}

func pluginVersion(installed, current string) (string, bool) {
	switch installed {
	case current:
		return "2.0.1 · Tide FM 0.3.2", false
	case v031PluginSHA:
		return "2.0.1 · Tide FM 0.3.1", true
	case v030PluginSHA:
		return "2.0.1 · Tide FM 0.3.0", true
	case originalPluginSHA:
		return "原版 Custom Radio 2.0.1", true
	default:
		return "其他版本", true
	}
}

// A missing helper is repairable. An unknown executable at the same path
// must never be silently reused or overwritten, even on a plugin upgrade.
func checkMenu(root *os.Root) (bool, string) {
	info, err := root.Lstat(menuFile)
	if os.IsNotExist(err) {
		return false, ""
	}
	if err != nil || !info.Mode().IsRegular() || info.Size() != int64(len(menuProgram)) || digest(root, menuFile) != menuSHA {
		return false, menuConflict
	}
	return true, ""
}

func readStatus(root *os.Root) Status {
	st := Status{Dir: root.Name(), Active: running(), Settings: map[string]string{}}
	st.MenuReady, st.Error = checkMenu(root)
	st.Vise = exists(root, "vise_core.dll") && exists(root, "xinput1_4.dll")
	st.Installed = exists(root, plugin)
	if st.Installed {
		st.Version, st.Other = pluginVersion(digest(root, plugin), pluginSHA)
	}
	if _, err := root.Lstat("script-host"); err == nil {
		st.Error = "检测到集成式 script-host。此版只支持独立 VISE，请选择另一套启动器。"
	} else if !st.Vise {
		st.Error = "此处未检测到独立 VISE。请确认目录，或先安装并启动 VISE。"
	} else if exists(root, "plugins/gta6-fm.asi") {
		st.Error = "发现旧版 gta6-fm.asi，请先退出游戏并将旧插件移出 plugins。"
	}
	if exists(root, ini) {
		if b, e := root.ReadFile(ini); e == nil {
			m := getIni(b)
			for _, k := range []string{"station_name", "mode", "game_sound", "show_custom", "shuffle", "volume", "radio_clock", "remember_position", "lyrics", "cover_art", "ad_breaks", "separate_stations", "key_next_track", "key_prev_track", "controls_preset", "now_playing", "now_playing_seconds", "custom_logo"} {
				st.Settings[k] = m[k]
			}
		}
	}
	st.Diag = readDiagnostic(filepath.Join(st.Dir, dataDir))
	return st
}

// Only publish the verified audio plug-in after its resources are in place.
// Existing configs, music, shortcuts and non-radio files are never replaced by installation.
func install(root *os.Root, replace bool) (err error) {
	s := readStatus(root)
	if s.Error != "" {
		return fmt.Errorf("%s", s.Error)
	}
	if s.Active {
		return fmt.Errorf("请先退出游戏再安装电台")
	}
	if s.Other && !replace {
		return fmt.Errorf("已安装另一版电台，需要明确确认备份与替换")
	}
	files, err := payload()
	if err != nil {
		return err
	}
	if err = mkdir(root, ownDir); err != nil {
		return err
	}
	added := []string{}
	defer func() {
		if err != nil {
			for _, p := range added {
				root.Remove(p)
			}
		}
	}()
	for name, data := range files {
		if name == plugin {
			continue
		}
		if err = mkdir(root, filepath.Dir(name)); err != nil {
			return err
		}
		if exists(root, name) {
			continue
		}
		if err = writeNew(root, name, data); err != nil {
			return err
		}
		added = append(added, name)
	}
	if ready, _ := checkMenu(root); !ready {
		return fmt.Errorf("F7 菜单程序校验失败")
	}
	if s.Other {
		if err = mkdir(root, backupDir); err != nil {
			return err
		}
		b, e := root.ReadFile(plugin)
		if e != nil {
			return e
		}
		if err = writeNew(root, backupDir+"/radio-"+stamp()+".asi.bak", b); err != nil {
			return err
		}
		return atomicWrite(root, plugin, files[plugin])
	}
	if !s.Installed {
		return writeNew(root, plugin, files[plugin])
	}
	return nil
}

type Options struct {
	Card                                  *int
	Duration                              *int
	Name                                  string
	Volume, Ads                           int
	Shuffle, Clock, Resume, Lyrics, Cover bool
}

func flag(on bool) string {
	if on {
		return "1"
	}
	return "0"
}
func saveConfig(root *os.Root, s Options) error {
	if running() {
		return fmt.Errorf("请退出游戏再保存，避免游戏关闭时覆盖设置")
	}
	if !exists(root, ini) {
		return fmt.Errorf("未找到 radio.ini，请先安装或修复")
	}
	name := strings.TrimSpace(s.Name)
	if len(name) == 0 || len(name) > 48 || !utf8.ValidString(name) || strings.ContainsAny(name, "=\x22;#~") || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return fmt.Errorf("台名请用简短的文字或数字，最多 48 个 UTF-8 字节")
	}
	if s.Volume < 1 || s.Volume > 100 || s.Ads < 0 || s.Ads > 100 {
		return fmt.Errorf("音量或广告比例无效")
	}
	b, e := root.ReadFile(ini)
	if e != nil {
		return e
	}
	if !utf8.Valid(b) {
		return fmt.Errorf("配置编码不是 UTF-8，请先备份并检查 radio.ini")
	}
	val := map[string]string{"station_name": name, "volume": strconv.Itoa(s.Volume), "ad_breaks": strconv.Itoa(s.Ads), "shuffle": flag(s.Shuffle), "radio_clock": flag(s.Clock), "remember_position": flag(s.Resume), "cover_art": flag(s.Cover), "lyrics": flag(s.Lyrics), "game_sound": "1", "mode": "wheel", "show_custom": "1"}
	if s.Card != nil {
		if *s.Card < 0 || *s.Card > 2 {
			return fmt.Errorf("播放卡片模式无效")
		}
		val["now_playing"] = strconv.Itoa(*s.Card)
	}
	if s.Duration != nil {
		if *s.Duration < 1 || *s.Duration > 10 {
			return fmt.Errorf("卡片时长需在 1 至 10 秒之间")
		}
		val["now_playing_seconds"] = strconv.Itoa(*s.Duration)
	}
	n := patchIni(b, val)
	if bytes.Equal(n, b) {
		return nil
	}
	if e = mkdir(root, backupDir); e != nil {
		return e
	}
	if e = writeNew(root, backupDir+"/radio-"+stamp()+".ini.bak", b); e != nil {
		return e
	}
	return atomicWrite(root, ini, n)
}
