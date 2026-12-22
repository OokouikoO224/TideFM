// Tide FM 0.3.1 • GPL-3.0-or-later
// Presentation only. Never translate actual key names, station IDs or user strings.
#pragma once
#include <string>
#include <string_view>
#include "tidefm_language.hpp"

namespace fm::hud {
inline std::string tide_action(const std::string& original) {
    if(!fm::tidefm::chinese())return original;
    using SV=std::string_view;
    struct Entry { SV key, zh; };
    static constexpr Entry translations[] = {
        {"Play / pause","播放 / 暂停"},{"Repeat song","单曲循环"},
        {"Next song","下一首"},{"Previous song","上一首"},
        {"Seek forward","快进"},{"Seek back","快退"},
        {"Volume up","提高音量"},{"Volume down","降低音量"},
        {"Next source","下一音源"},{"Previous source","上一音源"},
        {"Toggle shuffle","切换随机播放"},{"Toggle Custom Radio","开关自电台"},
        {"CUSTOM RADIO CONTROLS","自电台操作"},{"RADIO CONTROLS","电台操作"}
    };
    constexpr SV marker=" (hold ";
    const SV input=original;
    const auto i=input.find(marker);
    for (const auto& row:translations) {
        if (input==row.key) return std::string(row.zh);
        if (i==SV::npos || !input.ends_with("s)") || input.substr(0,i)!=row.key) continue;
        const auto digits=input.substr(i+marker.size(),input.size()-i-marker.size()-2);
        if (!digits.empty() && digits.find_first_not_of("0123456789.")==SV::npos)
            return std::string(row.zh)+" · 长按 "+std::string(digits)+" 秒";
    }
    return original;
}
} // namespace fm::hud
