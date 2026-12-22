package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

func wide(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }
func systemProc(dll, name string) *syscall.LazyProc {
	return syscall.NewLazyDLL(filepath.Join(os.Getenv("SystemRoot"), "System32", dll)).NewProc(name)
}
func alert(msg string) {
	title, body := wide("Tide FM"), wide(msg)
	systemProc("user32.dll", "MessageBoxW").Call(0, uintptr(unsafe.Pointer(body)), uintptr(unsafe.Pointer(title)), 0x10010)
	runtime.KeepAlive(body)
	runtime.KeepAlive(title)
}
func launch(target string) error {
	verb, dest := wide("open"), wide(target)
	n, _, _ := systemProc("shell32.dll", "ShellExecuteW").Call(0, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(dest)), 0, 0, 1)
	runtime.KeepAlive(verb)
	runtime.KeepAlive(dest)
	if n <= 32 {
		return fmt.Errorf("未能打开默认浏览器或文件夹，请检查系统设置")
	}
	return nil
}
func running() bool {
	h, e := syscall.CreateToolhelp32Snapshot(2, 0)
	if e != nil {
		return true
	}
	defer syscall.CloseHandle(h)
	var p syscall.ProcessEntry32
	p.Size = uint32(unsafe.Sizeof(p))
	for err := syscall.Process32First(h, &p); err == nil; err = syscall.Process32Next(h, &p) {
		if strings.EqualFold(syscall.UTF16ToString(p.ExeFile[:]), "vodka.exe") {
			return true
		}
	}
	return false
}

type openFileName struct {
	Size                   uint32
	Owner, Instance        uintptr
	Filter, Custom         *uint16
	MaxCustom, FilterIndex uint32
	File                   *uint16
	MaxFile                uint32
	FileTitle              *uint16
	MaxFileTitle           uint32
	InitialDir, Title      *uint16
	Flags                  uint32
	Offset, Ext            uint16
	DefaultExt             *uint16
	CustomData, Hook       uintptr
	Template               *uint16
	Reserved               uintptr
	ReservedD, FlagsEx     uint32
}

func systemLanguage() locale {
	// Primary language ID for Chinese, including regional variants.
	lang, _, _ := systemProc("kernel32.dll", "GetUserDefaultUILanguage").Call()
	if lang&0x3ff == 0x04 {
		return chinese
	}
	return english
}

func selectExe(language locale) (string, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	filter := utf16.Encode([]rune("Vodka (vodka.exe)\x00vodka.exe\x00\x00"))
	out := make([]uint16, 32768)
	of := openFileName{Filter: &filter[0], FilterIndex: 1, File: &out[0], MaxFile: uint32(len(out)), Title: wide(language.text("选择平时启动 GTA VI 使用的 vodka.exe")), Flags: 0x80000 | 0x1000 | 0x800 | 8 | 0x02000000}
	of.Size = uint32(unsafe.Sizeof(of))
	if of.Size != 152 {
		return "", fmt.Errorf("需要 Windows x64")
	}
	ok, _, _ := systemProc("comdlg32.dll", "GetOpenFileNameW").Call(uintptr(unsafe.Pointer(&of)))
	runtime.KeepAlive(of)
	if ok == 0 {
		code, _, _ := systemProc("comdlg32.dll", "CommDlgExtendedError").Call()
		if code != 0 {
			return "", fmt.Errorf("%s (0x%X)", language.text("无法打开文件选择窗口，也可将 vodka.exe 拖放到 TideFM.exe 上"), code)
		}
		return "", nil
	}
	name := syscall.UTF16ToString(out)
	if !strings.EqualFold(filepath.Base(name), "vodka.exe") {
		return "", fmt.Errorf("需要选择 vodka.exe")
	}
	return filepath.Dir(name), nil
}
