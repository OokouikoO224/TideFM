// SPDX-License-Identifier: GPL-3.0-or-later
// Translate copies presented to the two renderers. Commands and persisted fields
// stay in their original language. The custom category names must remain unique.
#pragma once
#include "tidefm_language.hpp"
#include <string>
#include <string_view>
#include <unordered_map>
namespace fm::tidefm {
using Text = std::string;
using View = std::string_view;
struct FieldText { View title, help, oldHelp, oldNote; };
#include "tidefm_words.inc"
inline Text word(const Text& s) {
    const auto it=words.find(s);
    return it==words.end()?s:Text(it->second);
}
inline Text label(const Text& s, bool keepValue=false) {
    const auto i=s.find(": ");
    if(i==Text::npos || words.contains(s))return word(s);
    const auto head=s.substr(0,i), value=s.substr(i+2);
    if(!words.contains(head))return s;
    return word(head)+"  ·  "+(keepValue?value:word(value));
}
inline void replace_once(Text& s,View from,View to) {
    if(from.empty())return;
    if(auto at=s.find(from);at!=Text::npos)s.replace(at,from.size(),to);
}
inline Text help_text(const Text& s,bool keepValue) {
    Text out;
    for(size_t i=0;;) {
        const auto end=s.find('\n',i);
        auto line=s.substr(i,end-i);
        if(line.find(" station")!=Text::npos && line.starts_with("Turn each music source on or off"))line="按音源分别管理本地歌曲、链接、直播流、播放列表和应用。";
        if(line.starts_with("Off: it isn't one of Custom's sources."))line="关闭后该音源会从主台移除，重启后也不再单独占用轮盘位置。";
        if(line.starts_with("Each switch turns a music source"))line="切换开关可隐藏或重新启用各音源。独立电台将在重启后更新。";
        if(line.starts_with("A group holds several stations"))line="在轮盘中将多个电台合并为一组，按音源键即可在组内切换。";
        if(line.starts_with("In the menu: New group"))line="新建分组后，在电台页为每个台选择分组，重启游戏应用。";
        if(line.starts_with("By hand: in the stations folder"))line="也可在 stations 目录中新建文件夹及空白 group.ini，移入电台文件夹后重启游戏。";
        if(line.starts_with("Logo: a logo.png"))line="使用分组文件夹中的 logo.png，也可沿用组内首个电台的图标。";
        if(line.starts_with("Each station keeps its own"))line="每个台保留名称、音量和随机播放设置。";
        if(line.starts_with("Needs Multiple stations on"))line="请先启用独立电台。选择此项可打开电台文件夹。";
        if(line.starts_with("Type a name for the new group"))line="输入新分组的名称，在 stations 中创建同名文件夹。";
        if(line.starts_with("Then open each station"))line="前往电台页，为要加入的电台选择此分组并重启游戏。";
        if(line.starts_with("Each folder in it is a station"))line="每个子文件夹对应一个电台，可放入音乐和 logo.png。";
        if(line.starts_with("New folders show up after"))line="开启独立电台后，重启游戏显示新增文件夹。";
        if(line.starts_with("Turn each music source on or off"))line="分别管理本地歌曲、链接、直播流、播放列表和应用。";
        if(line.starts_with("Current setting is ")){
            replace_once(line,"Current setting is ","当前值 ");
            replace_once(line,". Select to enter exact seconds from 0 to 3600.","。选择后可输入 0 到 3600 秒。");
        }
        out+=label(line,keepValue);
        if(end==Text::npos)break;
        out+='\n';i=end+1;
    }
    return out;
}
template<class Row> void localize(Row& r,bool native,bool zh=chinese()) {
    if(!zh)return;
    if(native) r.tab=word(r.tab); // Keep the English matching key in the Win32 view.
    r.section=label(r.section);
    const auto& id=r.id;
    const auto fieldID=id=="st.separate"?"separate_stations":id=="st.custom"?"show_custom":
                       id=="st.tap"?"double_tap_station":id;
    const auto field=fieldText.find(fieldID);
    const bool name=id=="station_name" || id=="st.name" || id=="st.group" ||
                    id=="save" || id=="st.tap" || id=="double_tap_station";
    if(field!=fieldText.end()) {
        const auto& f=field->second;
        auto pos=r.label.find(": ");
        Text localized(f.title);
        if(pos!=Text::npos) {
            auto suffix=r.label.substr(pos+2);
            if(!name || (id=="st.tap" && r.current==0))suffix=word(suffix);
            localized+="  ·  "+suffix;
        }
        r.label=std::move(localized);
        replace_once(r.help,f.oldHelp,f.help);
        if(!f.oldNote.empty()) {
            const Text note="\n\n"+Text(f.oldNote);
            replace_once(r.help,note,{});
        }
    } else if(!id.starts_with("entry.") && !id.starts_with("grp.") && !id.starts_with("src.")) {
        r.label=label(r.label,name);
        if(r.label.starts_with("Return to "))r.label="返回 "+r.label.substr(10);
    } else if(id.starts_with("src.") && r.label=="Local Music" && r.help=="Your music folder.") {
        r.label="本地音乐";
    }
    r.help=help_text(r.help,name);
}
} // namespace fm::tidefm
