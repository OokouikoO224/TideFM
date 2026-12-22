# Tide FM · 潮汐电台 v0.2.0

Windows x64 单机音乐管理器。支持本地 MP3、FLAC、WAV 与 OGG Vorbis 的导入、试听、轮播管理、歌曲封面、LRC 歌词与播放日志诊断。启动器使用独立 VISE，推荐 0.9.5，游戏原生音频目标为 GTA VI 1.0.2.1。

安装后在车内打开电台轮盘选择 Custom，必要时按 Page Down 切换到 Local Music。网页试听独立于游戏，实机验证前先停止试听。

## 构建

使用 Python 3.10+ 和 Go 1.27.5。在 Windows x64 PowerShell 执行以下命令。

```powershell
python prepare.py
cd manager
go test ./...
go build -buildvcs=false -trimpath -ldflags="-s -w -H=windowsgui" -o ../TideFM.exe .
```

prepare.py 下载并校验固定版本的上游发布包。管理器源码和试音曲取自 v0.2.0 原始交付包。试音由 codec-test/fixtures.py 合成。此基线保留当时的英文游戏插件。

## 许可

Tide FM 与 [GTA6 Custom Radio v2.0.1](https://github.com/kunaiss/GTA-6-Custom-Radio-Station/tree/168661c3c344bc09fe6ffdd8d7fe1b20fe0d9a66) 使用 GPL-3.0-or-later。感谢 kunaiss、Switchbladd 和原项目的贡献者。第三方组件保留各自许可。上游的完整源码可从上述提交取得。禁止把个人存档、游戏资源、私人音频或凭据提交到此仓库。