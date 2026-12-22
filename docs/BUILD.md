# 从源码构建 Tide FM

[项目首页](../README.md) · [测试记录](../TESTING.md) · [版本记录](../CHANGELOG.md)

## v0.3.3

使用当前包中的 `Source/TideFM`。v0.3.3 更新 Go 管理器和网页，沿用原版 v0.3.2 的 ASI 及配套 F7 程序。若从本包重建管理器，进入 `Source/TideFM` 后运行 `python build.py --local-build ../../Manual/plugins/gta6-custom-radio.asi`。联网封面使用 Go 标准库，不需要配置密钥。自动测试使用模拟服务。

在 Windows x64 上准备 Python 3.10+、Go 1.27.5、CMake 3.24+、Visual Studio 的 C++ 桌面组件与 Windows SDK，以及支持 Rust 2024 edition 的工具链和 `x86_64-pc-windows-msvc` 目标。首次构建需能访问 GitHub 和 crates.io。

在 Visual Studio 开发者 PowerShell 中进入包含 `build.py` 的源码根目录，执行以下命令。

```powershell
python build.py
```

[prepare.py](../prepare.py) 固定上游源码、资源包和 VISE SDK 的来源及 SHA-256。[build.py](../build.py) 在构建目录应用菜单和播放卡片改动，编译插件和独立 F7 菜单程序，检查插件入口并测试管理器。输出包括内嵌两项组件的 `dist/TideFM.exe` 和手动安装目录 `dist/Manual/plugins/`。安装时只需选择一种方式。

菜单窗口在单独的进程中运行。按前台进程判断输入归属的启动器因此可以区分游戏与面板。手动安装时应将 `gta6-custom-radio.asi` 和 `tidefm-menu-032.exe` 配套放在同一 `plugins` 目录下。插件负责启动菜单程序。

| 需要修改的部分 | 入口 |
| --- | --- |
| 曲库、设置和安装逻辑 | [manager](../manager) |
| 本地封面提取、联网检索与筛选 | [保存与优先级](../manager/coverstore.go) · [调度与 Deezer](../manager/covernet.go) · [网易云音乐与 TheAudioDB](../manager/covercatalogs.go) · [MusicBrainz 和 Cover Art Archive](../manager/coverarchive.go) · [匹配规则](../manager/covermatch.go) |
| 双语管理器界面 | [manager/ui](../manager/ui) |
| 游戏菜单与语言切换 | [native/menu](../native/menu) |
| 游戏内播放卡片 | [native/hud](../native/hud) |
| 音频样本与解码检查 | [codec-test](../codec-test) |

仅生成修改后的插件源码可运行 `python build.py --sources`，结果位于 `build/custom-radio/`。重跑时该目录会重建，请将长期修改放到对应的补丁源码中。若已从本项目源码编译出插件与菜单程序，请将两者放在同一个目录，再用 `python build.py --local-build <ASI路径>` 重新打包。测试命令和现有限制见 [TESTING.md](../TESTING.md)。

## v0.3.1

从带有 [v0.3.1 标签](https://github.com/OokouikoO224/TideFM/tree/v0.3.1) 的 Git 仓库构建旧版时，可在独立目录操作。v0.3.1 的 F7 面板随插件在游戏进程内运行。

```powershell
git worktree add --detach ../TideFM-0.3.1 v0.3.1
Set-Location ../TideFM-0.3.1
python build.py
```

## v0.2.0

使用独立目录检出 [v0.2.0 标签](https://github.com/OokouikoO224/TideFM/tree/v0.2.0)，按该版本 [README 的构建步骤](https://github.com/OokouikoO224/TideFM/blob/v0.2.0/README.md) 操作。该版本直接使用固定的上游英文插件，构建管理器只需要 Python 和 Go。
