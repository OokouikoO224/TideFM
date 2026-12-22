"""Apply the Tide FM presentation layer to a fresh GTA6 Custom Radio v2.0.1 source tree.
Usage: python apply.py path/to/source
SPDX-License-Identifier: GPL-3.0-or-later
"""
import hashlib
import json
from pathlib import Path
import re
import sys

BASE = Path(__file__).resolve().parent
HASH = {
    "src/menu_native_input.inc":"af6240dcbff1e568995bee6ee9b84c39751a524a195e0f18cec70a1be9980206",
    "src/menu_pause_row.hpp":"d479c02575c93aff045819a07aa1360f42f1459a4f898ac0cec80c29392321aa",
    "src/menu_shared_pause.hpp":"90ab7b376582c526ffc16a6a4c5c75668cea8a9f705d17103e42cf95e02f393a",
    "src/menu_native.hpp":"bd62a1292629c2fe25217cdcb4a432fc543d02ea7b44e1cfa1280cec1215b796",
    "src/menu_native.inc":"071fce4bc39fecd14535c033f25ea8ace4fc2a76fd35d469d093786f0afb07ee",
    "src/plugin.cpp":"909e182ff1ccbee97e8bb13b87234dd873b804333335097a5ca92ead5fbfca86",
    "src/menu_pause_row.cpp":"a8a381efddd97c2814e65fa5406afb872df456e946a6f79af75d864a1e715be9",
    "src/menu_vise_pause.hpp":"3222880365930566bdac66f28080b913df868ded1deb358cb8d3de012043bc5a",
    "third_party/radio-native/src/native_screen.rs":"5d55b9ace63b9207913f63e240983f366d06a8657a60b484f5293f39b44a8f42",
    "third_party/radio-native/src/pause_entries.rs":"e1307e4fca93559b2c200c8a92ebd4c95db74bd52bb8ec0dc8bde6e96672bd2f",
    "src/menu_catalog.inc":"9865282e9fbf365c4d726ef84a80e2efc423ca1e1056a6e4e1b50ff28250b514"
}

def read(f):
    return (BASE/f).read_text('utf-8')

def table(name):
    for line in read(name).splitlines():
        if line.strip():
            yield line.split('\t')

def compile_dictionary(catalog):
    fields={key:(title,help) for key,title,help in table('fields.tsv')}
    words=dict(table('actions.tsv'))
    keys={
        'toggle':'切换自电台','pause':'播放 / 暂停','next_track':'下一首','prev_track':'上一首',
        'vol_up':'增大音量','vol_down':'减小音量','shuffle':'切换随机播放','repeat':'重复播放',
        'scrub_fwd':'快进','scrub_back':'快退','next_source':'下一个音源','prev_source':'上一个音源',
        'source':'下一个音源','hold_next_source':'长按切换到下一个音源','hold_prev_source':'长按切换到上一个音源',
        'hold_repeat':'长按重复播放'
    }
    cpp=lambda s:json.dumps(s,ensure_ascii=False)
    out=['inline const std::unordered_map<View,FieldText> fieldText{']
    active=set()
    for line in catalog.splitlines():
        if 'Tier::ini' in line or not line.startswith('{"'):continue
        strings=[json.loads(m) for m in re.findall(r'"(?:\\.|[^"\\])*"',line)]
        hide='Tier::' not in line
        if hide:continue
        key,orig=strings[:2]
        desc=strings[6];note=strings[7] if len(strings)>7 else ''
        active.add(key)
        if key.startswith(('key_', 'pad_')):
            wheel=key.startswith('pad_wheel_')
            k=key.removeprefix('pad_wheel_') if wheel else key.split('_',1)[1]
            name=keys[k]
            if wheel and k=='pause':name="长按播放 / 暂停"
            tip="打开轮盘后使用此按键，无需同时绑定打开轮盘的键。" if wheel else '选择此项可更改或取消绑定。'
            if k.startswith("scrub_"):tip="打开轮盘或音响界面后长按，直播流不支持跳转。"
            fields[key]=(name,tip)
        title,help=fields[key]
        words.setdefault(orig,title)
        out.append('    {'+cpp(key)+',{'+','.join(cpp(v) for v in (title,help,desc,note))+'}},')
    if len(active)!=102 or active!=set(fields):raise ValueError('Field index mismatch: '+repr(active^set(fields)))
    out.append('};')
    words.update({'(empty)':'（空）','Play / pause':'播放 / 暂停','Next song':'下一首','Previous song':'上一首','Next source':'下一个音源','Previous source':'上一个音源','Seek forward':'快进','Rewind':'快退','Toggle shuffle':'切换随机播放','Repeat song':'重复播放','Toggle Custom Radio':'切换自电台','Next source (hold)':'长按切换到下一个音源','Previous source (hold)':'长按切换到上一个音源','Repeat song (hold)':'长按重复播放','Play / pause (hold)':'长按播放 / 暂停','Double-tap Right goes to':'双击方向键右切换到'})
    words.update({k.upper():v for k,v in words.items()})
    out.append('inline const std::unordered_map<View,View> words{')
    out.extend('    {'+cpp(k)+','+cpp(v)+'},' for k,v in sorted(words.items()))
    out.append('};')
    return '\n'.join(out)+'\n'

