"""Check Custom Radio v2.0.1's portable decoders under Linux. Requires GCC and Python 3."""
from pathlib import Path
import argparse
import os
import subprocess
import sys
import tempfile

HERE = Path(__file__).resolve().parent
parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("--upstream", type=Path, default=HERE.parent / "ref" / "upstream",
                    help="Path to the extracted GTA-6-Custom-Radio-Station v2.0.1 source tree")
parser.add_argument("--generate", action="store_true", help="Recreate audio fixtures with FFmpeg")
args = parser.parse_args()
src = args.upstream.resolve() / "src"
incs = src.parent / "third_party"
fixtures = ("Drive.wav", "Drive.flac", "Drive.mp3", "Drive.ogg", "broken.mp3")
log = HERE / "results.txt"
log.unlink(missing_ok=True)
with tempfile.TemporaryDirectory(dir=HERE) as tmp:
    temp = Path(tmp)
    def run(*args, capture=False):
        return subprocess.run(args, check=True, cwd=HERE, env={**os.environ, "TMPDIR": tmp},
                              stdout=subprocess.PIPE if capture else None, encoding="utf-8").stdout

    if args.generate or any(not (HERE / "fixtures" / f).is_file() for f in fixtures):
        run(sys.executable, "-B", "fixtures.py")

    # Include only the portable Source/file-decoder classes from the original engine.
    engine = (src / "radio_engine.cpp").read_text(encoding="utf-8-sig")
    segment = engine[engine.index("struct Source {"):engine.index("// MP4 / M4A / AAC / WMA: decoded by Windows")]
    (temp / "decoder.inc").write_text(segment, encoding="utf-8")
    # Omit the Win32 share_open.h wrapper. Keep the exact implementation macros and headers.
    dec = (src / "decoders_impl.c").read_text(encoding="utf-8-sig")
    (temp / "decoders.c").write_text(dec[dec.index("#define DR_MP3_IMPLEMENTATION"):], encoding="utf-8")
    run("gcc", "-O0", "-I", src, "-c", temp / "decoders.c", "-o", temp / "decoders.o")
    run("gcc", "-O0", "-c", src / "vorbis_impl.c", "-o", temp / "ogg.o")
    run("g++", "-std=c++20", "-O0", "-I", src, "-I", incs, "-I", tmp,
        "probe.cpp", src / "tags.cpp", temp / "decoders.o", temp / "ogg.o", "-o", temp / "probe")
    result = run(temp / "probe", capture=True)

report = ("GTA-6-Custom-Radio-Station v2.0.1 | Linux 解码测试\n"
          "使用上游本地音源类、dr_libs、stb_vorbis 和 tags.cpp，在 Linux 上用同款解码器的窄路径接口及标准文件读取打开 ASCII 文件名。\n"
          + result +
          "测试不涉及 Windows 文件共享、游戏加载、电台切换、车内扬声器或实际听感。\n")
log.write_text(report, encoding="utf-8")
print(report, end="")
