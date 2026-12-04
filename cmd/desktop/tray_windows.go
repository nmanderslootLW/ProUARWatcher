//go:build windows

package main

import (
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// A notification-area (system tray) icon for the viewer window, in plain Win32 (shell32/user32 through x/sys) so the
// desktop module needs no tray library. Left click opens the window; the right-click menu has Open, Refresh and Quit.

var (
	user32  = windows.NewLazySystemDLL("user32.dll")
	shell32 = windows.NewLazySystemDLL("shell32.dll")

	procShellNotifyIcon     = shell32.NewProc("Shell_NotifyIconW")
	procRegisterClassEx     = user32.NewProc("RegisterClassExW")
	procCreateWindowEx      = user32.NewProc("CreateWindowExW")
	procDefWindowProc       = user32.NewProc("DefWindowProcW")
	procGetMessage          = user32.NewProc("GetMessageW")
	procTranslateMessage    = user32.NewProc("TranslateMessage")
	procDispatchMessage     = user32.NewProc("DispatchMessageW")
	procCreatePopupMenu     = user32.NewProc("CreatePopupMenu")
	procAppendMenu          = user32.NewProc("AppendMenuW")
	procSetMenuDefaultItem  = user32.NewProc("SetMenuDefaultItem")
	procTrackPopupMenu      = user32.NewProc("TrackPopupMenu")
	procDestroyMenu         = user32.NewProc("DestroyMenu")
	procGetCursorPos        = user32.NewProc("GetCursorPos")
	procSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	procPostMessage         = user32.NewProc("PostMessageW")
	procRegisterWindowMsg   = user32.NewProc("RegisterWindowMessageW")
	procLoadImage           = user32.NewProc("LoadImageW")
	procGetSystemMetrics    = user32.NewProc("GetSystemMetrics")
)

const (
	nimAdd, nimModify, nimDelete = 0, 1, 2
	nifMessage, nifIcon, nifTip  = 0x1, 0x2, 0x4
	nifInfo                      = 0x10
	niifInfo                     = 0x1

	wmNull, wmCommand     = 0x0000, 0x0111
	wmLButtonUp           = 0x0202
	wmLButtonDblClk       = 0x0203
	wmRButtonUp           = 0x0205
	wmContextMenu         = 0x007B
	wmTray                = 0x8000 + 1 // WM_APP + 1
	mfString, mfSeparator = 0x0, 0x800
	tpmRightButton        = 0x2
	tpmBottomAlign        = 0x20

	idOpen, idRefresh, idQuit = 1, 2, 3
)

type notifyIconData struct {
	CbSize           uint32
	HWnd             uintptr
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	HIcon            uintptr
	SzTip            [128]uint16
	DwState          uint32
	DwStateMask      uint32
	SzInfo           [256]uint16
	UVersion         uint32
	SzInfoTitle      [64]uint16
	DwInfoFlags      uint32
	GUIDItem         windows.GUID
	HBalloonIcon     uintptr
}

type wndClassEx struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type msg struct {
	HWnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      struct{ X, Y int32 }
	Private uint32
}

// trayIcon is the one tray icon of this process.
type trayIcon struct {
	hwnd                uintptr
	data                notifyIconData
	taskbarCreated      uint32
	open, refresh, quit func()
}

var tray *trayIcon

// startTray shows the icon with tip as its tooltip. The callbacks run on their own goroutine, never on the tray's
// message thread. Without a resource icon or a message window it does nothing (the window still works).
func startTray(tip string, open, refresh, quit func()) {
	ready := make(chan struct{})
	go func() {
		runtime.LockOSThread() // the message window belongs to this thread
		t := &trayIcon{open: open, refresh: refresh, quit: quit}
		if !t.create(tip) {
			close(ready)
			return
		}
		tray = t
		close(ready)
		var m msg
		for {
			r, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if int32(r) <= 0 {
				return
			}
			procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
			procDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
		}
	}()
	<-ready
}

func (t *trayIcon) create(tip string) bool {
	var inst windows.Handle
	if err := windows.GetModuleHandleEx(0, nil, &inst); err != nil {
		return false
	}
	cx, _, _ := procGetSystemMetrics.Call(49) // SM_CXSMICON
	cy, _, _ := procGetSystemMetrics.Call(50)
	icon, _, _ := procLoadImage.Call(uintptr(inst), 1, 1 /* IMAGE_ICON */, cx, cy, 0)
	if icon == 0 {
		return false
	}
	cls, _ := windows.UTF16PtrFromString("ARWatcherTray")
	wc := wndClassEx{LpfnWndProc: syscall.NewCallback(t.wndProc), HInstance: uintptr(inst), LpszClassName: cls}
	wc.CbSize = uint32(unsafe.Sizeof(wc))
	procRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))
	const hwndMessage = ^uintptr(2) // HWND_MESSAGE (-3): a window that only receives messages
	t.hwnd, _, _ = procCreateWindowEx.Call(0, uintptr(unsafe.Pointer(cls)), 0, 0, 0, 0, 0, 0, hwndMessage, 0, uintptr(inst), 0)
	if t.hwnd == 0 {
		return false
	}
	name, _ := windows.UTF16PtrFromString("TaskbarCreated")
	r, _, _ := procRegisterWindowMsg.Call(uintptr(unsafe.Pointer(name)))
	t.taskbarCreated = uint32(r)

	t.data.CbSize = uint32(unsafe.Sizeof(t.data))
	t.data.HWnd = t.hwnd
	t.data.UID = 1
	t.data.UFlags = nifMessage | nifIcon | nifTip
	t.data.UCallbackMessage = wmTray
	t.data.HIcon = icon
	copyUTF16(t.data.SzTip[:], tip)
	r, _, _ = procShellNotifyIcon.Call(nimAdd, uintptr(unsafe.Pointer(&t.data)))
	return r != 0
}