def sub(s,before,after,n=1):
    if s.count(before)!=n:raise ValueError('Unexpected upstream text: '+repr(before))
    return s.replace(before,after)

def split_panel(original):
    # Reuse the pinned upstream row dispatch, detail and list rendering. Keep
    # platform and input ownership code in readable, separately tested files.
    def part(start,stop):
        i=original.index(start)
        return original[i:original.index(stop,i)].rstrip()
    session=sub(read('tidefm_session.hpp'),'    // @DISPATCH@',
                part('    static bool dispatch(', '    bool tick('))
    s=read('tidefm_panel.cpp')
    s=sub(s,'    // @WIDE@',part('    static std::wstring wide(', '    int index('))
    s=sub(s,'    // @SKIN@',read('skin.inc'))
    s=sub(s,'    // @DETAIL@',part('    int index(', '    void send('))
    s=sub(s,'        // @REFRESH@',part('        if(full!=large || changed){','        RECT rc{};GetClientRect(game'))
    s=sub(s,'        // @CONTROLS@',part('        auto add=[&]', '        add(launch,')+'\n'+read('controls.inc'))
    s=sub(s,'WPARAM(GetStockObject(DEFAULT_GUI_FONT))','WPARAM(regular)')
    s=sub(s,'                SendMessageW(tabs,CB_SETCURSEL,t,0);',
          '                if(!SendMessageW(tabs,CB_GETDROPPEDSTATE,0,0))SendMessageW(tabs,CB_SETCURSEL,t,0);')
    s=sub(s,'                const bool child=', '                EnableWindow(tabs,!editing);\n                const bool child=')
    s=sub(s,'                std::string name(menu::stock::tabs[t].title);', '''                EnableWindow(GetDlgItem(panel,language),!editing);
                std::string name(menu::stock::tabs[t].title);''')
    s=sub(s,'        SetWindowTextW(description,wide(row.section+"\\n"+row.help).c_str());',r'''        auto help=wide(row.section+"\n"+row.help);
        std::wstring lines;
        for(wchar_t c:help){if(c==L'\n')lines+=L'\r';if(c!=L'\r')lines+=c;}
        SetWindowTextW(description,lines.c_str());''')
    s=sub(s,'            if(full){','''            if(full){
                if(changed)for(auto& item:view)fm::tidefm::localize(item,false,uiZh);''')
    s=sub(s,'row.current?"   On":"   Off"','row.current?(uiZh?"   ·  开":"   ·  On"):(uiZh?"   ·  关":"   ·  Off")')
    s=sub(s,'text.find(": ")==std::string::npos','text.find("  ·  ")==std::string::npos && text.find(": ")==std::string::npos')
    s=sub(s,'"   (locked)"','(uiZh?"   ·  未启用":"   ·  Locked")')
    return {'src/tidefm_session.hpp':session,'src/tidefm_panel.cpp':s,
            'src/tidefm_snapshot.hpp':read('tidefm_snapshot.hpp'),
            'src/menu_shared_pause.hpp':read('tidefm_host.hpp')}

