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
    "src/menu_shared_pause.hpp":"90ab7b376582c526ffc16a6a4c5c75668cea8a9f705d17103e42cf95e02f393a",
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

def shared(s):
    s=sub(s,'#include "menu_native.hpp"','#include "menu_native.hpp"\n#include "tidefm_zh.hpp"\n#include "tidefm_now_card.hpp"')
    s=sub(s,'    int index(){',read('skin.inc')+'    int index(){')
    s=sub(s,'        if(self && m==WM_CLOSE){','''        if(self && (m==WM_DRAWITEM || m==WM_MEASUREITEM || m==WM_ERASEBKGND || m==WM_CTLCOLORSTATIC ||
            m==WM_CTLCOLORLISTBOX || m==WM_CTLCOLOREDIT || m==WM_CTLCOLORBTN))return self->skinEvent(h,m,w,l);
        if(self && m==WM_CLOSE){''')
    s=sub(s,'        SetWindowTextW(description,wide(row.section+"\\n"+row.help).c_str());',r'''        auto help=wide(row.section+"\n"+row.help);
        std::wstring lines;
        for(wchar_t c:help){if(c==L'\n')lines+=L'\r';if(c!=L'\r')lines+=c;}
        SetWindowTextW(description,lines.c_str());''')
    s=sub(s,'        const bool entering=!full && large;','''        if(large && fm::tidefm::read_card(playingCard))InvalidateRect(header,nullptr,FALSE);
        const bool entering=!full && large;''')
    s=sub(s,'            if(full){','''            if(full){
                if(changed)for(auto& item:view)fm::tidefm::localize(item,false);''')
    s=sub(s,'row.current?"   On":"   Off"','row.current?"   ·  开":"   ·  关"')
    s=sub(s,'text.find(": ")==std::string::npos','text.find("  ·  ")==std::string::npos && text.find(": ")==std::string::npos')
    s=sub(s,'"   (locked)"','"   ·  未启用"')
    s=sub(s,'(rc.right-640)/2','(rc.right-678)/2')
    s=sub(s,'(rc.bottom-448)/2','(rc.bottom-530)/2')
    s=sub(s,'full?640:224,height=full?448:42','full?678:224,height=full?530:42')
    s=sub(s,'L"Custom Radio Settings"','L"Tide FM · 潮汐电台"')
    s=sub(s,'        SetWindowLongPtrW(panel','        setupSkin();\n        SetWindowLongPtrW(panel')
    s=sub(s,'WPARAM(GetStockObject(DEFAULT_GUI_FONT))','WPARAM(regular)')
    s=s[:s.index('        add(launch,')]+read('controls.inc')+s[s.index('        while(!stopping'):]
    s=sub(s,'        DestroyWindow(panel);','        DestroyWindow(panel);clearSkin();')
    return s

def apply(root):
    src={}
    for p,h in HASH.items():
        data=(root/p).read_text('utf-8')
        if hashlib.sha256(data.encode()).hexdigest()!=h:raise ValueError('Unexpected revision: '+p)
        src[p]=data
    updated={
        'src/tidefm_now_card.hpp':read('tidefm_now_card.hpp'),
        'src/tidefm_zh.hpp':read('tidefm_zh.hpp'),
        'src/tidefm_words.inc':compile_dictionary(src['src/menu_catalog.inc']),
        'src/menu_shared_pause.hpp':shared(src['src/menu_shared_pause.hpp']),
    }
    p='src/menu_pause_row.cpp'
    updated[p]=sub(src[p],'    for(const auto& r:model.items())','''    auto rendered=model.items();
    for(auto& row:rendered)fm::tidefm::localize(row,true);
    for(const auto& r:rendered)''')
    p='third_party/radio-native/src/native_screen.rs'
    updated[p]=sub(src[p],'c"CUSTOM RADIO SETTINGS"','c"TIDE FM · 潮汐电台"',2)
    p='third_party/radio-native/src/pause_entries.rs'
    updated[p]=sub(src[p],'c"Custom Radio Settings"','c"潮汐电台设置"',4)
    p='src/menu_vise_pause.hpp'
    updated[p]=sub(src[p],'label[]="Custom Radio Settings"','label[]="潮汐电台设置"')
    # Keep the upstream mock host in sync with the translated registration.
    p='tests/vise_pause_api_test.cpp'
    if (root/p).exists():
        updated[p]=sub((root/p).read_text('utf-8'),'label!="Custom Radio Settings"','label!="潮汐电台设置"')
    for p,data in updated.items():
        (root/p).write_bytes(data.encode())
    print('Tide FM: applied F7 skin, metadata header, native captions and 102 Chinese settings.')

if __name__=='__main__':
    apply(Path(sys.argv[1]))
