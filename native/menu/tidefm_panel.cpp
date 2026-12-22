// SPDX-License-Identifier: GPL-3.0-or-later
// Private foreground UI for the pause-only fallback. The runner polls input by
// foreground process, so even a focused in-process modal window can leak keys.
#include "tidefm_session.hpp"
#include "tidefm_zh.hpp"
#include <windows.h>
#include <cwchar>

namespace fm::pause_row {
struct Panel : Commands {
    Channel& c;
    HWND game{},panel{},shade{},list{},description{},tabs{};
    std::vector<Row> view;
    bool full=false,editing=false,opening=false,closing=false;
    unsigned rendered=0,current=0;
    F7Press f7;
    ULONGLONG closeAt=0;
    Request queued{};

    // @WIDE@
    // @SKIN@
    // @DETAIL@

    bool ownsFocus() const {
        DWORD pid=0;GetWindowThreadProcessId(GetForegroundWindow(),&pid);
        return pid==GetCurrentProcessId();
    }
    void send(Command action){
        if(closing || c.dismiss || (action!=launch && (!full || !ownsFocus())))return;
        Request req{action,0,0,rendered};
        if(action==launch){
            if(full || opening || (GetForegroundWindow()!=game && !ownsFocus()))return;
            opening=true;
        }else if(action==tab){
            req.index=unsigned(SendMessageW(tabs,CB_GETCURSEL,0,0));
            if(req.index>=tabCount || editing)return;
        }else if(action!=language){
            const int i=index();
            if(i<0 || size_t(i)>=view.size())return;
            req.index=unsigned(i);req.token=view[i].token;
        }
        if(queued.action==none || action==tab)queued=req;
    }
    void dismiss(){
        if(closing)return;
        closing=true;opening=false;closeAt=GetTickCount64();
        queued={};c.dismiss=true;
        SendMessageW(tabs,CB_SHOWDROPDOWN,FALSE,0);
    }
    void hotkey(bool down){
        if(f7.sample(down) && !closing && IsWindowVisible(panel)){
            if(full || opening)dismiss();
            else send(launch);
        }
    }
    void restore(){
        if(ownsFocus() && IsWindow(game) && !IsIconic(game))SetForegroundWindow(game);
        ShowWindow(shade,SW_HIDE);
    }
    static LRESULT CALLBACK shield(HWND h,UINT m,WPARAM w,LPARAM l){
        if(m==WM_MOUSEACTIVATE)return MA_NOACTIVATEANDEAT;
        return DefWindowProcW(h,m,w,l);
    }
    static LRESULT CALLBACK proc(HWND h,UINT m,WPARAM w,LPARAM l){
        auto self=reinterpret_cast<Panel*>(GetWindowLongPtrW(h,GWLP_USERDATA));
        if(!self)return DefWindowProcW(h,m,w,l);
        if(m==WM_DRAWITEM || m==WM_MEASUREITEM || m==WM_ERASEBKGND || m==WM_CTLCOLORSTATIC ||
           m==WM_CTLCOLORLISTBOX || m==WM_CTLCOLOREDIT || m==WM_CTLCOLORBTN)return self->skinEvent(h,m,w,l);
        if(m==WM_MOUSEACTIVATE && !self->full)return MA_NOACTIVATE;
        if(m==WM_CLOSE){self->dismiss();return 0;}
        if(m==WM_COMMAND){
            if(self->closing)return 0;
            if(LOWORD(w)==IDCANCEL){if(self->full && !self->editing)self->send(back);return 0;}
            if(LOWORD(w)==IDOK){if(!self->editing)self->send(self->full?select:launch);return 0;}
            if(HWND(l)==self->list){
                if(HIWORD(w)==LBN_SELCHANGE)self->detail();
                if(HIWORD(w)==LBN_DBLCLK && !self->editing)self->send(select);
            }else if(HWND(l)==self->tabs){
                if(HIWORD(w)==CBN_SELENDOK ||
                   (HIWORD(w)==CBN_SELCHANGE && !SendMessageW(self->tabs,CB_GETDROPPEDSTATE,0,0)))
                    self->send(tab);
            }else if(HIWORD(w)==BN_CLICKED && LOWORD(w)>=launch && LOWORD(w)<=language)
                self->send(Command(LOWORD(w)));
            return 0;
        }
        return DefWindowProcW(h,m,w,l);
    }
    void draw(){
        const int old=index();
        const auto prior=old>=0 && size_t(old)<view.size()?view[old].id:std::string{};
        const auto token=old>=0 && size_t(old)<view.size()?view[old].token:0u;
        bool large,changed,zh;
        unsigned t;
        {
            Channel::Access access(c);
            if(!access.acquired)return;
            if(!closing && queued.action!=none &&
               (c.pending.action==none || (queued.action==tab && c.pending.action==tab))){
                c.pending=std::exchange(queued,Request{});
            }
            large=c.expanded;t=c.current;zh=c.zh;
            if(closing && (large || c.dismiss))return;
            changed=rendered!=c.revision;
            if(large && changed && (t>=tabCount || !c.snapshot.unpack(view,playingCard))){
                c.stop=true;return;
            }
            rendered=c.revision;
        }
        const bool entering=!full && large;
        if(large)opening=false;
        if(full && !large){
            if(!closing){closing=true;closeAt=GetTickCount64();}
            // Do not give the same F7/Enter/click to the game on the way out.
            if(ownsFocus() && (f7.down || (GetTickCount64()-closeAt<350 &&
                ((GetAsyncKeyState(VK_LBUTTON)|GetAsyncKeyState(VK_RETURN)|GetAsyncKeyState(VK_ESCAPE))&0x8000))))return;
            SendMessageW(tabs,CB_SHOWDROPDOWN,FALSE,0);
            restore();view.clear();playingCard={};editing=false;
        }
        if(!large){
            if(changed)opening=false;
            closing=false;
        }
        if(uiZh!=zh)setLanguage(zh);
        if(large && changed)InvalidateRect(header,nullptr,FALSE);
        // @REFRESH@
        current=t;
        RECT rc{};GetClientRect(game,&rc);
        POINT p{};ClientToScreen(game,&p);
        int x=full?(rc.right-678)/2:20,y=full?(rc.bottom-530)/2:rc.bottom-82;
        const int left=p.x+std::max(0,x),top=p.y+std::max(0,y);
        const int width=full?678:224,height=full?530:42;
        RECT before{};GetWindowRect(panel,&before);
        bool move=!IsWindowVisible(panel) || before.left!=left || before.top!=top ||
                  before.right-left!=width || before.bottom-top!=height;
        if(move)SetWindowPos(panel,HWND_TOPMOST,left,top,width,height,SWP_NOACTIVATE|SWP_SHOWWINDOW);
        if(full){
            // Eat clicks in the rest of the game client without capturing the
            // mouse away from the list box or the separate combo popup.
            RECT r{};GetWindowRect(shade,&r);
            if(entering || r.left!=p.x || r.top!=p.y || r.right-r.left!=rc.right || r.bottom-r.top!=rc.bottom)
                SetWindowPos(shade,panel,p.x,p.y,rc.right,rc.bottom,SWP_NOACTIVATE|SWP_SHOWWINDOW);
            if(entering){
                // Do not display an interactive menu over a still-active game.
                if(GetForegroundWindow()==game)SetForegroundWindow(panel);
                if(!ownsFocus()){dismiss();return;}
                SetFocus(list);
            }
        }
    }
    void pump(){
        MSG msg{};
        // A ComboLBox dropdown is a separate top-level window. A panel HWND
        // filter would leave its mouse messages stranded in this thread.
        while(PeekMessageW(&msg,nullptr,0,0,PM_REMOVE)){
            if(msg.message==WM_QUIT){c.stop=true;return;}
            if(msg.message==WM_KEYDOWN || msg.message==WM_KEYUP){
                if(msg.wParam==VK_F7){
                    if(ownsFocus() && (msg.message==WM_KEYUP || !(msg.lParam&(1u<<30))))
                        hotkey(msg.message==WM_KEYDOWN);
                    continue;
                }
                if(closing || editing)continue; // the ASI's draft editor samples physical keys
                if(msg.message==WM_KEYDOWN && full && ownsFocus()){
                    if(msg.wParam==VK_TAB && GetKeyState(VK_CONTROL)<0){
                        if(!(msg.lParam&(1u<<30))){
                            SendMessageW(tabs,CB_SHOWDROPDOWN,FALSE,0);
                            auto at=unsigned(SendMessageW(tabs,CB_GETCURSEL,0,0));
                            SendMessageW(tabs,CB_SETCURSEL,cycle(at<tabCount?at:current,GetKeyState(VK_SHIFT)<0),0);
                            send(tab);SetFocus(list);
                        }
                        continue;
                    }
                    if(msg.hwnd==list && (msg.wParam==VK_RETURN || msg.wParam==VK_LEFT || msg.wParam==VK_RIGHT)){
                        send(msg.wParam==VK_RETURN?select:msg.wParam==VK_LEFT?less:more);continue;
                    }
                }
            }
            const bool child=msg.hwnd==panel || IsChild(panel,msg.hwnd);
            const bool dropdown=SendMessageW(tabs,CB_GETDROPPEDSTATE,0,0)!=0;
            if(!child || dropdown || !IsDialogMessageW(panel,&msg)){TranslateMessage(&msg);DispatchMessageW(&msg);}
        }
    }
    int run(){
        WNDCLASSW wc{};
        wc.hInstance=GetModuleHandleW(nullptr);
        wc.hCursor=LoadCursorW(nullptr,MAKEINTRESOURCEW(32512));
        wc.lpfnWndProc=shield;wc.lpszClassName=L"TideFM_Shade";
        wc.hbrBackground=(HBRUSH)GetStockObject(BLACK_BRUSH);
        if(!RegisterClassW(&wc))return 2;
        shade=CreateWindowExW(WS_EX_TOOLWINDOW|WS_EX_NOACTIVATE|WS_EX_LAYERED|WS_EX_TOPMOST,
                            wc.lpszClassName,L"",WS_POPUP,0,0,0,0,nullptr,nullptr,wc.hInstance,nullptr);
        if(!shade || !SetLayeredWindowAttributes(shade,0,42,LWA_ALPHA))return 3;
        wc.lpfnWndProc=proc;wc.lpszClassName=L"TideFM_F7";
        wc.hbrBackground=GetSysColorBrush(COLOR_BTNFACE);
        if(!RegisterClassW(&wc))return 4;
        panel=CreateWindowExW(WS_EX_TOOLWINDOW|WS_EX_TOPMOST,wc.lpszClassName,L"Tide FM Settings",
            WS_POPUP|WS_BORDER,0,0,224,42,nullptr,nullptr,wc.hInstance,nullptr);
        if(!panel)return 5;
        setupSkin();
        SetWindowLongPtrW(panel,GWLP_USERDATA,LONG_PTR(this));
        // @CONTROLS@
        f7.down=(GetAsyncKeyState(VK_F7)&0x8000)!=0;
        while(!c.stop && IsWindow(panel) && IsWindow(game)){
            DWORD pid=0;GetWindowThreadProcessId(game,&pid);
            if(pid!=c.parent || GetTickCount64()>c.heartbeat.load()+1800)break;
            pump();
            if(c.stop)break;
            HWND front=GetForegroundWindow();
            if(IsIconic(game) || (front!=game && !ownsFocus())){
                if((full || opening) && !closing)dismiss();
                ShowWindow(shade,SW_HIDE);ShowWindow(panel,SW_HIDE);
                // Require a fresh press after Alt+Tab. No keyboard polling
                // belongs to Tide FM while an unrelated app has the foreground.
                f7.down=true;
            }else{
                if(full && front==game && !closing)dismiss();
                hotkey((GetAsyncKeyState(VK_F7)&0x8000)!=0);
                draw();
            }
            MsgWaitForMultipleObjects(0,nullptr,FALSE,full?8:14,QS_ALLINPUT);
        }
        restore();
        DestroyWindow(panel);DestroyWindow(shade);clearSkin();
        return 0;
    }
};
} // namespace fm::pause_row

int WINAPI wWinMain(HINSTANCE,HINSTANCE,LPWSTR cmd,int){
    using namespace fm::pause_row;
    wchar_t* end=nullptr;
    auto value=std::wcstoull(cmd,&end,10);
    if(!value || !end || *end)return 1;
    HANDLE map=reinterpret_cast<HANDLE>(value);
    auto c=static_cast<Channel*>(MapViewOfFile(map,FILE_MAP_ALL_ACCESS,0,0,sizeof(Channel)));
    CloseHandle(map);
    if(!c || c->signature!=Channel::protocol)return 1;
    SetProcessDpiAwarenessContext(DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2);
    Panel panel{ {},*c,reinterpret_cast<HWND>(c->owner) };
    int code=panel.run();
    UnmapViewOfFile(c);
    return code;
}