def language_row(s):
    s='#include "tidefm_language.hpp"\n'+s
    s=sub(s,'void NativePane::refresh(){','''void NativePane::change_language(){
    // All modifications run on the script thread, never from a window callback.
    if(!active() || typing() || !recording().empty())return;
    languageTemporary=!fm::tidefm::toggle_language();
    refresh();
}
void NativePane::refresh(){''')
    s=sub(s,'        if(t==sources_tab){','''        // One stable action in the same position for both renderers and both languages.
        if(t==0){
            const bool zh=fm::tidefm::chinese();
            std::string info=zh?"选择后切换为英文，设置菜单与播放卡片同步更新。":
                "Select to switch to Simplified Chinese. This changes the settings menu and playback card.";
            if(languageTemporary)info+=zh?"\\n\\n无法保存语言，本次游戏内有效。":
                "\\n\\nCould not save this preference. It applies to this session only.";
            add(t,"Tide FM","tide.language",std::string("Language / 语言")+(zh?"  →  English":"  →  简体中文"),
                info,NativeRow::action,0,1,true);
        }
        if(t==sources_tab){''')
    return sub(s,'    feedback=id; menu.message.clear();','''    if(id=="tide.language"){change_language();return true;}
    feedback=id; menu.message.clear();''')

def apply(root):
    src={}
    for p,h in HASH.items():
        data=(root/p).read_text('utf-8')
        if hashlib.sha256(data.encode()).hexdigest()!=h:raise ValueError('Unexpected revision: '+p)
        src[p]=data
    updated={
        'src/tidefm_language.hpp':read('tidefm_language.hpp'),
        'src/menu_native.inc':language_row(src['src/menu_native.inc']),
        'src/menu_native.hpp':sub(sub(src['src/menu_native.hpp'],
            '    bool update(uint64_t now);','    void change_language();\n    bool update(uint64_t now);'),
            '    int current_tab=-1;', '    bool languageTemporary=false;\n    int current_tab=-1;'),
        'src/tidefm_now_card.hpp':read('tidefm_now_card.hpp'),
        'src/tidefm_zh.hpp':read('tidefm_zh.hpp'),
        'src/tidefm_words.inc':compile_dictionary(src['src/menu_catalog.inc']),
        **split_panel(src['src/menu_shared_pause.hpp']),
    }
    p='src/plugin.cpp'
    updated[p]=sub(sub(src[p], '#include "menu_pause_row.hpp"',
                      '#include "menu_pause_row.hpp"\n#include "tidefm_language.hpp"'),
                   '    CreateDirectoryW(dir.c_str(), nullptr);\n    CreateDirectoryW((dir + L"\\\\music").c_str(), nullptr);',
                   '    CreateDirectoryW(dir.c_str(), nullptr);\n    fm::tidefm::load_language(dir);\n    CreateDirectoryW((dir + L"\\\\music").c_str(), nullptr);')
    updated[p]=sub(updated[p],'native_editor.tick(native && focused && fm::pause_row::active());',
        'native_editor.tick(native && fm::pause_row::editor_focused(focused) && fm::pause_row::active());')
    p='src/menu_pause_row.hpp'
    updated[p]=sub(src[p],'bool active();','bool active();\nbool editor_focused(bool);\nbool f7_open();')
    p='src/menu_native_input.inc'
    updated[p]=sub(src[p],'        sample(p,keys,GetTickCount64());',
        '        if(fm::pause_row::f7_open())keys[VK_F7]=0; // reserved even during rebinding\n        sample(p,keys,GetTickCount64());')
    p='src/menu_pause_row.cpp'
    updated[p]=sub(sub(src[p],'    bool cr_publish(const Wire*,size_t);',
                       '    void cr_tide_language(bool);\n    bool cr_publish(const Wire*,size_t);'),
                   '    for(const auto& r:model.items())','''    auto rendered=model.items();
    const bool zh=fm::tidefm::chinese();
    cr_tide_language(zh);
    if(zh)for(auto& row:rendered)fm::tidefm::localize(row,true,zh);
    for(const auto& r:rendered)''')
    updated[p]=sub(updated[p],'if(shared){companion.refresh=true;', 'if(shared || companion.open){companion.refresh=true;')
    updated[p]=sub(updated[p],'bool active(){return shared ? companion.open : ready && cr_active();}', '''bool f7_open(){return companion.open;}
bool editor_focused(bool game){return companion.open ? companion.foreground() : game;}
bool active(){return companion.open || (!shared && ready && cr_active());}''')
    updated[p]=sub(updated[p],'paused && pause_hud_visible(),focused);','paused && pause_hud_visible(),focused,report.load());',2)
    updated[p]=sub(updated[p],'if(companion.open)companion.tick','if(companion.attempted)companion.tick')
    p='CMakeLists.txt'
    updated[p]=(root/p).read_text('utf-8')+'''
add_executable(tidefm-menu-032 WIN32 src/tidefm_panel.cpp)
target_compile_features(tidefm-menu-032 PRIVATE cxx_std_20)
target_compile_definitions(tidefm-menu-032 PRIVATE WIN32_LEAN_AND_MEAN NOMINMAX _CRT_SECURE_NO_WARNINGS)
target_link_libraries(tidefm-menu-032 PRIVATE user32 gdi32)
set_target_properties(tidefm-menu-032 PROPERTIES MSVC_RUNTIME_LIBRARY "MultiThreaded"
    RUNTIME_OUTPUT_DIRECTORY "${CMAKE_CURRENT_BINARY_DIR}/modules")
if(MSVC)
    target_compile_options(tidefm-menu-032 PRIVATE /W3 /permissive- /utf-8)
endif()
add_dependencies(gta6-custom-radio tidefm-menu-032)
'''
    p='third_party/radio-native/src/native_screen.rs'
    updated[p]=sub(sub(src[p],'fn static_text(hash: u32) -> Option<*const c_char> {','''static TIDE_CHINESE: AtomicBool = AtomicBool::new(true);

#[unsafe(no_mangle)]
pub extern "C" fn cr_tide_language(zh: bool) {
    TIDE_CHINESE.store(zh, Ordering::Relaxed);
}

pub(crate) fn tide_chinese() -> bool {
    TIDE_CHINESE.load(Ordering::Relaxed)
}

fn static_text(hash: u32) -> Option<*const c_char> {'''),
         'Some(c"CUSTOM RADIO SETTINGS".as_ptr())',
         'Some(if tide_chinese() { c"TIDE FM · 潮汐电台" } else { c"Tide FM Settings" }.as_ptr())')
    updated[p]=sub(updated[p],'c"CUSTOM RADIO SETTINGS"','c"TIDE FM · 潮汐电台"')
    p='third_party/radio-native/src/pause_entries.rs'
    updated[p]=sub(src[p],'if text == c"Custom Radio Settings" {',
                    'if text == c"潮汐电台设置" || text == c"Tide FM Settings" {')
    updated[p]=sub(updated[p],'return c"Custom Radio Settings".as_ptr();',
                    'return if crate::native_screen::tide_chinese() { c"潮汐电台设置" } else { c"Tide FM Settings" }.as_ptr();')
    updated[p]=sub(updated[p],'assert_eq!(Hosted::caption(c"Custom Radio Settings", true), Some(Hosted::Radio));','''assert_eq!(Hosted::caption(c"潮汐电台设置", true), Some(Hosted::Radio));
        assert_eq!(Hosted::caption(c"Tide FM Settings", true), Some(Hosted::Radio));
        assert_eq!(Hosted::caption(c"Custom Radio Settings", true), None);''')
    updated[p]=sub(updated[p],'            c"Custom Radio Settings"\n','            c"潮汐电台设置"\n')
    p='src/menu_vise_pause.hpp'
    updated[p]=sub(sub(src[p],'#include <vise.h>','#include <vise.h>\n#include "tidefm_language.hpp"'),
                   'static constexpr char label[]="Custom Radio Settings";',
                   'const char* label=fm::tidefm::chinese()?"潮汐电台设置":"Tide FM Settings";')
    updated[p]=sub(updated[p],'label,sizeof(label)-1','label,static_cast<uint32_t>(std::strlen(label))')
    # Keep the upstream mock host in sync with the translated registration.
    p='tests/vise_pause_api_test.cpp'
    if (root/p).exists():
        updated[p]=sub((root/p).read_text('utf-8'),'label!="Custom Radio Settings"',
                       'label!=(fm::tidefm::chinese()?"潮汐电台设置":"Tide FM Settings")')
        updated[p]=sub(updated[p],'    PausePage secondary;',
                       '    fm::tidefm::language_zh=false; // exercise English after Chinese registration\n    PausePage secondary;')
    p='tests/menu_native_checks.inc'
    if (root/p).exists():
        updated[p]=sub((root/p).read_text('utf-8'),'size_t(expected+4)','size_t(expected+5)',2)
        updated[p]=sub(updated[p],'first_sections.front()=="VOLUME"', 'first_sections.front()=="TIDE FM"')
    for p,data in updated.items():
        (root/p).write_bytes(data.encode())
    print('Tide FM: bilingual F7 and native menus, 102 settings, language selector and metadata header.')

if __name__=='__main__':
    apply(Path(sys.argv[1]))
