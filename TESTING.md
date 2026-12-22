# Tide FM 验证范围

<a name="f7"></a>

## v0.3.2 本地测试版 · F7 验收清单

本次开发环境缺少真实 Windows 游戏会话。以下是验收条件，键鼠隔离、窗口焦点和车内出声仍需在实机验证。

### 已完成的离线验证

- 使用 Windows x64 目标编译配套 ASI、独立菜单程序和管理器。核对 ASI 两个 VISE 入口、窗口程序的 PE 类型和安装组件的 SHA-256。
- 在实际菜单数据模型和进程间数据格式上测试长按与松开 F7、打开面板时的授权回调、前台条件判断、中英文各 7 个页面的条目、延迟切页、丢弃过期请求、关闭后重新打开。覆盖子页、台名草稿和快捷键录制。测试使用模拟的前台状态，不包含真实 Windows 窗口事件。
- C++ 菜单与播放卡片检查、15 项 Rust 测试、Go 测试和竞态检测、Chromium 试听与升级测试通过。解码器可读取 MP3、FLAC、WAV、OGG 试音文件，拒绝损坏样本。

### 安装与升级

- 在临时目录分别模拟全新安装和从 v0.2.0、v0.3.0、v0.3.1 升级。核对旧插件备份，比较升级前后的 `radio.ini`、音乐、台标和语言偏好。
- 对照手动安装目录，核对管理器写入的 `plugins/gta6-custom-radio.asi` 与 `plugins/tidefm-menu-032.exe`。在测试目录移走菜单程序，检查「修复电台」能否补齐。放入未识别的同名文件，检查管理器能否保留原文件并提示冲突。

### Windows 游戏内复核（待测）

| 操作 | 预期结果 |
| --- | --- |
| 关闭管理器，进入故事模式，在暂停画面出现提示后按住 F7，再松开 | 只打开一次独立面板，前台进程为 `tidefm-menu-032.exe`。 |
| 在列表中移动鼠标、点击、滚动，按方向键和 Enter | 仅面板响应。游戏暂停页的选项、焦点和滚动位置不随操作变化。 |
| 展开下拉框，依次点击 7 个页面，再用 Ctrl + Tab 和 Ctrl + Shift + Tab 来回切页 | 每页显示对应内容，菜单刷新不打断下拉选择。切换到英文再重复一次。 |
| 在根页、子页、下拉框、文本编辑和快捷键录制中分别按 F7 | 每次都关闭整个面板。录制时不把 F7 写入快捷键。松开后游戏恢复操作，面板不会立即重开。 |
| 面板展开时按 Alt + Tab 切到其他程序，再手动切回 | 其他程序可以正常使用，面板不会抢回焦点。切回后检查能否再次打开和关闭面板。 |
| 在游戏取消暂停、退出和再次启动后检查 | 不残留挡住操作的窗口。重开后能再次使用，曲库和已保存设置保持不变。 |
| 在提供原生暂停侧栏的环境中打开电台设置 | 仍然使用原生菜单，操作不会同时打开第二个面板。 |

建议先在无边框窗口中检查，再记录全屏模式和 Vodka 第一人称视角开关是否影响结果。出现异常时记录 Tide FM、Vodka、VISE 和游戏版本、输入方式、复现步骤及出错时的前台窗口。

## v0.3.1 既有验证记录

v0.3.1 的验证覆盖编译、界面逻辑、文件读写和模拟宿主。实机画面、热键焦点、中文字体覆盖和车内实际出声尚未确认。

