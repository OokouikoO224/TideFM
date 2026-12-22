// SPDX-License-Identifier: GPL-3.0-or-later
#pragma once
#include "tidefm_session.hpp"
#include "tidefm_zh.hpp"
#include <windows.h>
#include <new>

namespace fm::pause_row {
// A distinct foreground PID makes the runner suspend its polling keyboard
// and mouse controls. The ASI owns all settings, the helper owns only its UI.
struct SharedPause : MenuSession {
    HWND game=nullptr;
    HANDLE process=nullptr;
    DWORD child=0;
    Channel* channel=nullptr;
    bool attempted=false;

    bool foreground() const {
        DWORD pid=0;
        GetWindowThreadProcessId(GetForegroundWindow(),&pid);
        return process && pid==child && WaitForSingleObject(process,0)==WAIT_TIMEOUT;
    }
    void stop(){
        if(channel){
            channel->stop=true;
            UnmapViewOfFile(channel);
            channel=nullptr;
        }
        if(process)CloseHandle(process);
        process=nullptr;child=0;game=nullptr;attempted=false;
        open=refresh=false;category=0;card={};
    }
    static std::wstring program(){
        static const char anchor=0;
        HMODULE module=nullptr;
        if(!GetModuleHandleExW(GET_MODULE_HANDLE_EX_FLAG_FROM_ADDRESS|GET_MODULE_HANDLE_EX_FLAG_UNCHANGED_REFCOUNT,
                               reinterpret_cast<LPCWSTR>(&anchor),&module))return {};
        std::wstring path(32768,L'\0');
        DWORD n=GetModuleFileNameW(module,path.data(),DWORD(path.size()));
        if(!n || n>=path.size())return {};
        path.resize(n);
        auto i=path.find_last_of(L"\\/");
        if(i==std::wstring::npos)return {};
        path.resize(i+1);
        return path+L"tidefm-menu-032.exe";
    }
    // Pass just one unnamed page-file mapping, never unrelated game handles.
    bool start(HWND window){
        attempted=true;
        const auto exe=program();
        if(exe.empty())return false;
        SECURITY_ATTRIBUTES sa{sizeof(sa),nullptr,TRUE};
        HANDLE map=CreateFileMappingW(INVALID_HANDLE_VALUE,&sa,PAGE_READWRITE,0,sizeof(Channel),nullptr);
        if(!map)return false;
        auto mem=MapViewOfFile(map,FILE_MAP_ALL_ACCESS,0,0,sizeof(Channel));
        if(!mem){CloseHandle(map);return false;}
        auto c=::new(mem) Channel;
        c->owner=reinterpret_cast<uintptr_t>(window);c->parent=GetCurrentProcessId();
        c->zh=tidefm::chinese();c->heartbeat=GetTickCount64();
        STARTUPINFOEXW si{};si.StartupInfo.cb=sizeof(si);
        SIZE_T bytes=0;
        InitializeProcThreadAttributeList(nullptr,1,0,&bytes);
        std::vector<unsigned char> buffer(bytes);
        si.lpAttributeList=reinterpret_cast<LPPROC_THREAD_ATTRIBUTE_LIST>(buffer.data());
        PROCESS_INFORMATION pi{};
        BOOL ok=FALSE;
        if(InitializeProcThreadAttributeList(si.lpAttributeList,1,0,&bytes)){
            if(UpdateProcThreadAttribute(si.lpAttributeList,0,PROC_THREAD_ATTRIBUTE_HANDLE_LIST,
                                         &map,sizeof(map),nullptr,nullptr)){
                auto cmd=L"\""+exe+L"\" "+std::to_wstring(reinterpret_cast<uintptr_t>(map));
                ok=CreateProcessW(exe.c_str(),cmd.data(),nullptr,nullptr,TRUE,EXTENDED_STARTUPINFO_PRESENT,
                                  nullptr,nullptr,&si.StartupInfo,&pi);
            }
            DeleteProcThreadAttributeList(si.lpAttributeList);
        }
        CloseHandle(map);
        if(!ok){UnmapViewOfFile(mem);return false;}
        CloseHandle(pi.hThread);
        channel=c;process=pi.hProcess;child=pi.dwProcessId;game=window;
        return true;
    }
    bool tick(menu::NativePane& model,const menu::Actions& actions,bool paused,bool focused,LogFn log=nullptr){
        if(!paused){
            if(open)close(model);
            if(attempted)stop();
            return false;
        }
        HWND front=GetForegroundWindow();
        if(!attempted && focused && front){
            DWORD pid=0;
            GetWindowThreadProcessId(front,&pid);
            if(pid==GetCurrentProcessId() && !start(front) && log)
                log("Tide FM: cannot start tidefm-menu-032.exe next to the ASI, repair the installation");
        }
        if(!channel)return false;
        if(WaitForSingleObject(process,0)!=WAIT_TIMEOUT || !IsWindow(game)){
            if(open)close(model);
            stop();attempted=true;
            if(log)log("Tide FM: F7 helper exited, retry on next pause");
            return false;
        }
        auto now=GetTickCount64();
        channel->heartbeat=now;
        const bool owned=foreground();
        if(front && front!=game && !owned && open)channel->dismiss=true;
        serve(*channel,model,actions,now,owned,[&]{
            if(GetForegroundWindow()==game)AllowSetForegroundWindow(child);
        });
        return open;
    }
};
} // namespace fm::pause_row
