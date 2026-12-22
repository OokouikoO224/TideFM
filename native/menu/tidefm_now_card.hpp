// SPDX-License-Identifier: GPL-3.0-or-later
#pragma once
#include "cover_art.hpp"
namespace fm::tidefm {
struct Playing {
    std::string title, artist;
    std::shared_ptr<const fm::CoverImage> art;
    unsigned revision = 0;
};
inline Playing playing;
inline std::mutex playing_mu;
// Never make the game's audio tick wait for the F7 window. The next tick retries.
inline void update_now_playing(const std::string& title, const std::string& artist,
                               const std::shared_ptr<const fm::CoverImage>& image) {
    std::unique_lock lock(playing_mu,std::try_to_lock);
    if(!lock || (playing.title==title && playing.artist==artist && playing.art==image))return;
    playing={title,artist,image,playing.revision+1};
}
inline bool read_card(Playing& dst) {
    std::lock_guard lock(playing_mu);
    if (dst.revision==playing.revision)return false;
    dst=playing;
    return true;
}
} // namespace fm::tidefm
