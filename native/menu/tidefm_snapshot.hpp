// SPDX-License-Identifier: GPL-3.0-or-later
#pragma once
#include "menu_native.hpp"
#include "tidefm_now_card.hpp"
#include <algorithm>
#include <cstdint>
#include <cstring>
#include <type_traits>

namespace fm::pause_row {
// The x64 plug-in and its panel share this buffer under an external lock.
// Only fixed-width values, length-prefixed UTF-8 and RGBA pixels cross the boundary.
struct Snapshot {
    static constexpr uint32_t capacity=2u*1024*1024-sizeof(uint32_t);
    uint32_t size=0;
    uint8_t bytes[capacity];

private:
    using Row=menu::NativeRow;
    static constexpr uint32_t format=0x314d4654; // TFM1
    static constexpr uint32_t side=54;
    struct Header {
        uint32_t tag,count,revision,w,h;
    };
    struct Values {
        uint32_t kind,enabled,token,flags;
        int32_t current,maximum,minimum,step;
    };
    static_assert(sizeof(Header)==20 && sizeof(Values)==32);
    static constexpr size_t minRow=sizeof(Values)+5*sizeof(uint32_t);

public:
    bool pack(const std::vector<Row>& rows,const tidefm::Playing& card) {
        size=0;
        if(rows.size()>capacity/minRow)return false;
        size_t pos=0;
        auto put=[&](const void* data,size_t n){
            if(n>capacity-pos)return false;
            if(n)std::memcpy(bytes+pos,data,n);
            pos+=n;
            return true;
        };
        auto text=[&](const std::string& s){
            if(s.size()>capacity)return false;
            const auto n=static_cast<uint32_t>(s.size());
            return put(&n,sizeof(n)) && put(s.data(),n);
        };
        Header header{format,static_cast<uint32_t>(rows.size()),card.revision,0,0};
        const auto& art=card.art;
        if(art && art->w>0 && art->h>0 && art->w<=8192 && art->h<=8192 &&
           art->rgba.size()>=size_t(art->w)*art->h*4){
            const auto span=std::max({side,unsigned(art->w),unsigned(art->h)});
            auto scaled=[span](unsigned n){return std::max(1u,(n*side+span/2)/span);};
            header.w=scaled(art->w);
            header.h=scaled(art->h);
        }
        if(!put(&header,sizeof header) || !text(card.title) || !text(card.artist))return false;
        for(const auto& row:rows){
            const Values values{row.kind,row.enabled,row.token,row.flags,
                                row.current,row.maximum,row.minimum,row.step};
            if(!put(&values,sizeof values) || !text(row.id) || !text(row.tab) ||
               !text(row.section) || !text(row.label) || !text(row.help))return false;
        }
        if(4*header.w*header.h>capacity-pos)return false;
        // Sample pixel centers. The game never sends a full-size album image.
        for(unsigned y=0;y<header.h;++y){
            const auto sy=(2*y+1)*art->h/(2*header.h);
            for(unsigned x=0;x<header.w;++x){
                const auto sx=(2*x+1)*art->w/(2*header.w);
                std::memcpy(bytes+pos,art->rgba.data()+4*(size_t(sy)*art->w+sx),4);
                pos+=4;
            }
        }
        size=static_cast<uint32_t>(pos);
        return true;
    }

    bool unpack(std::vector<Row>& rows,tidefm::Playing& card) const {
        const size_t end=size;
        if(end>capacity || end<sizeof(Header))return false;
        size_t pos=0;
        auto get=[&](void* dst,size_t n){
            if(n>end-pos)return false;
            std::memcpy(dst,bytes+pos,n);
            pos+=n;
            return true;
        };
        auto text=[&](std::string& s){
            uint32_t n;
            if(!get(&n,sizeof n) || n>end-pos)return false;
            s.assign(reinterpret_cast<const char*>(bytes+pos),n);
            pos+=n;
            return true;
        };
        Header header;
        if(!get(&header,sizeof header) || header.tag!=format ||
           header.w>side || header.h>side || (!header.w)!=(!header.h))return false;
        tidefm::Playing song;
        song.revision=header.revision;
        if(!text(song.title) || !text(song.artist) || header.count>(end-pos)/minRow)return false;
        std::vector<Row> decoded(header.count);
        for(auto& row:decoded){
            Values v;
            if(!get(&v,sizeof v) || v.kind>Row::choice || v.enabled>1 ||
               !text(row.id) || !text(row.tab) || !text(row.section) ||
               !text(row.label) || !text(row.help))return false;
            row.kind=static_cast<Row::Kind>(v.kind);
            row.enabled=v.enabled!=0;
            row.token=v.token;
            row.flags=v.flags;
            row.current=v.current;
            row.maximum=v.maximum;
            row.minimum=v.minimum;
            row.step=v.step;
        }
        if(4*header.w*header.h!=end-pos)return false;
        if(header.w){
            auto art=std::make_shared<CoverImage>();
            art->w=static_cast<int>(header.w);
            art->h=static_cast<int>(header.h);
            art->rgba.assign(bytes+pos,bytes+end);
            song.art=std::move(art);
        }
        rows.swap(decoded);
        card=std::move(song);
        return true;
    }
};
static_assert(std::is_trivially_copyable_v<Snapshot> && sizeof(Snapshot)==2u*1024*1024);
} // namespace fm::pause_row
