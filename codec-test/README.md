# 本地解码回归测试

需要 Linux、Python 3.8+、GCC/G++（支持 C++20），以及解压后的 [GTA-6-Custom-Radio-Station v2.0.1 源码](https://github.com/kunaiss/GTA-6-Custom-Radio-Station/tree/v2.0.1)。生成音频时还需支持 libmp3lame、FLAC、libvorbis 的 FFmpeg。

进入本目录运行下列命令，将最后一个参数改成包含 src 和 third_party 的源码目录。若源码已放在 ../ref/upstream，省略 --upstream 参数即可。

```sh
python3 run.py --upstream ../ref/upstream
```

脚本从上游源码中提取四种本地音源类，直接编译上游的解码器和标签读取代码。只将 Windows 文件打开接口换成 Linux 标准文件打开及解码器的窄路径入口。临时编译产物在结束时清理，成功后写入 results.txt。若 fixtures 目录缺少样本，自动生成全部五个文件。传入 --generate 会覆盖重建这五个测试文件。

Drive.wav 是由 fixtures.py 合成的原创六秒立体声片段。其余三种 Drive 文件由同一 WAV 转码，带有中文标题。“broken.mp3”仅包含无效数据，用于测试失败路径，请勿放进正常听歌的目录。

测试覆盖 PCM 输出、长度、信号强度、跳播后继续解码、标签和损坏文件识别。未验证 Windows 路径、游戏内音频输出或其他格式。
