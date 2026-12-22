// SPDX-License-Identifier: GPL-3.0-or-later
// No game, VISE, Rust or Win32 required. Compile against an applied source tree.
#include "tidefm_zh.hpp"
#include "tidefm_now_card.hpp"
#include <cassert>
#include <set>
#include <iostream>
struct TestRow {
    std::string id,tab,section,label,help;
    int current=0;
};
int main() {
    using namespace fm::tidefm;
    assert(fieldText.size()==102);
    std::set<std::string> tabs;
    for(const auto* t:{"PLAYBACK","SOURCES","STATIONS","WORLD","APPEARANCE","CONTROLS","ADVANCED"}) {
        assert(word(t)!=t);
        tabs.insert(word(t));
    }
    assert(tabs.size()==7);
    for(auto [id,f]:fieldText) {
        TestRow r{std::string(id),"APPEARANCE","VOLUME","Example",std::string(f.oldHelp)+"\n\n"+std::string(f.oldNote)+"\n\nDefault: On"};
        auto en=r;
        localize(en,true,false);
        assert(en.tab==r.tab && en.label==r.label && en.section==r.section && en.help==r.help && en.id==r.id);
        localize(r,true);
        assert(r.id==id && r.tab=="外观" && r.section=="音量" && r.label==f.title);
        assert(r.help.find(f.help)!=std::string::npos && r.help.find("默认")!=std::string::npos);
    }
    TestRow f{"station_name","APPEARANCE","APPEARANCE","Station name: On","Current: On"};
    localize(f,false);
    assert(f.tab=="APPEARANCE" && f.label=="电台名称  ·  On" && f.help=="当前  ·  On");
    TestRow m{"entry.12","SOURCES","LOCAL FILES","On","3 / 5\n\n试听 🎧.ogg\n\nSelect to manage this song."};
    localize(m,true);
    assert(m.label=="On" && m.section=="本地文件" && m.help.find("试听 🎧.ogg")!=std::string::npos);
    assert(m.help.find("选择后可管理这首歌曲。")!=std::string::npos);
    TestRow choice{"now_playing","APPEARANCE","APPEARANCE","Now Playing: Every song",""};
    localize(choice,true);
    assert(choice.label=="正在播放卡片  ·  每首歌");
    auto p=std::make_shared<fm::CoverImage>();
    Playing card;
    update_now_playing("回声","测试",p);
    assert(read_card(card) && card.title=="回声" && card.artist=="测试" && card.art==p);
    update_now_playing("回声","测试",p);assert(!read_card(card));
    update_now_playing({},{},{});assert(read_card(card) && !card.art && card.title.empty());
    std::cout<<"PASS: 102 bilingual fields, 7 tabs, F7 identity, station name and track preservation, album card revisions\n";
}
