# v0.3.1 验证范围

本版验证覆盖编译、界面逻辑、文件读写和模拟宿主。开发环境没有真实 Windows 桌面、Vodka、VISE 或 GTA VI，无法确认实机画面、热键焦点、中文字体覆盖和车内实际出声。

- 分别用 v0.2.0 的上游英文插件和 v0.3.0 的中文插件作为升级输入。用真实管理器在临时目录验证旧 ASI 备份、配置、音乐和新 ASI，v0.3.0 测试另外逐字节检查自定义台标。
- 使用 Clang/LLD 19 对 Windows x64 MSVC ABI、Windows SDK 10.0.26100 和 VISE 0.9.5 头文件编译 C++。Rust 用 x86_64-pc-windows-msvc 和静态 CRT。检查 PE、vise_plugin_init、vise_plugin_shutdown 导出及中英文字符串。此次未在 Windows 上实际加载 DLL。常规 Windows 构建流程包含加载测试。
- 本机 Rust 测试覆盖原生面板逻辑。C++ 测试覆盖 102 个设置、7 个标签页、原始台名与曲名保留、切歌同步、封面回退。布局测试覆盖 1280×720、1920×1080、2560×1440、3440×1440 和 3840×2160。布局测试是几何校验，实际文字取决于游戏环境。
- Go 测试包含权限边界、旧插件备份、音频预检、图像解析、台标生成、图片限制和配置保存。Chromium 使用临时目录中的空白启动器标记，验证 MP3、WAV、FLAC、OGG 的导入、试听和跳转，并覆盖台名、三种台标、上传、LRC、日志摘要、升级及恢复轮播。

## 双语切换

- 管理器使用真实本机服务和 Chromium 验证。覆盖首次启动、切换时继续试听、搜索词和曲目标签保留、弹窗内切换、未保存的台名与预设、英文错误提示与诊断、跨浏览器语言和随机端口持久化。测试环境的用户配置、启动器均使用临时目录。
- C++ 菜单测试直接调用插件使用的 NativePane，覆盖「播放」首行和独立面板按钮的语言切换、7 个标签页的中英文映射、用户值不变、过期事件拒绝、偏好持久化和只读目录的会话回退。测试替代了 Windows 按键编号、时钟和配置写入器。15 项 Rust 测试及 VISE 离线接口检查通过。离线测试不能证明实机渲染正确。
- 建议在游戏内复核两种入口、关闭再打开菜单、重启后语言保留、轮盘和切歌、英文长标签、中文缺字、播放卡片与键盘焦点。部分宿主可能缓存菜单标题。

## 复现

源码目录下执行 `python build.py --sources`。固定版本的上游源码和生成后的补丁结果在 build/custom-radio。Linux 下使用支持 C++20 的 g++、Python 3、Rust 和 FFmpeg。

```sh
g++ -std=c++20 -Ibuild/custom-radio/src native/menu/check.cpp -o build/check
build/check
python3 native/menu/test.py build/custom-radio
python3 native/hud/test.py build/custom-radio
cargo test --release --locked --manifest-path build/custom-radio/third_party/radio-native/Cargo.toml
python3 codec-test/run.py --upstream build/custom-radio
```

准备好本次编译的 ASI 后用 `python3 build.py --local-build /path/to/gta6-custom-radio.asi` 嵌入管理器，再运行以下测试。浏览器测试需要 Python Playwright 和 Chromium，重复、损坏测试文件会按预期返回 HTTP 400。试音文件与样本需字节一致，供测试去重。

```sh
cp manager/soundcheck.mp3 codec-test/fixtures/Drive.mp3
(cd manager && go test -race -count=1 ./... && go build -buildvcs=false -o ../linux .)
CHROMIUM=/usr/bin/chromium python3 tests/ui.py
CHROMIUM=/usr/bin/chromium python3 tests/bilingual.py
```

若要额外检查 v0.3.0 覆盖升级，请设置环境变量 `TIDE_PREVIOUS_ASI` 指向该版原始 `Manual/plugins/gta6-custom-radio.asi` 后运行 `tests/bilingual.py`。脚本会检查旧插件校验值，只读原件并复制到临时目录。

可选的 Linux 交叉编译辅助脚本 tools/cross.py 记录本次编译参数，开发者需自行准备合规的 MSVC、Windows SDK、Clang、Rust 依赖，不包含工具链或下载许可确认。生产使用推荐走 Windows 构建流程。
