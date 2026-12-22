#!/usr/bin/env python3
"""Apply the Tide FM HUD to an unpacked GTA6 Custom Radio v2.0.1 source tree.

This edits the source tree passed on the command line. It will reject a missing
or ambiguous anchor before overwriting any files. Build C++ with UTF-8 support.
"""
from pathlib import Path
import sys

LOCAL = Path(__file__).resolve().parent


def apply(tree):
    root = Path(tree).resolve()
    if (root / "VERSION").read_text(encoding="utf-8").strip() != "2.0.1":
        raise SystemExit("Tide FM HUD requires Custom Radio 2.0.1")
    src = root / "src"
    pending = {}

    def replace(name, before, after):
        file = src / name
        body = pending.get(file)
        if body is None:
            body = file.read_text(encoding="utf-8")
        if body.count(before) != 1:
            raise SystemExit(f"Unexpected {name} source near {before[:56]!r}. Use a fresh 2.0.1 source checkout.")
        pending[file] = body.replace(before, after)

    def game(before, after):
        replace("plugin.cpp", before, after)

    def hud(before, after):
        replace("radio_hud.hpp", before, after)

    def renderer(before, after):
        replace("overlay.cpp", before, after)

    # Keep artist-only tags. The title still falls back to the actual filename.
    replace("radio_engine.cpp",
            "s->artist = tags.title.empty() ? std::string() : tags.artist;",
            "s->artist = tags.artist;")
    replace("overlay.hpp", "    std::string np_title, np_artist;",
            """    std::string np_title, np_artist;
    std::string np_station;  // Only set for a live custom source, never a game station.
    bool np_paused = false, np_show_art = false;""")
    game('#include "cover_art.hpp"', '''#include "cover_art.hpp"
#if __has_include("tidefm_now_card.hpp")
#include "tidefm_now_card.hpp"
#endif''')
    game("g_cfg.show_controls || g_cfg.now_playing)) {",
         "g_cfg.show_controls || g_cfg.now_playing || g_cfg.cover_art)) {")
    game("        o.np_hold_s = g_cfg.now_playing_seconds;", """        // While listening, opening the wheel recalls this song without changing
        // the underlying timeout or falsely announcing a new track.
        const bool tide_source = (g_custom_live || x_here() || (speaker && g_custom_here))
                              && (!np.title.empty() || !np.text.empty());
        if (tide_source) {
            o.np_station = g_cur_x >= 0 && g_cur_x < (int)g_extras.size()
                ? g_extras[g_cur_x].name : g_cfg.station_name;
            if (o.np_station.empty()) o.np_station = "Tide FM";
            o.np_paused = g_user_paused;
            o.np_show_art = g_cfg.cover_art;
            if (g_cfg.now_playing && session.visible && (our_live() || speaker)) {
                o.np_ms = GetTickCount64();
                o.np_title = np_cut(np.title.empty() ? np.text : np.title);
                o.np_artist = np_cut(np.artist);
            }
        }
        o.np_hold_s = g_cfg.now_playing_seconds;""")
    game("if (g_cfg.cover_art && (g_custom_live || x_here()) && !np.title.empty()) {",
         "if (g_cfg.cover_art && tide_source) {")
    game('            if (!file.empty()) key = "f:" + narrow(file);', r'''            // The existing worker checks source artwork, folder art and
            // embedded album art before this station fallback. No file I/O on tick.
            if (fallback.empty())
                fallback = g_logo_file.empty() ? g_dir + L"\\TideFM-station.png" : g_logo_file;
            if (!file.empty()) key = "f:" + narrow(file);''')
    game("        // A card can start later in this tick than the wheel sample.", '''#if __has_include("tidefm_now_card.hpp")
        if (tide_source)
            fm::tidefm::update_now_playing(np.title.empty() ? np.text : np.title, np.artist, o.np_cover);
        else
            fm::tidefm::update_now_playing({}, {}, {});
#endif
        // A card can start later in this tick than the wheel sample.''')

    hud('#include "overlay.hpp"', '#include "overlay.hpp"\n#include "tide_hud.hpp"')
    hud("        boxes.push_back({0,0,w,h,.09f,.085f,.145f,.86f,0});",
        """        boxes.push_back({0,0,w,h,.038f,.092f,.118f,.947f,.42f*pad});
        boxes.push_back({0,.55f*pad,line*1.6f,h-1.1f*pad,1.f,.60f,.39f,1.f,line*.75f});""")
    hud("w-2*pad-left,line,1.f,.53f,.71f,.98f,0",
        "w-2*pad-left,line,.45f,.85f,.77f,.81f,line*.5f")
    hud("fit(heading,s.controls_title,column-2*pad)",
        "fit(heading,tide_action(s.controls_title),column-2*pad)")
    hud("fit(body,caption(s.controls[i].action),textLimit,.94f)",
        "fit(body,caption(tide_action(s.controls[i].action)),textLimit,.94f)")
    hud('''        const bool cover=s.np_cover && s.np_cover->w>0 && s.np_cover->h>0;
        const float side=cover?std::floor(std::max(0.f,measure(heading,"NOW PLAYING").h+pad*1.65f+measure(title,"Ag").h+
            (s.np_artist.empty()?0.f:measure(body,"Ag").h+.13f*em)+pad*.8f-2*pad)):0.f;''',
        '''        const bool custom=!s.np_station.empty();
        const bool cover=s.np_cover && s.np_cover->w>0 && s.np_cover->h>0;
        // Reserve the artwork slot while the worker decodes. A vector waveform
        // fills the same space if both the song and the station have no image.
        const bool zh=fm::tidefm::chinese();
        const char* headingNow=zh?"正在播放":"NOW PLAYING";
        const auto headline=custom ? std::string(s.np_paused ? (zh?"已暂停":"PAUSED") : headingNow)+"  /  "+s.np_station : std::string(headingNow);
        const auto performer=custom && s.np_artist.empty() ? std::string(zh?"未知歌手":"Unknown artist") : s.np_artist;
        const float side=(cover || (custom && s.np_show_art))?std::floor(std::max(0.f,measure(heading,"Ag").h+pad*1.65f+measure(title,"Ag").h+
            (performer.empty()?0.f:measure(body,"Ag").h+.13f*em)+pad*.8f-2*pad)):0.f;''')
    hud('''        auto head=fit(heading,"NOW PLAYING",limit);
        auto song=fit(title,caption(s.np_title),limit);
        auto artist=fit(body,caption(s.np_artist),limit,.83f);''',
        '''        auto head=fit(heading,headline,limit,.94f);
        auto song=fit(title,custom ? s.np_title : caption(s.np_title),limit);
        auto artist=fit(body,custom ? performer : caption(performer),limit,.80f);''')
    hud("        n.panel(head,pad,line,shift);",
        """        n.panel(head,pad,line,shift);
        if(side>0.f && !cover){
            n.boxes.push_back({n.art_x,n.art_y,side,side,.085f,.217f,.263f,1.f,side*.09f});
            constexpr float lengths[]={.15f,.31f,.54f,.39f,.22f,.33f,.13f};
            for(int i=0;i<7;++i){
                const float tall=side*lengths[i];
                n.boxes.push_back({n.art_x+side*(.176f+.1f*i),n.art_y+(side-tall)*.5f,
                    .048f*side,tall,1.f,.626f,.431f,1.f,side*.024f});
            }
        }""")

    # User-entered CJK text must be rasterized with a system font. Keep the
    # VISE canvas path for supported hosts, use desktop layers on older ones.
    renderer('CLIP_DEFAULT_PRECIS, ANTIALIASED_QUALITY, DEFAULT_PITCH, L"Segoe UI");\n        HGDIOBJ old_font',
             'CLIP_DEFAULT_PRECIS, ANTIALIASED_QUALITY, DEFAULT_PITCH, L"Microsoft YaHei UI");\n        HGDIOBJ old_font')
    renderer("if (cache.size() >= 6) {", "if (cache.size() >= 40) {")
    renderer('face?face:L"Bahnschrift Condensed");\n                };',
             'L"Microsoft YaHei UI");\n                };')
    renderer("    // Hosts from before the RGBA canvases draw the card without its cover, as before.",
             "    // The Chinese HUD and artwork require raster support. Otherwise use the GDI-backed layer.")
    renderer("        s.np_cover.reset();", "        return false;")
    # A freed CoverImage address can be reused by a different song. Hold the
    # uploaded image while comparing identities so the GPU never shows stale art.
    renderer("            static const void* uploaded=nullptr;",
             "            static std::shared_ptr<const fm::CoverImage> uploaded;")
    renderer("if(canvas_id && uploaded!=img){", "if(canvas_id && uploaded.get()!=img){")
    renderer("(uint32_t)img->w*4))uploaded=img;", "(uint32_t)img->w*4))uploaded=s.np_cover;")
    renderer("if(!canvas_id || uploaded!=img)return;", "if(!canvas_id || uploaded.get()!=img)return;")

    pending[src / "tide_hud.hpp"] = (LOCAL / "tide_hud.hpp").read_text(encoding="utf-8")
    if not (src / "tidefm_language.hpp").exists():
        pending[src / "tidefm_language.hpp"] = (LOCAL.parent / "menu" / "tidefm_language.hpp").read_text(encoding="utf-8")
    for file, body in pending.items():
        file.write_bytes(body.encode("utf-8"))
    print(f"Tide FM HUD: updated {len(pending)} source files")


if __name__ == "__main__":
    if len(sys.argv) != 2:
        raise SystemExit("usage: python native/hud/apply.py UPSTREAM_COPY")
    apply(sys.argv[1])
