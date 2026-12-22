# 从源码构建 Tide FM

[项目首页](../README.md) · [测试记录](../TESTING.md) · [版本记录](../CHANGELOG.md)

只想使用电台时，直接下载 [Windows x64 安装包](https://github.com/OokouikoO224/TideFM/releases/latest)。下面的步骤供修改源码和复现构建使用。

## v0.3.1

在 Windows x64 上准备 Python 3.10+、Go 1.27.5、CMake 3.24+、Visual Studio 的 C++ 桌面组件与 Windows SDK，以及支持 Rust 2024 edition 的工具链和 `x86_64-pc-windows-msvc` 目标。首次构建需能访问 GitHub 和 crates.io。

在 Visual Studio 开发者 PowerShell 中进入仓库根目录。以下示例从独立的版本目录构建，保留当前分支和工作区。

```powershell
git worktree add --detach ../TideFM-0.3.1 v0.3.1
Set-Location ../TideFM-0.3.1
python build.py
```

[prepare.py](../prepare.py) 固定上游源码、资源包和 VISE SDK 的来源及 SHA-256。[build.py](../build.py) 在构建目录应用菜单和播放卡片改动，编译并检查插件入口，测试管理器，最后生成 `dist/TideFM.exe` 和 `dist/Manual/plugins/`。安装时只需选择一种方式。

| 需要修改的部分 | 入口 |
| --- | --- |
| 曲库、设置和安装逻辑 | [manager](../manager) |
| 双语管理器界面 | [manager/ui](../manager/ui) |
| 游戏菜单与语言切换 | [native/menu](../native/menu) |
| 游戏内播放卡片 | [native/hud](../native/hud) |
| 音频样本与解码检查 | [codec-test](../codec-test) |

仅生成修改后的插件源码可运行 `python build.py --sources`，结果位于 `build/custom-radio/`。重跑时该目录会重建，请将长期修改放到对应的补丁源码中。若已从本项目源码编译出插件，可用 `python build.py --local-build <ASI路径>` 重新打包。测试命令和现有限制见 [TESTING.md](../TESTING.md)。

## v0.2.0

使用独立目录检出 [v0.2.0 标签](https://github.com/OokouikoO224/TideFM/tree/v0.2.0)，按该版本 [README 的构建步骤](https://github.com/OokouikoO224/TideFM/blob/v0.2.0/README.md) 操作。该版本直接使用固定的上游英文插件，构建管理器只需要 Python 和 Go。
