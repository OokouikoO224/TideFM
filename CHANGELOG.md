# 版本记录

[项目首页](README.md) · [安装与回退](docs/GUIDE.md#upgrade) · [所有发布包](https://github.com/OokouikoO224/TideFM/releases)

## [v0.3.3](https://github.com/OokouikoO224/TideFM/releases/tag/v0.3.3) · 自动提取与多源补全专辑封面

2026-12-22 · [Windows x64 安装包](https://github.com/OokouikoO224/TideFM/releases/download/v0.3.3/TideFM-0.3.3-Windows-x64.zip) · [操作指南](docs/GUIDE.md#album-art) · [测试记录](TESTING.md)

- 导入时从 MP3、FLAC 提取 JPG 或 PNG，保存到对应曲目旁，保留音频原文件。
- 依次使用 Deezer、网易云音乐、TheAudioDB、MusicBrainz 和配套的 Cover Art Archive 查找图片。支持勾选和调整四个来源的优先级，使用专辑、版本及曲长排除错误结果。联网默认开启，可以关闭。
- 增加「一键补全曲库封面」、图片来源、进度和取消按钮。手动图片优先，已有图片可离线使用。
- 复用 v0.3.2 游戏插件和 F7 程序。已经安装 v0.3.2 或 v0.3.3 单源测试版的用户直接运行新管理器即可。测试版已收到游戏内封面正常显示的反馈。

## [v0.3.2](https://github.com/OokouikoO224/TideFM/releases/tag/v0.3.2) · F7 菜单键鼠修复

2026-12-22 · [Windows x64 安装包](https://github.com/OokouikoO224/TideFM/releases/download/v0.3.2/TideFM-0.3.2-Windows-x64.zip) · [源码](https://github.com/OokouikoO224/TideFM/tree/v0.3.2) · [专辑封面设置](docs/GUIDE.md#album-art) · [使用和排错](docs/GUIDE.md#f7) · [实机验证清单](TESTING.md#f7)

- **输入焦点**　独立 F7 面板改由前台进程接收键盘和鼠标，解决游戏也跟着响应的问题。原生暂停侧栏沿用原有方式。实际效果待实机确认。
- **切页**　可使用下拉框选择全部七个页面，也可以用 **Ctrl + Tab** 和 **Ctrl + Shift + Tab** 前后切页。
- **关闭**　再按一次 **F7** 即可退出整个面板，包括子页和编辑状态。录制快捷键时保留 F7 作为关闭键。
- **升级**　用 v0.3.2 管理器「备份并替换插件」。它会在 `plugins` 下配套安装 `gta6-custom-radio.asi` 与 `tidefm-menu-032.exe`。插件自动启动菜单程序。

## [v0.3.1](https://github.com/OokouikoO224/TideFM/releases/tag/v0.3.1) · 管理器与游戏菜单双语切换

2026-12-22 · [Windows x64 安装包](https://github.com/OokouikoO224/TideFM/releases/download/v0.3.1/TideFM-0.3.1-Windows-x64.zip) · [源码](https://github.com/OokouikoO224/TideFM/tree/v0.3.1) · [与 v0.3.0 对比](https://github.com/OokouikoO224/TideFM/compare/v0.3.0...v0.3.1)

- **管理器**　使用顶部的语言按钮切换简体中文和英文，覆盖安装、曲库、设置、台标、诊断和操作提示。首次使用跟随浏览器语言，之后记住手动选择。
- **游戏菜单**　在「播放」页的「Language / 语言」切换语言，独立 F7 面板也提供语言按钮。游戏语言独立保存，默认跟随 Windows。
- **文档**　[英文 README](README.en.md) 按实际英文按钮名称重写，配上英文管理器截图。
- **升级**　从 v0.2.0 或 v0.3.0 更新时，请在新版管理器中选「备份并替换插件」。旧设置和音乐保留。游戏内的字体、菜单焦点和车载播放仍待实机确认。

## [v0.3.0](https://github.com/OokouikoO224/TideFM/releases/tag/v0.3.0) · 中文菜单与个性化电台

2026-12-22 · [Windows x64 安装包](https://github.com/OokouikoO224/TideFM/releases/download/v0.3.0/TideFM-0.3.0-Windows-x64.zip) · [源码](https://github.com/OokouikoO224/TideFM/tree/v0.3.0) · [与 v0.2.0 对比](https://github.com/OokouikoO224/TideFM/compare/v0.2.0...v0.3.0)

- **游戏菜单**　翻译 7 个标签页和 102 个设置项。独立 F7 面板加入当前播放栏和深色配色，原生侧栏保留游戏布局。
- **播放卡片**　显示歌曲标题、歌手和封面。可调显示时机、停留时长和封面开关。打开轮盘可重新查看。
- **电台外观**　支持修改台名，提供海岸落日、星际黑胶、深海电波三套台标，支持自定义 JPG、PNG。
- **封面预览**　管理器支持预览常见 MP3 和 FLAC 内嵌专辑图。缺少单曲图和内嵌图时使用台标。
- **升级**　使用新版管理器替换英文插件，保留已有曲库、快捷键和配置。旧设置可能关闭了播放卡片。

当前已验证 Windows x64 编译、管理器试听和模拟升级。真实游戏内的声音、字体和按键焦点待确认。[测试范围](TESTING.md)

## [v0.2.0](https://github.com/OokouikoO224/TideFM/releases/tag/v0.2.0) · 本地曲库与车载播放

2026-12-22 归档发布 · [Windows x64 安装包](https://github.com/OokouikoO224/TideFM/releases/download/v0.2.0/TideFM-0.2.0-Windows-x64.zip) · [源码](https://github.com/OokouikoO224/TideFM/tree/v0.2.0)

- **曲库**　导入和试听本地 MP3、FLAC、PCM WAV 与 OGG Vorbis，支持移出和重新加入轮播。
- **曲目管理**　添加单曲封面和 LRC 歌词，通过试音曲和日志检查播放链路。
- **游戏插件**　中文管理器搭配原版 Custom Radio 2.0.1 英文插件。保留此版本用于回退与功能对照。