- 分别用 v0.2.0 的上游英文插件和 v0.3.0 的中文插件作为升级输入。用真实管理器在临时目录验证旧 ASI 备份、配置、音乐和新 ASI，v0.3.0 测试另外逐字节检查自定义台标。
- 使用 Clang/LLD 19 对 Windows x64 MSVC ABI、Windows SDK 10.0.26100 和 VISE 0.9.5 头文件编译 C++。Rust 用 x86_64-pc-windows-msvc 和静态 CRT。检查 PE、vise_plugin_init、vise_plugin_shutdown 导出及中英文字符串。此次未在 Windows 上实际加载 DLL。常规 Windows 构建流程包含加载测试。
- 本机 Rust 测试覆盖原生面板逻辑。C++ 测试覆盖 102 个设置、7 个标签页、原始台名与曲名保留、切歌同步、封面回退。布局测试覆盖 1280×720、1920×1080、2560×1440、3440×1440 和 3840×2160。布局测试是几何校验，实际文字取决于游戏环境。
- Go 测试包含权限边界、旧插件备份、音频预检、图像解析、台标生成、图片限制和配置保存。Chromium 使用临时目录中的空白启动器标记，验证 MP3、WAV、FLAC、OGG 的导入、试听和跳转，并覆盖台名、三种台标、上传、LRC、日志摘要、升级及恢复轮播。

### 双语切换

- 管理器使用真实本机服务和 Chromium 验证。覆盖首次启动、切换时继续试听、搜索词和曲目标签保留、弹窗内切换、未保存的台名与预设、英文错误提示与诊断、跨浏览器语言和随机端口持久化。测试环境的用户配置、启动器均使用临时目录。
- C++ 菜单测试直接调用插件使用的 NativePane，覆盖「播放」首行和独立面板按钮的语言切换、7 个标签页的中英文映射、用户值不变、过期事件拒绝、偏好持久化和只读目录的会话回退。测试替代了 Windows 按键编号、时钟和配置写入器。15 项 Rust 测试及 VISE 离线接口检查通过。离线测试不能证明实机渲染正确。
- 建议在游戏内复核两种入口、关闭再打开菜单、重启后语言保留、轮盘和切歌、英文长标签、中文缺字、播放卡片与键盘焦点。部分宿主可能缓存菜单标题。

## 在 v0.3.2 源码目录复现离线检查

源码目录下执行 `python build.py --sources`。固定版本的上游源码和生成后的补丁结果在 build/custom-radio。Linux 下使用支持 C++20 的 g++、Python 3、Rust 和 FFmpeg。

```sh
g++ -std=c++20 -Ibuild/custom-radio/src native/menu/check.cpp -o build/check
build/check
python3 native/menu/test.py build/custom-radio
python3 native/hud/test.py build/custom-radio
cargo test --release --locked --manifest-path build/custom-radio/third_party/radio-native/Cargo.toml
python3 codec-test/run.py --upstream build/custom-radio
```

将同一次编译生成的 `gta6-custom-radio.asi` 和 `tidefm-menu-032.exe` 放在同一目录，执行 `python3 build.py --local-build /path/to/gta6-custom-radio.asi` 嵌入管理器，再运行以下测试。浏览器测试需要 Python Playwright 和 Chromium，重复、损坏测试文件会按预期返回 HTTP 400。试音文件与样本需字节一致，供测试去重。

```sh
cp manager/soundcheck.mp3 codec-test/fixtures/Drive.mp3
(cd manager && go test -race -count=1 ./... && go build -buildvcs=false -o ../linux .)
CHROMIUM=/usr/bin/chromium python3 tests/ui.py
CHROMIUM=/usr/bin/chromium python3 tests/bilingual.py
```

若要额外检查 v0.3.0 和 v0.3.1 覆盖升级，请分别将环境变量 `TIDE_PREVIOUS_ASI` 指向对应版本的原始 `Manual/plugins/gta6-custom-radio.asi`，各运行一次 `tests/bilingual.py`。脚本会检查旧插件校验值，只读原件并复制到临时目录。

可选的 Linux 交叉编译辅助脚本 tools/cross.py 记录本次编译参数，开发者需自行准备合规的 MSVC、Windows SDK、Clang、Rust 依赖，不包含工具链或下载许可确认。生产使用推荐走 Windows 构建流程。
