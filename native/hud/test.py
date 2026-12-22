#!/usr/bin/env python3
"""Run on Linux with a C++20 compiler. Pass the clean OR patched source root."""
from pathlib import Path
import os
import shutil
import subprocess
import sys
import tempfile

sys.dont_write_bytecode = True
from apply import apply

here = Path(__file__).resolve().parent
root = Path(sys.argv[1]).resolve()
with tempfile.TemporaryDirectory() as name:
    temp = Path(name)
    shutil.copytree(root / "src", temp / "src")
    shutil.copy2(root / "VERSION", temp)
    if not (temp / "src" / "tide_hud.hpp").exists():
        apply(temp)
    # The geometry headers can be compiled independently. No platform calls
    # appear in them. Only supply a forward declaration for the VISE handle.
    (temp / "vise.h").write_text("#pragma once\nstruct vise_host_api_v1;\n")
    (temp / "windows.h").write_text("#pragma once\n")
    plugin = (temp / "src" / "plugin.cpp").read_text(encoding="utf-8")
    start = plugin.index("        const bool tide_source =")
    end = plugin.index("        // A card can start later in this tick", start)
    (temp / "src" / "tide_frame.inc").write_text(plugin[start:end], encoding="utf-8")
    menu_header = here.parent / "menu" / "tidefm_now_card.hpp"
    if menu_header.is_file() and not (temp / "src" / menu_header.name).exists():
        shutil.copy2(menu_header, temp / "src" / menu_header.name)
    out = temp / "test"
    subprocess.run([os.getenv("CXX", "g++"), "-std=c++20", "-I", str(temp),
                    "-I", str(temp / "src"), str(here / "hud_test.cpp"), "-o", str(out)], check=True)
    subprocess.run([str(out)], check=True)
