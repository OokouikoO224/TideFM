// SPDX-License-Identifier: GPL-3.0-or-later
// Run via test.py in a disposable working directory.
#include "menu_native.hpp"
#include <tidefm_zh.hpp>
#include <cassert>
#include <iostream>
#include <set>

#include "session_test.inc"
int main() {
    namespace fs=std::filesystem;
    using namespace fm;
    const auto dir=fs::current_path()/"radio-test";
    assert(fs::create_directory(dir));
    const auto file=dir/"TideFM-language.txt";
    const auto cfg=dir/"radio.ini";
    std::ofstream(cfg)<<"station_name=On\n";
    tidefm::load_language(dir,true);
    assert(tidefm::chinese() && !fs::exists(file));
    menu::NativePane pane;
    menu::Actions a;
    a.load=[](auto& fields){fields["station_name"]="On";return true;};
    pane.open(a);
    pane.tab(0);
    const auto original=pane.items();
    const auto& item=original.front();
    assert(item.id=="tide.language" && item.label.ends_with("English"));
    assert(item.enabled && item.kind==menu::NativeRow::action && item.tab=="PLAYBACK");
    assert(!pane.apply(0,1,item.token+1) && tidefm::chinese());
    assert(pane.apply(0,1,item.token) && !tidefm::chinese());
    assert(pane.items().front().label.ends_with("简体中文"));
    assert(original.size()==pane.items().size());
    std::set<std::string> tabs,english;
    for(size_t i=0;i<original.size();++i){
        auto zh=original[i],en=pane.items()[i];
        tidefm::localize(zh,true,true);
        tidefm::localize(en,true,false);
        tabs.insert(zh.tab);
        english.insert(en.tab);
        assert(zh.id==en.id && zh.token==en.token && zh.kind==en.kind);
        assert(i==0 || en.label==original[i].label);
        if(zh.id=="station_name")assert(en.label.ends_with("On") && zh.label.ends_with("On"));
    }
    assert(tabs.size()==7 && english.size()==7);
    assert(tabs.contains("播放") && english.contains("PLAYBACK"));
    assert(fs::file_size(file)==3);
    tidefm::load_language(dir,true);
    assert(!tidefm::chinese());
    pane.tab(5);
    assert(!pane.apply(0,1,item.token)); // stale event from a different tab
    pane.change_language(); // F7's language button
    assert(tidefm::chinese());
    tidefm::load_language(dir,false);
    assert(tidefm::chinese());
    assert(fs::file_size(file)==6 && fs::file_size(cfg)==16);
    std::string ini;
    std::getline(std::ifstream(cfg),ini);
    assert(ini=="station_name=On");
    std::ofstream(file,std::ios::binary)<<"en\r\n";
    tidefm::load_language(dir,true);
    assert(!tidefm::chinese());
    std::ofstream(file,std::ios::binary)<<"en\ninvalid";
    tidefm::load_language(dir,true);
    assert(tidefm::chinese());
    tidefm::load_language(dir/"missing",true);
    pane.tab(0);
    pane.change_language();
    assert(!tidefm::chinese());
    assert(pane.items().front().help.find("session only")!=std::string::npos);
    pane.close();
    test_session();
    std::cout<<"PASS: native and F7 language switching, 7 tabs, stale events, persistence, fallback, user data preserved\n";
}
