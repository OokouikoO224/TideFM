// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type locale string

const (
	english      locale = "en"
	chinese      locale = "zh-CN"
	languageFile        = "language.txt"
)

type languageChoice struct {
	Language locale `json:"language"`
}

func (l locale) valid() bool { return l == english || l == chinese }

// The browser sends its chosen language for each response. This keeps open
// windows independent and does not require a global locale or a fixed port.
func requestLanguage(r *http.Request) locale {
	if r.Header.Get("X-TideFM-Language") == string(english) {
		return english
	}
	return chinese
}

func startupLanguage() locale {
	if l := savedLanguage(); l.valid() {
		return l
	}
	return systemLanguage()
}

// Configuration is per Windows user, separate from the selected game installation.
func openPreferences(create bool) (*os.Root, error) {
	dir := filepath.Dir(prefs())
	if !filepath.IsAbs(dir) {
		return nil, errors.New("无法打开语言设置目录")
	}
	if create {
		if err := os.MkdirAll(dir, 0700); err != nil {
			return nil, err
		}
	}
	st, err := os.Lstat(dir)
	if err != nil || !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("无法打开语言设置目录")
	}
	return os.OpenRoot(dir)
}

func savedLanguage() locale {
	root, err := openPreferences(false)
	if err != nil {
		return ""
	}
	defer root.Close()
	if !exists(root, languageFile) {
		return ""
	}
	f, err := root.Open(languageFile)
	if err != nil {
		return ""
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, 16))
	l := locale(strings.TrimSpace(string(b)))
	if err == nil && len(b) < 16 && l.valid() {
		return l
	}
	return ""
}

func languagePreference(r *http.Request) any {
	if r.Method != http.MethodPost {
		// An empty value lets the browser use navigator.language on first run.
		return languageChoice{Language: savedLanguage()}
	}
	var value languageChoice
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if dec.Decode(&value) != nil || !value.Language.valid() || dec.Decode(new(any)) != io.EOF {
		return errors.New("请选择简体中文或英语")
	}
	root, err := openPreferences(true)
	if err != nil {
		return errors.New("无法打开语言设置目录")
	}
	defer root.Close()
	if st, e := root.Lstat(languageFile); !os.IsNotExist(e) && (e != nil || !st.Mode().IsRegular()) {
		return errors.New("无法保存语言偏好，请检查本机设置目录")
	}
	if err := atomicWrite(root, languageFile, []byte(value.Language)); err != nil {
		return errors.New("无法保存语言偏好，请检查本机设置目录")
	}
	return value
}

// Localize presentation fields at the HTTP boundary. Never substitute inside
// song titles, artists, lyrics, custom station names, paths or raw log data.
func (l locale) localize(v any) any {
	if l != english {
		return v
	}
	switch x := v.(type) {
	case error:
		return errors.New(l.text(x.Error()))
	case Status:
		x.Version = l.text(x.Version)
		x.Error = l.text(x.Error)
		x.Diag.Hint = l.text(x.Diag.Hint)
		x.Diag.Warning = l.text(x.Diag.Warning)
		return x
	case []Track:
		for i := range x {
			x[i].Issue = l.text(x[i].Issue)
		}
	}
	return v
}

func (l locale) text(s string) string {
	if l != english || s == "" {
		return s
	}
	if t, ok := managerEnglish[s]; ok {
		return t
	}
	// Preserve variable text exactly, including non-Latin path names.
	if path, ok := strings.CutPrefix(s, "此目录是链接或文件，请改用普通目录："); ok {
		return "Choose a regular directory instead of this link or file: " + path
	}
	if rest, ok := strings.CutPrefix(s, "无法安全读取 "); ok {
		if path, ok := strings.CutSuffix(rest, "，请先备份并检查文件"); ok {
			return "Cannot safely read " + path + ". Back up the file and check it before retrying."
		}
	}
	if detail, ok := strings.CutPrefix(s, "配置写入及恢复失败，请检查 TideFM-backup。"); ok {
		return "Could not save or restore the settings. Check TideFM-backup. " + detail
	}
	// System errors follow the operating system language.
	return s
}

