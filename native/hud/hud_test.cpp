// Offline C++20 geometry tests using the actual patched overlay/layout headers.
// No game files, rendering APIs or audio drivers are used.
#include "radio_hud.hpp"
#include <cassert>
#include <iostream>
using namespace fm;

static void run(float w, float h) {
    const bool zh=tidefm::chinese();
    auto measure=[h](hud::Face f,const std::string& text) {
        const float em=h*(f==hud::button?.020f:f==hud::body?.023f:.027f);
        float advance=0;
        for(unsigned char ch:text)
            if((ch&0xc0)!=0x80) advance+=ch<128?.56f:1.f;
        return hud::Size{em*advance,em};
    };
    OverlayState s;
    s.np_station="海风 FM";
    s.np_title="Summer · 听海";
    s.np_artist="A-Lin";
    s.np_show_art=true;
    s.controls_title="CUSTOM RADIO CONTROLS";
    s.controls={{"Play / pause","PAUSE",""},{"Next song","END","D-pad Up"},
                {"Previous song","HOME","D-pad Down"},{"Next source (hold 1.5s)","","Square"}};
    auto present=[&](bool wheel) {
        auto c=hud::layout(s,w,h,wheel,true,measure);
        for(auto& card:{c.controls,c.track}) {
            assert(card.x>=0 && card.y>=0 && card.x+card.w<=w+1 && card.y+card.h<=h+1);
            for(const auto& l:card.labels) {
                assert(l.x>=0 && l.x+l.width<=card.w+1 && l.y>=0 && l.y+l.height<=card.h+1);
                assert((l.text.empty() || (l.text[0]&0xc0)!=0x80));
            }
        }
        if(wheel) {
            assert(c.controls.labels[0].text==(zh?"自电台操作":"CUSTOM RADIO CONTROLS"));
            assert(c.controls.labels[1].text==(zh?"播放 / 暂停":"PLAY / PAUSE"));
            assert(c.controls.labels[2].text==(zh?"下一首":"NEXT SONG"));
            assert(c.controls.glyphs[0].key=="Pause");
            assert(!hud::Bounds(c.controls.x,c.controls.y,c.controls.w,c.controls.h)
                   .intersects(c.track.x,c.track.y,c.track.w,c.track.h));
        }
        return c.track;
    };
    auto loading=present(true);
    assert(!loading.art && loading.art_w>0 && loading.boxes.size()>=10);
    assert(loading.labels.size()==3);
    assert(loading.labels[0].text.find(zh?"正在播放":"NOW PLAYING")!=std::string::npos);
    assert(loading.labels[0].text.find(s.np_station)!=std::string::npos);
    assert(loading.labels[1].text==s.np_title && loading.labels[2].text==s.np_artist);
    auto image=std::make_shared<CoverImage>();
    image->w=300; image->h=150;
    s.np_cover=image;
    auto loaded=present(true);
    assert(loaded.art==image.get() && loaded.art_h==loaded.art_w);
    assert(loaded.w==loading.w && loaded.h==loading.h && loaded.y==loading.y);
    assert(loaded.art_x+loaded.art_w<loaded.labels[1].x);
    s.np_paused=true;
    s.np_artist.clear();
    auto paused=present(false);
    assert(paused.labels[0].text.find(zh?"已暂停":"PAUSED")!=std::string::npos);
    assert(paused.labels[2].text==(zh?"未知歌手":"Unknown artist"));
    s.np_show_art=false;
    s.np_cover.reset();
    auto text_only=present(false);
    assert(!text_only.art_w && !text_only.art);
    s.np_title.clear();
    for(int i=0;i<70;++i)s.np_title+="海";
    const auto long_name=present(true).labels[1].text;
    assert(long_name.ends_with("...") && long_name.size()%3==0);
    assert(s.np_title.size()==70*3);
    s.np_station.clear();
    s.np_artist="Artist";
    auto other=present(false);
    assert(other.labels[2].text=="ARTIST");
    assert(s.np_artist=="Artist" && s.controls[2].action=="Previous song");
    assert(hud::layout(s,w,h,false,false,measure).track.labels.empty());
}
// Compile the exact per-frame block the overlay injected into plugin.cpp
// against real engine data types, with off-screen substitutes for the game clock
// and cover worker. Include the menu's own state bridge when installed.
#if __has_include("tidefm_now_card.hpp")
#include "tidefm_now_card.hpp"
#endif
namespace fixture {
struct ExtraStation {
    std::wstring logo;
    std::string name;
    std::vector<ExtraStation> members;
};
struct FakeCover {
    std::wstring last;
    std::shared_ptr<CoverImage> pic;
    auto tick(const std::string&,const std::wstring&,const std::shared_ptr<const std::vector<uint8_t>>&,
              const std::string&,const std::wstring& fallback) {
        last=fallback;return pic;
    }
};
struct Options {
    std::string station_name="Tide FM";
    int now_playing=2;
    float now_playing_seconds=6, now_playing_x=.0165f, now_playing_y=.695f;
    bool cover_art=true;
};
void check() {
    FakeCover g_cover;
    Options g_cfg;
    struct { bool visible=true; } session;
    std::wstring g_logo_file, g_dir=L"Radio";
    std::vector<ExtraStation> g_extras{{L"extra.png","My other station",{}}};
    int g_cur_x=-1;
    bool g_custom_live=true, g_custom_here=false, g_user_paused=false, speaker=false;
    auto x_here=[&]{return g_cur_x>=0;};
    auto our_live=[&]{return g_custom_live||x_here();};
    auto np_cut=[](std::string s){return s;};
    auto narrow=[](std::wstring w){return std::string(w.begin(),w.end());};
    auto group_member=[](int){return -1;};
    auto GetTickCount64=[] { return 79ull; };
    NowPlaying np;np.title="海岸试音";np.artist="Radio Demo";np.file=L"test.mp3";
    auto frame=[&]{
        OverlayState o;
#include "tide_frame.inc"
        return o;
    };
    auto initial=frame();
    assert(initial.np_ms==79 && initial.np_artist==np.artist && initial.np_title==np.title);
    assert(g_cover.last==LR"(Radio\TideFM-station.png)");
    g_cover.pic=std::make_shared<CoverImage>();
    auto loaded=frame();
    assert(loaded.np_cover==g_cover.pic);
#if __has_include("tidefm_now_card.hpp")
    fm::tidefm::Playing data;
    assert(fm::tidefm::read_card(data));
    assert(data.title==np.title && data.artist==np.artist && data.art==loaded.np_cover);
    frame();
    assert(!fm::tidefm::read_card(data));
#endif
    g_cfg.now_playing=0;
    assert(!frame().np_ms);
    g_custom_live=false;
    assert(!frame().np_cover);
#if __has_include("tidefm_now_card.hpp")
    assert(fm::tidefm::read_card(data));
    assert(data.title.empty() && data.artist.empty() && !data.art);
    std::cout<<"F7 metadata bridge PASS (song, cover, no duplicate, station change)\n";
#endif
    g_cfg.now_playing=2;
    g_cur_x=0;
    assert(frame().np_station==g_extras[0].name && g_cover.last==g_extras[0].logo);
    g_cfg.cover_art=false;
    assert(!frame().np_cover);
    std::cout<<"HUD metadata, switch, hold and fallback PASS\n";
}
}
int main() {
    fixture::check();
    assert(hud::tide_action("Next source (hold 1.5s)")=="下一音源 · 长按 1.5 秒");
    assert(hud::tide_action("Custom artist")=="Custom artist");
    for(auto wh : {std::pair{1280,720}, {1920,1080}, {2560,1440}, {3440,1440}, {3840,2160}}) {
        tidefm::language_zh=true;
        run(float(wh.first),float(wh.second));
        tidefm::language_zh=false;
        assert(hud::tide_action("Next source (hold 1.5s)")=="Next source (hold 1.5s)");
        run(float(wh.first),float(wh.second));
        std::cout<<"HUD layout zh-CN + en PASS "<<wh.first<<" x "<<wh.second<<'\n';
    }
}
