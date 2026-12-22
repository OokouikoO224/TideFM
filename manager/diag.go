package main

import (
	"bytes"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
)

// These signals describe the last plugin session. The log cannot establish
// whether the driver, mixer or listener actually received audible music.
type Diagnostic struct {
	At       string
	Count    int
	Attached bool
	Local    string
	Native   bool
	Warning  string
	Hint     string
}

const diagWindow = 1024 * 1024

// Upstream GTA6 Custom Radio 2.0.1 uses a 512-byte log message buffer.
var (
	diagTime  = regexp.MustCompile(`^\[[0-9]{2}:[0-9]{2}:[0-9]{2}\] +`)
	diagCount = regexp.MustCompile(`^custom-radio: (?:([0-9]+) music files\b|music folder changed: ([0-9]+) songs\b)`)
	diagAudio = regexp.MustCompile(`^custom-radio: game audio requested ([01]), attached ([01])\b`)
	diagVoice = regexp.MustCompile(`^native radio: (?:[1-9][0-9]* s of music played\b|.+?'s voice plays your music\b)`)
)

func readDiagnostic(dir string) Diagnostic {
	d := Diagnostic{Count: -1, Hint: "还没有电台日志。启动游戏后进入故事模式，上车选择 Custom，再刷新。"}
	fail := func() Diagnostic {
		d.Warning = "无法安全读取 radio.log"
		d.Hint = "请确认电台目录及日志是普通本地目录和文件，且有读取权限。"
		return d
	}
	info, err := os.Lstat(dir)
	if os.IsNotExist(err) {
		return d
	}
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return fail()
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return fail()
	}
	defer root.Close()
	fi, err := root.Lstat("radio.log")
	if os.IsNotExist(err) {
		return d
	}
	if err != nil || !fi.Mode().IsRegular() {
		return fail()
	}
	f, err := root.Open("radio.log")
	if err != nil {
		return fail()
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !os.SameFile(fi, st) || !st.Mode().IsRegular() {
		return fail()
	}
	d.At = st.ModTime().Local().Format("2006-01-02 15:04:05")
	// Read a snapshot, not an ever-growing file. Never look at radio.log.1.
	off := max(int64(0), st.Size()-diagWindow)
	data, err := io.ReadAll(io.NewSectionReader(f, off, st.Size()-off))
	if err != nil {
		return fail()
	}
	if off > 0 {
		_, data, _ = bytes.Cut(data, []byte("\n"))
	}
	terminal, fallback, track, hold := "", "", "", ""
	disabled, seen := false, false
	for raw := range bytes.SplitSeq(data, []byte("\n")) {
		if len(raw) > 1024 {
			continue
		}
		line := strings.TrimSpace(strings.TrimPrefix(string(raw), "\uFEFF"))
		line = diagTime.ReplaceAllString(line, "")
		if line == "" {
			continue
		}
		if line == "custom-radio: session started" {
			d = Diagnostic{At: d.At, Count: -1}
			terminal, fallback, track, hold = "", "", "", ""
			disabled, seen = false, true
			continue
		}
		if m := diagCount.FindStringSubmatch(line); m != nil {
			count, e := strconv.Atoi(m[1] + m[2])
			if e == nil {
				d.Count = count
				seen = true
			}
			continue
		}
		if m := diagAudio.FindStringSubmatch(line); m != nil {
			d.Attached = m[2] == "1"
			disabled = m[1] == "0"
			seen = true
			continue
		}
		switch {
		case strings.HasPrefix(line, "custom-radio: [Local Music] "):
			d.Local = strings.ToValidUTF8(strings.TrimSpace(strings.TrimPrefix(line, "custom-radio: [Local Music] ")), "�")
			track = ""
			seen = true
		case diagVoice.MatchString(line):
			d.Native, d.Attached, seen = true, true, true
			fallback = ""
		case strings.HasPrefix(line, "native radio: on ("), line == "game-sound: hooked on a later try", strings.HasPrefix(line, "native radio: Custom plays The Vault's song with your music instead"):
			d.Attached, seen = true, true
			fallback = ""
		case strings.HasPrefix(line, "game-sound: gave up;"), strings.HasPrefix(line, "game-sound: Custom uses the plugin's own player"), line == "native radio: off":
			d.Attached = false
			fallback = "原生音频未接入，插件可能已切换到独立播放。"
		case strings.HasPrefix(line, `custom-radio: the old plugins\gta6-fm.asi is still installed`):
			terminal = "检测到旧版 gta6-fm.asi，当前插件无法启用。"
		case strings.HasPrefix(line, "custom-radio: host has no "):
			terminal = "当前 VISE 缺少电台所需接口。"
		case strings.HasPrefix(line, "custom-radio: wheel unavailable;"):
			terminal = "游戏电台轮盘暂时不可用。"
		case strings.HasPrefix(line, "custom-radio: Local Music has no songs yet;"), strings.HasPrefix(line, "custom-radio: no music files or YouTube links yet;"):
			d.Count = 0
		case strings.HasPrefix(line, "custom-radio: skipped unreadable file "), strings.HasPrefix(line, "custom-radio: station 'Local Music' unavailable"):
			track = "本地歌曲读取失败，请用未加密的 MP3 或 WAV 试播。"
		case strings.HasPrefix(line, "custom-radio: could not open audio output"):
			track = "无法打开音频输出，请检查 Windows 默认播放设备。"
		case strings.HasPrefix(line, "custom-radio: playback held by "):
			hold = map[string]string{"manual pause": "已手动暂停，请恢复播放。", "game menu": "退出暂停菜单后再检查。", "window focus": "请切回游戏窗口。", "call": "通话期间电台暂停，通话结束后再检查。"}[strings.TrimPrefix(line, "custom-radio: playback held by ")]
		case strings.HasPrefix(line, "custom-radio: music runs "), line == "custom-radio: playing":
			hold = ""
		}
	}
	switch {
	case terminal != "":
		d.Warning = terminal
		d.Hint = "退出游戏，检查 VISE、游戏版本及旧插件冲突后重启。"
	case disabled:
		d.Warning = "插件未请求游戏原生音频。"
		d.Hint = "退出游戏，在 radio.ini 确认 game_sound=1 后重启。"
	case fallback != "":
		d.Warning = fallback
		d.Hint = "请核对 GTA VI 1.0.2.1 和 VISE 的兼容性，再重启游戏。"
	case track != "":
		d.Warning = track
		d.Hint = "尝试下一首，检查源文件格式和播放设备。"
	case d.Count == 0:
		d.Hint = "插件尚未找到本地音乐。导入后等几秒再刷新。"
	case hold != "":
		d.Hint = hold
	case d.Native && d.Local != "":
		d.Hint = "本次日志有本地曲目和原生播放记录，请在车内确认实际声音。"
	case d.Local != "":
		d.Hint = "已读到本地曲目，尚未见原生播放记录。上车选择 Custom 后再刷新。"
	case d.Native || d.Attached || d.Count > 0:
		d.Hint = "上车选 Custom，音源切到 Local Music，播放片刻后刷新。"
	case seen:
		d.Hint = "电台已启动，等待加载音乐和原生音频。"
	default:
		d.Hint = "尚未识别到本次播放信息，请进入游戏并选择 Custom 后刷新。"
	}
	return d
}