var managerEnglish = map[string]string{
	"请检查封面设置": "Check the cover lookup setting.",
	"无法保存联网封面设置，请检查本机设置目录":                      "Unable to save the online cover preference. Check the local settings folder.",
	"封面或来源记录存在冲突，请先检查歌曲文件夹":                     "Conflicting artwork or source record. Check the track folder.",
	"无法打开语言设置目录":                                "Unable to open the language preferences folder.",
	"无法保存语言偏好，请检查本机设置目录":                        "Unable to save the language preference. Check the local settings folder.",
	"请选择简体中文或英语":                                "Choose Simplified Chinese or English.",
	"无法启动本机管理器。":                                "Could not start the local manager.",
	"选择平时启动 GTA VI 使用的 vodka.exe":               "Select the vodka.exe you use to launch GTA VI",
	"无法打开文件选择窗口，也可将 vodka.exe 拖放到 TideFM.exe 上": "Cannot open the file picker. You can also drag vodka.exe onto TideFM.exe.",
	"未能打开默认浏览器或文件夹，请检查系统设置":                     "Could not open your default browser or folder. Check Windows settings.",
	"需要 Windows x64":     "Windows x64 is required.",
	"请在 Windows 使用目录选择器": "Use the file picker on Windows.",
	"需要选择 vodka.exe":     "Select vodka.exe.",
	"请先选择 vodka.exe":     "Select vodka.exe first.",
	"启动器目录已改变，请刷新页面后重试":  "The launcher folder changed. Refresh the page and try again.",
	"请检查设置":              "Check your settings.",
	"曲库已改变，请重新扫描":        "The library changed. Rescan it.",
	"未知请求":               "Unknown request.",

	// Launcher and installation.
	"目录无效":         "Invalid folder.",
	"请选择启动程序所在文件夹": "Select the folder that contains the launcher.",
	"找不到 vodka.exe。请在实际使用的 Vodka 目录里选择该文件": "Could not find vodka.exe. Select the file in the Vodka folder you actually use.",
	"内置上游压缩包校验失败":                          "The bundled upstream ZIP failed its integrity check.",
	"电台组件不完整":                              "Some radio components are missing.",
	"双语播放插件校验失败":                           "The bilingual plugin failed its integrity check.",
	"F7 菜单程序校验失败":                          "The F7 menu program failed its integrity check.",
	menuConflict:                           "Could not verify " + menuFile + ". Close the game, move the existing file out of the plugins folder, then click Check again.",
	"其他版本":                                 "Other version",
	"原版 Custom Radio 2.0.1":                "Original Custom Radio 2.0.1",
	"检测到集成式 script-host。此版只支持独立 VISE，请选择另一套启动器。": "Integrated script-host detected. Select a launcher with standalone VISE.",
	"此处未检测到独立 VISE。请确认目录，或先安装并启动 VISE。":          "Standalone VISE was not detected. Check the folder or install and start VISE first.",
	"发现旧版 gta6-fm.asi，请先退出游戏并将旧插件移出 plugins。":    "Found the old gta6-fm.asi plugin. Close the game and move it out of the plugins folder.",
	"请先退出游戏再安装电台":                                "Close the game before installing the station.",
	"已安装另一版电台，需要明确确认备份与替换":                       "A different version is installed. Confirm that you want to back up and replace the plugin.",
	"请退出游戏再保存，避免游戏关闭时覆盖设置":                       "Close the game before saving so your changes are not overwritten when you exit.",
	"未找到 radio.ini，请先安装或修复":                      "Could not find radio.ini. Install or repair the station first.",
	"台名请用简短的文字或数字，最多 48 个 UTF-8 字节":              "Use a short station name of up to 48 UTF-8 bytes. Avoid special characters.",
	"音量或广告比例无效":                                  "Invalid volume or ad frequency.",
	"配置编码不是 UTF-8，请先备份并检查 radio.ini":             "The configuration is not UTF-8. Back up radio.ini and check its encoding.",
	"播放卡片模式无效":                                   "Invalid Now Playing card mode.",
	"卡片时长需在 1 至 10 秒之间":                          "Set the card duration to 1–10 seconds.",

	// Artwork, lyrics and audio validation.
	"未知台标，请重新选择":                                    "Unknown station artwork. Select it again.",
	"台标文件不能超过 4 MB":                                 "Station artwork must be 4 MB or smaller.",
	"请选择长边不超过 3000 像素的 JPG 或 PNG":                   "Choose a JPG or PNG up to 3,000 pixels on its longest side.",
	"无法读取台标图片，请检查文件":                                "Could not read the station artwork. Check the image file.",
	"请退出游戏后再更换电台封面":                                 "Close the game before changing the station artwork.",
	"请先安装或修复电台":                                     "Install or repair the station first.",
	"radio.ini 编码异常，请检查 UTF-8 设置":                   "Check that radio.ini uses UTF-8 encoding.",
	"请选择普通 MP3、FLAC、WAV 或 OGG Vorbis 文件，路径中不要含特殊字符": "Choose an MP3, FLAC, WAV or OGG Vorbis file with no special characters in its path.",
	"请先安装电台":                                        "Install the station first.",
	"路径太长，请缩短文件名":                                   "The path is too long. Shorten the file name.",
	"单曲超过 512 MB 上限":                                "The track exceeds the 512 MB limit.",
	"曲库中已有相同内容，已跳过":                                 "This track is already in your library. Skipped.",
	"歌曲已在「已移出」中，请重新加入":                              "This track is in Removed. Add it back to rotation.",
	"仅能移动由本工具导入的曲目":                                 "You can only move tracks imported by this manager.",
	"目标位置已有同名目录，请在资源管理器检查":                          "A folder with that name already exists. Check the destination in File Explorer.",
	"歌曲文件夹包含额外文件，请手动整理":                             "The track folder contains extra files. Review them in File Explorer.",
	"歌曲正被占用或无法移动，请退出游戏后再试":                          "Could not move the track. Close the game and try again.",
	"请先导入可播放的音乐":                                    "Import a playable track first.",
	"请使用带 [00:01.00] 时间戳的 UTF-8 LRC，最大 256 KB":      "Use a UTF-8 LRC file with timestamps like [00:01.00], up to 256 KB.",
	"未知附件": "Unknown attachment type.",
	"只接受不超过 4 MB、3000 × 3000 的 JPG 或 PNG": "Choose a JPG or PNG up to 4 MB and 3,000 × 3,000 pixels.",
	"图片文件损坏": "The image is damaged.",
	"已有不同格式的封面，请选择同格式替换":               "Use the same image format as the existing cover.",
	"音频头、数据长度或编码异常，请重新导出歌曲":            "Invalid audio header, length or encoding. Export the track again.",
	"请使用 MP3、FLAC、WAV 或 OGG Vorbis 文件": "Choose an MP3, FLAC, WAV or OGG Vorbis file.",
	"车载电台只支持单声道和双声道音频":                 "The in-car radio supports only mono and stereo audio.",
	"请将 WAV 转换为标准 PCM 或 32 位浮点格式":      "Convert the WAV file to standard PCM or 32-bit floating point.",
	"OGG 需要使用 Vorbis 编码，请检查文件或转换为 MP3": "OGG requires Vorbis encoding. Check the file or convert it to MP3.",

	// Playback diagnostics. The UI replaces Custom with the user's station name.
	"还没有电台日志。启动游戏后进入故事模式，上车选择 Custom，再刷新。": "No radio log yet. Enter Story Mode, get in a vehicle, select Custom and refresh.",
	"无法安全读取 radio.log": "Cannot safely read radio.log.",
	"请确认电台目录及日志是普通本地目录和文件，且有读取权限。":          "Make sure the radio folder and log are regular local files and that you have read access.",
	"原生音频未接入，插件可能已切换到独立播放。":                 "Native audio is disconnected. The plugin may be using its own audio output.",
	"检测到旧版 gta6-fm.asi，当前插件无法启用。":           "The old gta6-fm.asi plugin is preventing this version from starting.",
	"当前 VISE 缺少电台所需接口。":                     "This version of VISE lacks an interface required by the radio.",
	"游戏电台轮盘暂时不可用。":                          "The in-game radio wheel is currently unavailable.",
	"本地歌曲读取失败，请用未加密的 MP3 或 WAV 试播。":         "Could not read the local track. Try an unencrypted MP3 or WAV file.",
	"无法打开音频输出，请检查 Windows 默认播放设备。":          "Could not open the audio output. Check the default playback device in Windows.",
	"已手动暂停，请恢复播放。":                          "Playback is paused. Resume playback to continue.",
	"退出暂停菜单后再检查。":                           "Close the pause menu and check again.",
	"请切回游戏窗口。":                              "Switch back to the game window.",
	"通话期间电台暂停，通话结束后再检查。":                    "The radio is paused during calls. Check again after the call.",
	"退出游戏，检查 VISE、游戏版本及旧插件冲突后重启。":           "Close the game. Check the VISE and game versions and remove any plugin conflicts before restarting.",
	"插件未请求游戏原生音频。":                          "The plugin did not request native game audio.",
	"退出游戏，在 radio.ini 确认 game_sound=1 后重启。": "Close the game, check that game_sound=1 in radio.ini and restart.",
	"请核对 GTA VI 1.0.2.1 和 VISE 的兼容性，再重启游戏。": "Check VISE compatibility with GTA VI 1.0.2.1, then restart the game.",
	"尝试下一首，检查源文件格式和播放设备。":                   "Try the next track. Check the file format and your playback device.",
	"插件尚未找到本地音乐。导入后等几秒再刷新。":                 "No local music found yet. Import a track, wait a few seconds and refresh.",
	"本次日志有本地曲目和原生播放记录，请在车内确认实际声音。":          "The log shows a local track and native playback. Check whether you hear music in the car.",
	"已读到本地曲目，尚未见原生播放记录。上车选择 Custom 后再刷新。":   "A local track was read, but native playback has not been logged yet. Get in a vehicle, select Custom and refresh.",
	"上车选 Custom，音源切到 Local Music，播放片刻后刷新。":  "Get in a vehicle, select Custom and switch to Local Music. Let it play briefly, then refresh.",
	"电台已启动，等待加载音乐和原生音频。":                    "The radio has started. Waiting for tracks and native audio.",
	"尚未识别到本次播放信息，请进入游戏并选择 Custom 后刷新。":      "No playback details for this session yet. Enter the game, select Custom and refresh.",
}
