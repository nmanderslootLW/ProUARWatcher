//go:build windows

package main

import (
	"os"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// setWindowIcon gives this process's top-level windows the exe's own icon (icon group 1 in the resource that
// scripts\build.ps1 writes with goversioninfo). Wails v2 looks for icon group 3, which goversioninfo does not
// produce, so without this the window and its taskbar button would show the default icon. Same approach as
// SessionLab's desktop window.
func setWindowIcon() {
	user32 := windows.NewLazySystemDLL("user32.dll")
	loadImage := user32.NewProc("LoadImageW")
	metrics := user32.NewProc("GetSystemMetrics")
	send := user32.NewProc("SendMessageW")
	enum := user32.NewProc("EnumWindows")
	owner := user32.NewProc("GetWindowThreadProcessId")
	var mod windows.Handle
	if err := windows.GetModuleHandleEx(0, nil, &mod); err != nil {
		return
	}
	load := func(metricX, metricY uintptr) uintptr {
		cx, _, _ := metrics.Call(metricX)
		cy, _, _ := metrics.Call(metricY)
		h, _, _ := loadImage.Call(uintptr(mod), 1, 1 /* IMAGE_ICON */, cx, cy, 0)
		return h
	}
	big := load(11, 12)   // SM_CXICON, SM_CYICON
	small := load(49, 50) // SM_CXSMICON, SM_CYSMICON
	if big == 0 && small == 0 {
		return
	}
	me := uint32(os.Getpid())
	cb := syscall.NewCallback(func(hwnd uintptr, _ uintptr) uintptr {
		var pid uint32
		owner.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
		if pid == me {
			if big != 0 {
				send.Call(hwnd, 0x80 /* WM_SETICON */, 1 /* ICON_BIG */, big)
			}
			if small != 0 {
				send.Call(hwnd, 0x80, 0 /* ICON_SMALL */, small)
			}
		}
		return 1
	})
	enum.Call(cb, 0)
}
