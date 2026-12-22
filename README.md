<p align="center">
  <strong><a href="README.md">简体中文</a></strong> &nbsp;|&nbsp; <a href="README.en.md">English</a>
</p>

<div align="center">
  <img src="manager/ui/mark.svg" width="56" height="56" alt="">
  <h1>Tide FM · 潮汐电台</h1>
  <p>把自己的歌单带进 GTA VI 故事模式。从电台轮盘选中你的台名，上车就能听。</p>
  <p>
    <strong><a href="https://github.com/OokouikoO224/TideFM/releases/download/v0.3.3/TideFM-0.3.3-Windows-x64.zip">下载 v0.3.3 · Windows x64</a></strong>
    &nbsp; · &nbsp; <a href="https://github.com/OokouikoO224/TideFM/releases">全部版本</a>
    &nbsp; · &nbsp; <a href="docs/GUIDE.md">使用与排错</a>
    &nbsp; · &nbsp; <a href="CHANGELOG.md">更新日志</a>
  </p>
</div>

> **v0.3.3**　管理器会自动提取专辑图，缺图时依次查询四个可选来源。老曲库点「一键补全曲库封面」。继续使用 v0.3.2 的游戏插件与 F7 窗口。[F7 用法与排错](docs/GUIDE.md#f7)

![中文曲库管理器展示轮播列表、专辑封面、试听进度和同步歌词](docs/images/studio.png)

*图为 v0.3.1 本地管理器，使用演示曲目。游戏内的播放卡片和暂停菜单是另外两个界面。*

Tide FM 是一款非官方单机自电台模组。用管理器整理本地歌曲、挑选台标，再由游戏插件负责车内播放。导入完成后可以关闭管理器。

> **安装前**　请准备 Windows x64、[Vodka](https://github.com/skuza-oss/vodka) 和独立版 [VISE](https://github.com/letilav0/VISE)。目标环境为 GTA VI 1.0.2.1、VISE 0.9.5，暂不支持集成式 script-host。v0.3.3 已完成编译、管理器试听和模拟升级测试。测试版的专辑图显示已获实机确认。车内声音、中文字体及按键焦点仍待实机确认。[查看测试范围](TESTING.md)

## 切换界面语言

- **管理器**　打开页面，在顶部选择「简体中文」或「English」。首次启动跟随浏览器语言。切换时保留当前曲目和试听进度。
- **游戏内**　从暂停菜单进入「潮汐电台设置」，或在出现提示时按 <kbd>F7</kbd>。在「播放」页选中第一项「Language / 语言」即可切换。独立 F7 面板还提供单独的语言按钮。

两处偏好分别保存。游戏菜单初次使用时跟随 Windows 显示语言。如果原生菜单仍显示旧标题，可重新打开菜单或重启游戏。

## 第一次上车

1. **装好电台。** 退出游戏和所有 Vodka 进程。完整解压所选版本的 Windows 安装包，运行 `TideFM.exe`，选择平时启动游戏的 `vodka.exe`，再点「安装电台」。
2. **先听一首。** 点「添加试音曲」，或将未加密的 MP3、FLAC、PCM WAV、OGG Vorbis 拖入曲库。单曲最大 512 MB。进游戏前先停掉网页试听。
3. **切到自电台。** 进入故事模式，上车打开电台轮盘，选 **Custom** 或自己取的台名。如果有多个音源，保持轮盘打开，按 <kbd>Page Down</kbd> 切到 **Local Music**。

**已安装 v0.3.2**　退出游戏和原管理器，在新版目录启动 `TideFM.exe`，选择同一个启动器，无需重装插件或重新导入。更早版本按提示点「备份并替换插件」。[升级与回退指南](docs/GUIDE.md#upgrade)

## 使用 F7 面板

暂停游戏，出现提示后按 <kbd>F7</kbd>。打开顶部下拉框选择「音源」「电台」等页面，或用 <kbd>Ctrl</kbd> + <kbd>Tab</kbd> 切到下一页，加按 <kbd>Shift</kbd> 切到上一页。再按一次 <kbd>F7</kbd> 即可从任意子页或编辑状态关闭面板，回到游戏。

管理器会将 `tidefm-menu-032.exe` 和 `gta6-custom-radio.asi` 一起安装到 `plugins`。插件自动启动独立的前台窗口来接收键鼠，管理器可以关闭。若暂停菜单直接显示原生侧栏入口，按原来的方式操作即可。键鼠隔离仍待实机验证。

如果看不到面板，可试用无边框窗口模式。若按 F7 同时切换了游戏视角，可临时关闭 Vodka 的第一人称视角后重试。

## 在游戏里显示专辑封面

1. 退出游戏，打开 v0.3.3 管理器。新歌导入时自动处理。已有曲库点 **一键补全曲库封面**，可随时取消。曲目旁会显示图片来源。
2. 依次使用 **手动封面 → 内嵌封面 → 联网封面 → 电台台标**。管理器可从常见 MP3 和 FLAC 提取 JPG、PNG。自动补全保留手动图片。匹配有误时，选中歌曲，点「更换封面」并选择不超过 4 MB、宽高各不超过 3000 像素的 JPG 或 PNG。
3. 在「电台设置」中将「游戏内播放卡片」选为「每首歌都显示」，勾选「显示封面」并保存。重启游戏，在车里切到这首歌，查看播放卡片左侧或独立 F7 面板上的缩略图。轮盘上仍显示电台台标。

**搜索来源** 默认按 Deezer → 网易云音乐 → TheAudioDB → MusicBrainz（Cover Art Archive 提供图片）的顺序查询。展开「搜索来源」可勾选平台、点「上移」调整顺序。当前来源不可用、结果不确定或图片无效时，自动尝试下一个来源。找到可靠的封面就停止。已有图片不受排序变化影响。

**联网补全封面** 默认开启。导入或点击补全时，仅为缺图的托管歌曲查询歌手、歌名和版本，部分字段可能从文件名提取。专辑名和时长在本机核对，音频和完整路径留在电脑上。关闭联网后仍会提取内嵌图片。[排查专辑封面](docs/GUIDE.md#album-art)

## 给电台换个样子

| 想做什么 | 在哪里设置 |
| --- | --- |
| 改台名和台标 | 「电台设置」里修改名称。进入「预设与自定义」选一张预设或上传 JPG、PNG，再单独点「保存封面」。 |
| 显示正在播放的歌 | 卡片读取标题和歌手，显示补全后的单曲封面，缺图时使用台标。打开轮盘可再次查看。 |
| 管理轮播和歌词 | 在曲库里按歌名或歌手搜索，移出后仍可重新加入。选中歌曲可以添加封面或同步 LRC 歌词。 |
| 调整游戏内选项 | 暂停菜单里找「潮汐电台设置」。出现 <kbd>F7</kbd> 提示时可打开独立面板。两种菜单入口由宿主环境决定。 |

<details>
<summary>预览三个台标 · 海岸落日、星际黑胶、深海电波</summary>

<p align="center"><img src="docs/images/presets.png" width="390" alt="电台封面选择器，当前选中星际黑胶"></p>

自定义图片最大 4 MB，长边不超过 3000 像素。管理器会居中裁成 256 × 256 的方形台标。台标与单曲封面分开保存。

</details>

## 默认按键

| <kbd>End</kbd> | <kbd>Home</kbd> | <kbd>Pause</kbd> | <kbd>Page Down</kbd> |
| :---: | :---: | :---: | :---: |
| 下一首 | 从头播放或上一首 | 暂停或继续 | 轮盘打开时切换音源 |

网页能听到歌，车里却没有声音？先选「海岸试音」，再看管理器的「游戏播放检查」。[排查播放问题](docs/GUIDE.md#playback) · [反馈问题](https://github.com/OokouikoO224/TideFM/issues)

## 选择版本

| 版本 | 适用场景 | Windows x64 安装包 |
| --- | --- | --- |
| [v0.3.3](https://github.com/OokouikoO224/TideFM/releases/tag/v0.3.3) | 自动提取专辑封面、四个搜索来源和一键补全 | [下载 ZIP](https://github.com/OokouikoO224/TideFM/releases/download/v0.3.3/TideFM-0.3.3-Windows-x64.zip) |
| [v0.3.2](https://github.com/OokouikoO224/TideFM/releases/tag/v0.3.2) | F7 独立窗口、下拉菜单与 Ctrl + Tab 切页 | [下载 ZIP](https://github.com/OokouikoO224/TideFM/releases/download/v0.3.2/TideFM-0.3.2-Windows-x64.zip) |
| [v0.3.1](https://github.com/OokouikoO224/TideFM/releases/tag/v0.3.1) | 管理器、F7 和原生设置菜单支持中英文切换，各自记住语言 | [下载 ZIP](https://github.com/OokouikoO224/TideFM/releases/download/v0.3.1/TideFM-0.3.1-Windows-x64.zip) |
| [v0.3.0](https://github.com/OokouikoO224/TideFM/releases/tag/v0.3.0) | 中文游戏菜单、播放卡片、台名与台标自定义 | [下载 ZIP · 17.01 MB](https://github.com/OokouikoO224/TideFM/releases/download/v0.3.0/TideFM-0.3.0-Windows-x64.zip) |
| [v0.2.0](https://github.com/OokouikoO224/TideFM/releases/tag/v0.2.0) | 中文曲库管理器搭配英文游戏插件，供旧版回退与对照 | [下载 ZIP · 14.79 MB](https://github.com/OokouikoO224/TideFM/releases/download/v0.2.0/TideFM-0.2.0-Windows-x64.zip) |

以上发布包均附带管理器、插件和试音曲。GitHub 自动提供的 **Source code** 归档用于开发。安装包的 SHA-256 见各版发布说明。

## 开发与许可

- [从源码构建](docs/BUILD.md) · [测试记录](TESTING.md) · [对比 v0.3.2 与 v0.3.3](https://github.com/OokouikoO224/TideFM/compare/v0.3.2...v0.3.3)
- **数据和联网**　导入会将音乐复制到启动器所在盘。可在曲库关闭联网补全或停用单个来源。游戏内歌词默认关闭。开启后若没有匹配的本地歌词，播放组件可能向 LRCLIB 查询歌名、歌手和时长。诊断摘要由用户自行复制。
- **项目来源**　基于 [GTA6 Custom Radio v2.0.1](https://github.com/kunaiss/GTA-6-Custom-Radio-Station/tree/168661c3c344bc09fe6ffdd8d7fe1b20fe0d9a66)，感谢 kunaiss、Switchbladd 和上游贡献者。Tide FM 的改动包括双语管理器、菜单本地化、播放卡片与电台封面。
- **许可**　Tide FM 和上游电台代码使用 [GPL-3.0-or-later](LICENSE.txt)。[Go](LICENSE-Go.txt)、Rust、Barlow、MinHook 等组件保留各自许可。安装包不提供游戏、启动器、VISE 或商业曲库。
