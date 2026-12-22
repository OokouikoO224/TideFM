"""Linux C++20 model test. Pass the patched custom-radio source root, as for the HUD."""
from pathlib import Path
from tempfile import TemporaryDirectory
import os
import re
import subprocess
import sys

here = Path(__file__).resolve().parent
src = Path(sys.argv[1]).resolve() / 'src'
with TemporaryDirectory() as work:
    temp = Path(work)
    # The actual settings pane runs unchanged. Stand-ins cover only the
    # unrelated Windows key identifiers, clock and radio.ini file writer.
    body = (src / 'menu_settings.cpp').read_text(encoding='utf-8')
    keys = sorted(set(re.findall(r'\bVK_\w+', body)) - {'VK_F1', 'VK_F24'})
    (temp / 'windows.h').write_text(
        '#pragma once\n#include <cstring>\n#include <utility>\n'
        'inline unsigned long long GetTickCount64(){return 1000;}\n'
        'enum {VK_F1=112,VK_F24=135,' + ','.join(keys) + '};\n')
    first = body.index('bool replace_file(')
    last = body.index('static bool kept_by_user(', first)
    (temp / 'settings.cpp').write_text(body[:first]+body[last:], encoding='utf-8')
    binary = temp / 'menu-test'
    subprocess.run([os.environ.get('CXX','g++'),'-std=c++20','-I',work,'-I',str(src),
                    str(temp/'settings.cpp'), str(src/'menu_ui.cpp'), str(here/'language_test.cpp'),
                    '-o',str(binary)], check=True)
    subprocess.run([str(binary)], cwd=work, check=True)
    subprocess.run([os.environ.get('CXX','g++'),'-std=c++20','-I',work,'-I',str(src),
                    str(here/'snapshot_test.cpp'),'-o',str(temp/'snapshot-test')], check=True)
    subprocess.run([str(temp/'snapshot-test')], cwd=work, check=True)
