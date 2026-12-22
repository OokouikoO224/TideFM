// SPDX-License-Identifier: GPL-3.0-or-later
#include <tidefm_snapshot.hpp>
#include <cassert>
#include <iostream>

int main(){
    using namespace fm;
    using Row=menu::NativeRow;
    auto wire=std::make_unique<pause_row::Snapshot>();
    std::vector<Row> rows,view;
    tidefm::Playing card,shown;
    assert(!wire->unpack(view,shown));
    assert(wire->pack(rows,card) && wire->unpack(view,shown));
    assert(view.empty() && !shown.art && shown.title.empty());

    auto image=std::make_shared<CoverImage>();
    image->w=108; image->h=54;
    for(int y=0;y<image->h;++y)for(int x=0;x<image->w;++x){
        image->rgba.insert(image->rgba.end(),{uint8_t(x),uint8_t(y),255,113});
    }
    card={"起风了","Singer",image,UINT32_MAX};
    for(unsigned i=0;i<152;++i){
        rows.push_back({"row."+std::to_string(i),"PLAYBACK","电台","Station",
            std::string("a\0b",3),Row::Kind(i%4),int(i),151,i%2==0,UINT32_MAX-i,
            Row::child|Row::typing|Row::exact,-125,3});
    }
    assert(wire->pack(rows,card) && wire->unpack(view,shown));
    assert(rows.size()==view.size());
    for(size_t i=0;i<rows.size();++i){
        const auto& a=rows[i];
        const auto& b=view[i];
        assert(a.id==b.id && a.tab==b.tab && a.section==b.section && a.label==b.label &&
               a.help==b.help && a.kind==b.kind && a.current==b.current && a.maximum==b.maximum &&
               a.enabled==b.enabled && a.token==b.token && a.flags==b.flags &&
               a.minimum==b.minimum && a.step==b.step);
    }
    assert(shown.title==card.title && shown.artist==card.artist && shown.revision==card.revision);
    assert(shown.art && shown.art->w==54 && shown.art->h==27 && shown.art->rgba.size()==54*27*4);
    const auto& pixels=shown.art->rgba;
    assert(pixels[0]==1 && pixels[1]==1 && pixels[2]==255 && pixels[3]==113);
    assert(pixels[pixels.size()-4]==107 && pixels[pixels.size()-3]==53);

    // A bad frame must leave the last usable panel and song intact.
    auto validSize=wire->size;
    for(uint32_t n:{0u,19u,validSize/2,validSize-1,validSize+1,UINT32_MAX}){
        wire->size=n;
        assert(!wire->unpack(view,shown));
        assert(view.size()==rows.size() && shown.title==card.title && shown.art);
    }
    wire->size=validSize;
    for(unsigned offset:{0u,4u,12u,16u,20u}){
        auto saved=wire->bytes[offset+3];
        wire->bytes[offset+3]=255;
        assert(!wire->unpack(view,shown));
        wire->bytes[offset+3]=saved;
    }
    assert(wire->unpack(view,shown));
    rows.front().help.assign(wire->capacity,'x');
    assert(!wire->pack(rows,card) && !wire->unpack(view,shown));
    rows.clear();
    image->w=2; image->h=1;
    image->rgba.resize(8);
    assert(wire->pack(rows,card) && wire->unpack(view,shown));
    assert(shown.art->w==2 && shown.art->h==1 && shown.art->rgba==image->rgba);
    image->rgba.clear();
    assert(wire->pack(rows,card) && wire->unpack(view,shown) && !shown.art);
    image->w=1; image->h=8192;
    image->rgba.resize(8192*4);
    assert(wire->pack(rows,card) && wire->unpack(view,shown));
    assert(shown.art->w==1 && shown.art->h==54);
    card={};
    assert(wire->pack(rows,card) && wire->unpack(view,shown));
    assert(view.empty() && !shown.art && shown.title.empty() && !shown.revision);
    std::cout<<"PASS: F7 row order, tokens, UTF-8, RGBA thumbnails and bounded snapshot decoding\n";
}
