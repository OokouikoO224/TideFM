// SPDX-License-Identifier: GPL-3.0-or-later
// The script thread owns the preference file. Both renderers and the HUD
// only read the language flag; they never touch disk.
#pragma once
#include <atomic>
#include <filesystem>
#include <fstream>
#include <string_view>
#ifdef _WIN32
#include <windows.h>
#endif

namespace fm::tidefm {
inline std::atomic<bool> language_zh{true};
inline std::filesystem::path language_file;
inline bool chinese() noexcept {
    return language_zh.load(std::memory_order_relaxed);
}
inline bool windows_chinese() noexcept {
#ifdef _WIN32
    return PRIMARYLANGID(GetUserDefaultUILanguage())==LANG_CHINESE;
#else
    return true; // portable test fixtures
#endif
}
inline void load_language(const std::filesystem::path& directory,bool fallback=windows_chinese()) {
    language_file=directory/"TideFM-language.txt";
    bool zh=fallback;
    std::ifstream input(language_file,std::ios::binary);
    // Bound reads and accept a single LF or CRLF terminated locale.
    char buf[12]{};
    input.read(buf,sizeof(buf));
    if(input.eof()){
        std::string_view code(buf,static_cast<size_t>(input.gcount()));
        if(code.ends_with('\n'))code.remove_suffix(1);
        if(code.ends_with('\r'))code.remove_suffix(1);
        if(code=="zh-CN")zh=true;
        else if(code=="en")zh=false;
    }
    language_zh.store(zh,std::memory_order_relaxed);
}
inline bool toggle_language() {
    const bool zh=!chinese();
    // A read-only installation can still use the new language for this session.
    language_zh.store(zh,std::memory_order_relaxed);
    if(language_file.empty())return false;
    const std::string_view code=zh?"zh-CN\n":"en\n";
    auto tmp=language_file;
#ifdef _WIN32
    tmp+=L"."+std::to_wstring(GetCurrentProcessId())+L"."+std::to_wstring(GetTickCount64())+L".tmp";
    HANDLE f=CreateFileW(tmp.c_str(),GENERIC_WRITE,0,nullptr,CREATE_NEW,FILE_ATTRIBUTE_NORMAL,nullptr);
    if(f==INVALID_HANDLE_VALUE)return false;
    DWORD count=0;
    const bool ok=WriteFile(f,code.data(),static_cast<DWORD>(code.size()),&count,nullptr) && count==code.size();
    const BOOL closed=CloseHandle(f);
    if(ok && closed && MoveFileExW(tmp.c_str(),language_file.c_str(),MOVEFILE_REPLACE_EXISTING))return true;
    DeleteFileW(tmp.c_str());
    return false;
#else
    tmp+=".tmp";
    std::ofstream out(tmp,std::ios::binary);
    if(!out)return false;
    out<<code;
    out.close();
    std::error_code ec;
    if(out){std::filesystem::rename(tmp,language_file,ec);if(!ec)return true;}
    std::filesystem::remove(tmp,ec);
    return false;
#endif
}
} // namespace fm::tidefm
