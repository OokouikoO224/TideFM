    // Tide FM presentation. All GDI objects and window handles are owned by
    // this UI thread. The game hands over a shared immutable, decoded cover.
    static constexpr COLORREF bg=RGB(11,21,28), shell=RGB(20,37,45), body=RGB(239,245,244);
    static constexpr COLORREF faded=RGB(170,192,198), mint=RGB(119,224,200), coral=RGB(255,159,111);
    HFONT regular{}, heavy{}, small{};
    HBRUSH paper{}, fieldBrush{};
    HWND header{};
    bool uiZh=false;
    void setLanguage(bool zh){
        uiZh=zh;
        auto text=[&](int id,const wchar_t* cn,const wchar_t* en){
            auto wnd=GetDlgItem(panel,id);
            SetWindowTextW(wnd,zh?cn:en);
            InvalidateRect(wnd,nullptr,FALSE);
        };
        SetWindowTextW(panel,zh?L"Tide FM · 潮汐电台":L"Tide FM Settings");
        text(launch,L"TIDE FM    电台设置  ·  F7",L"Tide FM Settings  ·  F7");
        text(language,L"English",L"简体中文");
        text(select,L"选择",L"Select");
        text(reset,L"恢复默认",L"Reset item");
        text(all,L"重置本页",L"Reset tab");
        text(back,L"返回",L"Back");
        SendMessageW(tabs,CB_RESETCONTENT,0,0);
        for(auto& t:menu::stock::tabs){
            const std::string name(t.title);
            SendMessageW(tabs,CB_ADDSTRING,0,LPARAM(wide(zh?fm::tidefm::word(name):name).c_str()));
        }
        InvalidateRect(header,nullptr,FALSE);
    }
    fm::tidefm::Playing playingCard;
    static void solid(HDC dc, RECT r, COLORREF c) {
        SetDCBrushColor(dc,c);FillRect(dc,&r,(HBRUSH)GetStockObject(DC_BRUSH));
    }
    void words(HDC dc,RECT r,const wchar_t* text,COLORREF ink,HFONT font,bool center=false) {
        auto prev=SelectObject(dc,font);
        SetBkMode(dc,TRANSPARENT);SetTextColor(dc,ink);
        DrawTextW(dc,text,-1,&r,DT_NOPREFIX|DT_SINGLELINE|DT_VCENTER|DT_END_ELLIPSIS|(center?DT_CENTER:DT_LEFT));
        SelectObject(dc,prev);
    }
    void paintHeader(HDC dc, RECT r) {
        solid(dc,r,shell);
        solid(dc,{0,0,4,72},coral);
        const auto& song=playingCard;
        const auto& a=song.art;
        if(a && a->w>0 && a->h>0 && a->w<=8192 && a->h<=8192 &&
           a->rgba.size()>=size_t(a->w)*a->h*4) {
            // Scale and composite only the thumbnail, never the full image.
            constexpr int n=54;
            unsigned dib[n*n]{};
            const int side=std::max(a->w,a->h);
            for(int y=0;y<n;y++)for(int x=0;x<n;x++) {
                auto& px=dib[y*n+x];px=0x0b151c;
                const int sy=y*side/n-(side-a->h)/2, sx=x*side/n-(side-a->w)/2;
                if(sx<0 || sy<0 || sx>=a->w || sy>=a->h)continue;
                const auto* p=a->rgba.data()+4*(size_t(sy)*a->w+sx);
                const int alpha=p[3];
                auto blend=[&](int ch,int base){return (p[ch]*alpha+base*(255-alpha)+127)/255;};
                px=(blend(0,11)<<16)|(blend(1,21)<<8)|blend(2,28);
            }
            BITMAPINFO b{};b.bmiHeader={sizeof(BITMAPINFOHEADER),n,-n,1,32,BI_RGB};
            SetDIBitsToDevice(dc,14,9,n,n,0,0,0,n,dib,&b,DIB_RGB_COLORS);
        } else {
            solid(dc,{14,9,68,63},coral);
            constexpr int heights[]={7,13,19,9,5};
            for(int i=0;i<5;i++) solid(dc,{25+7*i,36-heights[i],29+7*i,36+heights[i]},bg);
        }
        words(dc,{82,7,r.right-138,39},song.title.empty()?(uiZh?L"潮汐电台":L"Tide FM"):wide(song.title).c_str(),body,heavy);
        words(dc,{82,39,r.right-138,65},song.artist.empty()?
            (song.title.empty()?(uiZh?L"在电台轮盘中选择你的自电台":L"Choose your station on the radio wheel"):
             (uiZh?L"歌手信息暂缺":L"Unknown artist")):wide(song.artist).c_str(),faded,regular);
        words(dc,{r.right-129,11,r.right-12,39},L"TIDE  FM",mint,heavy,true);
        words(dc,{r.right-129,38,r.right-12,63},uiZh?L"F7  /  电台设置":L"F7  /  Settings",faded,small,true);
    }
    void render(DRAWITEMSTRUCT& d) {
        HDC dc=d.hDC;RECT r=d.rcItem;
        if(d.CtlID==42){paintHeader(dc,r);return;}
        const bool disabled=(d.itemState&ODS_DISABLED)!=0,focused=(d.itemState&ODS_FOCUS)!=0;
        bool chosen=(d.itemState&ODS_SELECTED)!=0;
        if(d.CtlType==ODT_LISTBOX || d.CtlType==ODT_COMBOBOX){
            bool combo=d.CtlType==ODT_COMBOBOX;
            solid(dc,r,chosen?(combo?mint:RGB(29,66,70)):shell);
            if(d.itemID==UINT(-1))return;
            auto n=SendMessageW(d.hwndItem,combo?CB_GETLBTEXTLEN:LB_GETTEXTLEN,d.itemID,0);
            if(n<0 || n>65535)return;
            std::wstring text(size_t(n)+1,L'\0');
            SendMessageW(d.hwndItem,combo?CB_GETLBTEXT:LB_GETTEXT,d.itemID,LPARAM(text.data()));
            if(chosen && !combo)solid(dc,{r.left,r.top,r.left+4,r.bottom},mint);
            r.left+=12;r.right-=10;
            words(dc,r,text.c_str(),chosen?(combo?bg:mint):body,regular);
        }else{
            const bool primary=d.CtlID==launch || d.CtlID==select;
            const auto fill=disabled?shell:chosen?mint:primary?coral:focused?RGB(43,77,84):RGB(29,52,62);
            solid(dc,r,fill);
            wchar_t text[120]{};GetWindowTextW(d.hwndItem,text,120);
            words(dc,r,text,disabled?RGB(123,146,155):chosen||primary?bg:body,regular,true);
            if(focused)solid(dc,{r.left,r.bottom-3,r.right,r.bottom},mint);
        }
    }
    void setupSkin(){
        auto font=[](int size,int weight){return CreateFontW(-size,0,0,0,weight,FALSE,FALSE,FALSE,
            DEFAULT_CHARSET,OUT_DEFAULT_PRECIS,CLIP_DEFAULT_PRECIS,CLEARTYPE_QUALITY,
            DEFAULT_PITCH|FF_DONTCARE,L"Microsoft YaHei UI");};
        regular=font(16,FW_NORMAL);heavy=font(21,FW_BOLD);small=font(14,FW_NORMAL);
        paper=CreateSolidBrush(bg);fieldBrush=CreateSolidBrush(shell);
    }
    void clearSkin(){
        for(auto font:{regular,heavy,small})if(font)DeleteObject(font);
        if(paper)DeleteObject(paper);
        if(fieldBrush)DeleteObject(fieldBrush);
        playingCard={};
    }
    LRESULT skinEvent(HWND h,UINT m,WPARAM w,LPARAM l) {
        if(m==WM_DRAWITEM){
            auto d=reinterpret_cast<DRAWITEMSTRUCT*>(l);
            if(!d || d->CtlType==ODT_MENU)return FALSE;
            render(*d);return TRUE;
        }
        if(m==WM_MEASUREITEM){
            auto d=reinterpret_cast<MEASUREITEMSTRUCT*>(l);
            if(!d)return FALSE;
            d->itemHeight=d->CtlType==ODT_COMBOBOX?28:31;
            return TRUE;
        }
        auto dc=reinterpret_cast<HDC>(w);
        if(m==WM_ERASEBKGND){
            RECT r{};GetClientRect(h,&r);solid(dc,r,bg);return 1;
        }
        const bool field=m==WM_CTLCOLORLISTBOX || m==WM_CTLCOLOREDIT || HWND(l)==description;
        SetTextColor(dc,field?body:faded);SetBkColor(dc,field?shell:bg);
        return LRESULT(field?fieldBrush:paper);
    }
