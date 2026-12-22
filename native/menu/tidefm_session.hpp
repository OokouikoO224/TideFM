// SPDX-License-Identifier: GPL-3.0-or-later
#pragma once
#include "menu_native.hpp"
#include "tidefm_snapshot.hpp"
#include "tidefm_language.hpp"
#include <algorithm>
#include <atomic>
#include <utility>

namespace fm::pause_row {
struct F7Press {
    bool down=false;
    bool sample(bool pressed){
        const bool rising=pressed && !down;
        down=pressed;
        return rising;
    }
};

struct Commands {
    using Row=menu::NativeRow;
    // Leave IDOK and IDCANCEL for the dialog manager.
    enum Command : unsigned { none, launch=100, tab, select, less, more, reset, all, back, language };
    struct Request {
        Command action=none;
        unsigned index=0,token=0,revision=0;
    };
    static constexpr unsigned tabCount=std::size(menu::stock::tabs);
    static unsigned cycle(unsigned current,bool backwards){
        return (current+(backwards?tabCount-1:1))%tabCount;
    }
};

// One private mapping per pause. Both peers are Windows x64 binaries from this
// build. The game never waits for the window's message loop or a held lock.
struct Channel : Commands {
    static constexpr unsigned protocol=0x54460302;
    unsigned signature=protocol;
    uintptr_t owner=0;
    unsigned parent=0;
    std::atomic<uint64_t> heartbeat{0};
    std::atomic<bool> stop{false},dismiss{false};
    std::atomic_flag busy=ATOMIC_FLAG_INIT;
    struct Access {
        explicit Access(Channel& c):lock(c.busy),acquired(!lock.test_and_set(std::memory_order_acquire)){}
        Access(const Access&)=delete;
        ~Access(){if(acquired)lock.clear(std::memory_order_release);}
        std::atomic_flag& lock;
        const bool acquired;
    };
    // Access only with the lock held. No window handles or pointers to rows
    // cross the process boundary. owner is the game's public HWND.
    bool expanded=false,zh=true;
    unsigned current=0,revision=1;
    Request pending{};
    Snapshot snapshot;
};
static_assert(std::atomic<uint64_t>::is_always_lock_free && std::atomic<bool>::is_always_lock_free);

struct MenuSession : Commands {
    bool open=false,refresh=false;
    unsigned category=0;
    tidefm::Playing card;
    // @DISPATCH@
    void close(menu::NativePane& model){
        if(open)model.close(); // also cancels a capture or an uncommitted draft
        open=false;category=0;card={};refresh=true;
    }
    template<class GrantFocus>
    void serve(Channel& c,menu::NativePane& model,const menu::Actions& actions,
               uint64_t now,bool panelForeground,GrantFocus grant){
        Request req;
        bool dismiss=false;
        {
            Channel::Access access(c);
            if(!access.acquired)return;
            dismiss=c.dismiss.exchange(false);
            req=std::exchange(c.pending,Request{});
            if(req.action!=launch && (!panelForeground || !open))req={};
            if(req.revision!=c.revision && req.action!=tab)req={};
        }
        if(dismiss){
            close(model);
        }else if(!open && req.action==launch){
            model.open(actions);category=0;model.tab(category);open=true;
        }else if(open && req.action==language){
            model.change_language();
        }else if(open && req.action==tab && req.index<tabCount &&
                 !model.typing() && model.recording().empty()){
            category=req.index;model.tab(category);
        }else if(open && req.action>=select && req.action<=back &&
                 !dispatch(model,req) && req.action==back){
            close(model);
        }
        if(open && model.update(now))refresh=true;
        if(open && tidefm::read_card(card))refresh=true;
        if(!refresh && req.action==none)return;
        Channel::Access access(c);
        if(!access.acquired){refresh=true;return;}
        if(open && !c.snapshot.pack(model.items(),card))close(model);
        // Give the child permission only on an actual open, just before
        // the helper can read the new frame, including a deferred publication.
        if(open && !c.expanded)grant();
        c.expanded=open;c.current=category;c.zh=tidefm::chinese();
        ++c.revision;
        refresh=false;
    }
};
} // namespace fm::pause_row
