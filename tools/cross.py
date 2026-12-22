"""Optional local LLVM cross-link recipe for Windows x64.

Run build.py --sources first. Use a disposable directory build/cross with
these separately installed dependencies: llvm/usr (LLVM 19 Debian install
layout), winsdk/{crt,sdk} (xwin-style layout with case-correct include
aliases), tmp/VISE-*/sdk/include (include core/include/vise too), and
tmp/rustbuild (run cargo build --locked --release --target x86_64-pc-windows-msvc
on the patched radio-native crate with RUSTFLAGS="-C target-feature=+crt-static"
and --target-dir pointing to tmp/rustbuild). Clear objects on a toolchain
change. The file gta6-custom-radio.asi lands in build/cross.
"""
import os,sys,subprocess as sp,concurrent.futures as cf,shlex
from pathlib import Path as P
from hashlib import sha256
import re
root=P(__file__).resolve().parents[1]/'build/cross'
os.chdir(root)
env=os.environ.copy()
llvm=root/'llvm/usr/lib/llvm-19/bin'
env['PATH']=str(llvm)+':'+env['PATH']
env['LD_LIBRARY_PATH']=str(root/'llvm/usr/lib/x86_64-linux-gnu')
sdk=root/'winsdk/sdk'
crt=root/'winsdk/crt'
vise=next((root/'tmp').glob('VISE-*'))/'sdk/include'
obj=root/'objects';obj.mkdir(exist_ok=True)
src=root.parent/'custom-radio'
cm=(src/'CMakeLists.txt').read_text()
sources=re.search(r'add_library\(gta6-custom-radio MODULE ([^)]*)',cm)[1].split()
sources+=re.search(r'add_library\(radio_pause_reader STATIC ([^)]*)',cm)[1].split()+['src/decoders_impl.c','src/vorbis_impl.c']
inc=['-I'+str(vise),'-I'+str(src/'third_party/minhook/include')]
for i in [crt/'include',*(sdk/'include'/x for x in ('ucrt','shared','um','winrt','cppwinrt'))]:
 inc+=['-imsvc',str(i)]
flags=['--driver-mode=cl','/clang:-ffile-prefix-map='+str(root)+'=tide','--target=x86_64-pc-windows-msvc','/MT','/O2','/Zc:__cplusplus','/GS','/utf-8','/W1','/DNDEBUG','/D_WIN64','/D_WINDOWS','/DWIN32_LEAN_AND_MEAN','/DNOMINMAX','/D_CRT_SECURE_NO_WARNINGS','-Wno-nonportable-include-path','/Brepro']
def deps(f,seen):
 if f in seen or not f.is_file():return b''
 seen.add(f)
 t=f.read_bytes()
 return t+b''.join(deps((f.parent/i.decode()).resolve(),seen) for i in re.findall(rb'^\s*#\s*include\s+"([^"]+)"',t,re.M))
def compile(f):
 p=src/f
 out=obj/(p.stem+'.obj')
 digest=sha256(deps(p,set())+str(flags).encode()).hexdigest()
 old=obj/(p.stem+'.sha')
 if out.exists() and old.exists() and old.read_text()==digest:return True
 cmd=['clang']+flags+inc+(['/std:c++20','/EHsc','/bigobj'] if f.endswith('.cpp') else [])+['/c',f,'/Fo'+str(out)]
 run=sp.run(cmd,env=env,cwd=src,stdout=sp.PIPE,stderr=sp.STDOUT)
 (obj/(p.stem+'.log')).write_bytes(run.stdout)
 if run.returncode:
  print('FAIL',f,'\n',run.stdout.decode(errors='ignore')[:450],flush=True)
  return False
 print('OK',f,flush=True)
 old.write_text(digest)
 return True
if __name__=='__main__':
 if len(sys.argv)>1:sources=[s for s in sources if P(s).stem in sys.argv[1:]]
 with cf.ThreadPoolExecutor(5) as pool:
  if not all(list(pool.map(compile,sources+([] if len(sys.argv)>1 else ["src/tidefm_panel.cpp"])))):sys.exit(1)
 if len(sys.argv)>1:sys.exit(0)
 rc=obj/'custom_logo.rc'
 rc.write_text((src/'src/custom_logo.rc.in').read_text().replace('@CMAKE_CURRENT_SOURCE_DIR@',str(src)))
 sp.run(['llvm-rc','/no-preprocess','/FO',str(obj/'logo.res'),str(rc)],env=env,check=True)
 libs=re.search(r'target_link_libraries\(gta6-custom-radio PRIVATE .*?gta6fm_decoders ([^)]*)',cm)[1].split()
 libs+='ws2_32 userenv bcrypt ntdll advapi32 synchronization kernel32 shell32 user32 gdi32 ole32 oleaut32 comdlg32 winspool uuid odbccp32 odbc32'.split()
 cmd=['lld-link','/dll','/machine:x64','/Brepro','/dynamicbase','/nxcompat','/opt:ref','/opt:icf','/incremental:no','/out:gta6-custom-radio.asi']
 cmd+=['/libpath:'+str(d) for d in (crt/'lib/x86_64',sdk/'lib/ucrt/x86_64',sdk/'lib/um/x86_64')]
 cmd+=[str(obj/(P(s).stem+'.obj')) for s in sources]+[str(obj/'logo.res'),str(root/'tmp/rustbuild/x86_64-pc-windows-msvc/release/radio_native.lib')]+[l+'.lib' for l in libs]
 sp.run(cmd,env=env,check=True)
 helper=['lld-link','/subsystem:windows','/machine:x64','/Brepro','/dynamicbase','/nxcompat','/opt:ref','/opt:icf','/incremental:no','/out:tidefm-menu-032.exe']
 helper+=[s for s in cmd if s.startswith('/libpath:')]
 helper+=[str(obj/'tidefm_panel.obj'),'kernel32.lib','user32.lib','gdi32.lib']
 sp.run(helper,env=env,check=True)