func (t *trayIcon) wndProc(hwnd, m, wParam, lParam uintptr) uintptr {
	switch uint32(m) {
	case wmTray:
		switch uint32(lParam & 0xFFFF) {
		case wmLButtonUp, wmLButtonDblClk:
			go t.open()
		case wmRButtonUp, wmContextMenu:
			t.menu()
		}
		return 0
	case wmCommand:
		switch wParam & 0xFFFF {
		case idOpen:
			go t.open()
		case idRefresh:
			go t.refresh()
		case idQuit:
			go t.quit()
		}
		return 0
	}
	if t.taskbarCreated != 0 && uint32(m) == t.taskbarCreated { // Explorer restarted: put the icon back
		procShellNotifyIcon.Call(nimAdd, uintptr(unsafe.Pointer(&t.data)))
		return 0
	}
	r, _, _ := procDefWindowProc.Call(hwnd, m, wParam, lParam)
	return r
}

func (t *trayIcon) menu() {
	h, _, _ := procCreatePopupMenu.Call()
	if h == 0 {
		return
	}
	defer procDestroyMenu.Call(h)
	add := func(id uintptr, text string) {
		p, _ := windows.UTF16PtrFromString(text)
		procAppendMenu.Call(h, mfString, id, uintptr(unsafe.Pointer(p)))
	}
	add(idOpen, "Open AR Watcher")
	add(idRefresh, "Refresh (read the recording again)")
	procAppendMenu.Call(h, mfSeparator, 0, 0)
	add(idQuit, "Quit")
	procSetMenuDefaultItem.Call(h, idOpen, 0)
	var pt struct{ X, Y int32 }
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	procSetForegroundWindow.Call(t.hwnd) // so the menu closes when the user clicks elsewhere
	procTrackPopupMenu.Call(h, tpmRightButton|tpmBottomAlign, uintptr(pt.X), uintptr(pt.Y), 0, t.hwnd, 0)
	procPostMessage.Call(t.hwnd, wmNull, 0, 0)
}

// trayNotify shows a short balloon (a Windows notification) from the tray icon.
func trayNotify(heading, text string) {
	t := tray
	if t == nil {
		return
	}
	d := t.data
	d.UFlags = nifInfo
	copyUTF16(d.SzInfoTitle[:], heading)
	copyUTF16(d.SzInfo[:], text)
	d.DwInfoFlags = niifInfo
	procShellNotifyIcon.Call(nimModify, uintptr(unsafe.Pointer(&d)))
}

// stopTray removes the icon (otherwise it stays in the notification area until the mouse passes over it).
func stopTray() {
	t := tray
	tray = nil
	if t != nil {
		procShellNotifyIcon.Call(nimDelete, uintptr(unsafe.Pointer(&t.data)))
	}
}

func copyUTF16(dst []uint16, s string) {
	u, _ := windows.UTF16FromString(s)
	if len(u) > len(dst) {
		u = append(u[:len(dst)-1], 0)
	}
	copy(dst, u)
}
