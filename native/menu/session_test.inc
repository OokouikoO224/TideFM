// SPDX-License-Identifier: GPL-3.0-or-later
#include <tidefm_session.hpp>
static void test_session(){
    using namespace fm;
    using Session=pause_row::MenuSession;
    using Row=menu::NativeRow;
    auto ch=std::make_unique<pause_row::Channel>();
    auto& c=*ch;
    Session s;
    menu::NativePane pane;
    menu::Actions a;
    a.load=[](auto& fields){fields["station_name"]="Old FM";fields["volume"]="70";return true;};
    a.save=[](auto&,auto&,auto&)->std::string{assert(false && "uncommitted settings must not be saved");return {};};
    pause_row::F7Press key;
    assert(!key.sample(false) && key.sample(true));
    for(int tick=0;tick<1000;++tick)assert(!key.sample(true));
    assert(!key.sample(false) && key.sample(true));
    unsigned clock=100,grants=0;
    auto serve=[&](bool fg=true){s.serve(c,pane,a,++clock,fg,[&]{assert(!c.expanded);++grants;});};
    auto request=[&](auto action,unsigned i=0,unsigned token=0){
        c.pending={action,i,token,c.revision};
        serve(action!=Session::launch);
    };
    auto select=[&](std::string id){
        for(unsigned i=0;i<pane.items().size();++i)if(pane.items()[i].id==id){
            request(Session::select,i,pane.items()[i].token);return;
        }
        assert(false && "missing setting");
    };
    auto launch=[&]{
        auto before=grants;request(Session::launch);assert(grants==before+1);
        assert(s.open && c.expanded && pane.active() && c.current==0);
    };
    auto close=[&]{
        c.pending={Session::tab,2,0,c.revision-1}; // close takes precedence even on a stale frame
        c.dismiss=true;
        {pause_row::Channel::Access lock(c);serve();assert(c.dismiss && s.open);}
        serve(false);
        assert(!c.dismiss && !s.open && !c.expanded && !pane.active());
        assert(pane.items().empty() && c.pending.action==Session::none);
    };
    launch();
    assert(pane.items().front().section=="TIDE FM");
    std::vector<Row> view;
    tidefm::Playing song;
    for(bool zh:{true,false}){
        if(c.zh!=zh)request(Session::language);
        assert(c.zh==zh);
        for(unsigned step=0;step<Session::tabCount;++step){
            auto t=Session::cycle(c.current,false);
            c.pending={Session::tab,t,0,c.revision-1};
            serve();
            assert(c.current==t && c.expanded && c.snapshot.unpack(view,song));
            assert(!view.empty() && view.size()==pane.items().size());
            auto name=menu::upper(std::string(menu::stock::tabs[t].title));
            bool child=(view.back().flags&Row::child)!=0;
            unsigned visible=0;
            for(auto& row:view){
                tidefm::localize(row,false,zh);
                if(row.tab==name && bool(row.flags&Row::child)==child){
                    assert(!row.label.empty());++visible;
                }
            }
            assert(visible>0);
            assert(Session::cycle(t,true)==step);
        }
    }
    assert(c.current==0);
    c.pending={Session::tab,1,0,c.revision};serve(false);
    assert(c.current==0); // while a different application owns the keyboard
    c.pending={Session::language,0,0,c.revision-1};serve();
    assert(!c.zh);
    request(Session::tab,999);assert(c.current==0);
    close();
    launch();request(Session::tab,1);select("files.open");
    assert(pane.items().back().flags&Row::child);close();
    launch();request(Session::tab,4);select("station_name");
    assert(pane.typing() && pane.input("Discard"));
    c.pending={Session::tab,0,0,c.revision-1};serve();
    assert(pane.typing() && s.category==4);close();
    launch();request(Session::tab,5);select("key_pause");select("record");
    request(Session::tab,0);
    assert(pane.recording()=="key" && s.category==5);close();
    launch();assert(!pane.typing() && pane.recording().empty());close();
    std::cout<<"PASS: F7 hold/release, foreground grants, 7 populated tabs x 2 languages, foreground gate, stale commands, close while busy/in subpage/typing/recording, reopen\n";
}
