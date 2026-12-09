package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")

	pRegisterClassExW    = user32.NewProc("RegisterClassExW")
	pCreateWindowExW     = user32.NewProc("CreateWindowExW")
	pDefWindowProcW      = user32.NewProc("DefWindowProcW")
	pGetMessageW         = user32.NewProc("GetMessageW")
	pTranslateMessage    = user32.NewProc("TranslateMessage")
	pDispatchMessageW    = user32.NewProc("DispatchMessageW")
	pPostQuitMessage     = user32.NewProc("PostQuitMessage")
	pSetWindowsHookExW   = user32.NewProc("SetWindowsHookExW")
	pCallNextHookEx      = user32.NewProc("CallNextHookEx")
	pUnhookWindowsHookEx = user32.NewProc("UnhookWindowsHookEx")
	pSendInput           = user32.NewProc("SendInput")
	pMapVirtualKeyW      = user32.NewProc("MapVirtualKeyW")
	pGetWindowTextW      = user32.NewProc("GetWindowTextW")
	pSendMessageW        = user32.NewProc("SendMessageW")
	pPostMessageW        = user32.NewProc("PostMessageW")
	pLoadCursorW         = user32.NewProc("LoadCursorW")
	pGetModuleHandleW    = kernel32.NewProc("GetModuleHandleW")
	pGetStockObject      = gdi32.NewProc("GetStockObject")
)

const (
	wsOverlappedWindow = 0x00CA0000
	wsVisible          = 0x10000000
	wsChild            = 0x40000000
	wsBorder           = 0x00800000
	wsTabStop          = 0x00010000
	esAutoHScroll      = 0x0080
	enChange           = 0x0300
	bsAutoCheckbox     = 0x0003
	bmGetCheck         = 0x00F0
	bmSetCheck         = 0x00F1
	bstUnchecked       = 0
	bstChecked         = 1
	wmCreate           = 0x0001
	wmDestroy          = 0x0002
	wmCommand          = 0x0111
	wmSetFont          = 0x0030
	wmKeyDown          = 0x0100
	wmSysKeyDown       = 0x0104
	whKeyboardLL       = 13
	llkhfInjected      = 0x00000010
	inputKeyboard      = 1
	keyeventfScancode  = 0x0008
	keyeventfKeyUp     = 0x0002
	defaultGUIFont     = 17
	colorBtnFace       = 15
	idcArrow           = 32512
	vkF1               = 0x70
)

type wndClassExW struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     syscall.Handle
	hIcon         syscall.Handle
	hCursor       syscall.Handle
	hbrBackground syscall.Handle
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       syscall.Handle
}

type msg struct {
	hwnd    syscall.Handle
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      struct{ x, y int32 }
}

type kbdLLHookStruct struct {
	vkCode      uint32
	scanCode    uint32
	flags       uint32
	time        uint32
	dwExtraInfo uintptr
}

type keybdInput struct {
	wVk         uint16
	wScan       uint16
	dwFlags     uint32
	time        uint32
	dwExtraInfo uintptr
}

type input struct {
	itype uint32
	_     uint32
	ki    keybdInput
	_     [8]byte
}

type config struct {
	claws uint16
	binds [256]bool
	delay time.Duration
}

var (
	editClaws syscall.Handle
	editBinds syscall.Handle
	editDelay syscall.Handle
	chkActive syscall.Handle
	hook      syscall.Handle
	uiReady   bool

	active   atomic.Bool
	busy     atomic.Bool
	equipped atomic.Bool
	cfg      atomic.Pointer[config]
)

func u16(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

func readText(h syscall.Handle) string {
	var buf [128]uint16
	pGetWindowTextW.Call(uintptr(h), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return syscall.UTF16ToString(buf[:])
}

func configPath() string {
	exe, err := os.Executable()
	if err != nil {
		return "mess.cfg"
	}
	return filepath.Join(filepath.Dir(exe), "mess.cfg")
}

func loadSaved() (string, string, string) {
	claws, binds, delay := "1", "N,C,X,Z,B", "0"
	data, err := os.ReadFile(configPath())
	if err != nil {
		return claws, binds, delay
	}
	for _, line := range strings.Split(string(data), "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok {
			continue
		}
		switch k {
		case "claws":
			claws = v
		case "binds":
			binds = v
		case "delay":
			delay = v
		}
	}
	return claws, binds, delay
}

func saveConfig(claws, binds, delay string) {
	content := "claws=" + claws + "\nbinds=" + binds + "\ndelay=" + delay + "\n"
	_ = os.WriteFile(configPath(), []byte(content), 0644)
}

func parseKey(s string) uint16 {
	s = strings.ToUpper(strings.TrimSpace(s))
	if len(s) == 1 && ((s[0] >= '0' && s[0] <= '9') || (s[0] >= 'A' && s[0] <= 'Z')) {
		return uint16(s[0])
	}
	if len(s) == 2 && s[0] == 'F' && s[1] >= '1' && s[1] <= '9' {
		return 0x70 + uint16(s[1]-'1')
	}
	return 0
}

func reloadConfig() {
	rawClaws := readText(editClaws)
	rawBinds := readText(editBinds)
	rawDelay := readText(editDelay)

	if uiReady {
		saveConfig(rawClaws, rawBinds, rawDelay)
	}

	c := &config{}
	if i := strings.LastIndexByte(rawClaws, ':'); i != -1 {
		rawClaws = rawClaws[i+1:]
	}
	c.claws = parseKey(rawClaws)

	for _, part := range strings.Split(rawBinds, ",") {
		if vk := parseKey(part); vk != 0 {
			c.binds[vk] = true
		}
	}

	if ms, err := strconv.Atoi(strings.TrimSpace(rawDelay)); err == nil && ms > 0 {
		c.delay = time.Duration(ms) * time.Millisecond
	}

	cfg.Store(c)
}

func tap(vk uint16) {
	scan, _, _ := pMapVirtualKeyW.Call(uintptr(vk), 0)
	in := [2]input{
		{itype: inputKeyboard, ki: keybdInput{wScan: uint16(scan), dwFlags: keyeventfScancode}},
		{itype: inputKeyboard, ki: keybdInput{wScan: uint16(scan), dwFlags: keyeventfScancode | keyeventfKeyUp}},
	}
	pSendInput.Call(2, uintptr(unsafe.Pointer(&in[0])), unsafe.Sizeof(in[0]))
}

func cast(claws, skill uint16, delay time.Duration) {
	defer busy.Store(false)

	if equipped.Load() {
		tap(skill)
		return
	}

	tap(claws)
	if delay > 0 {
		time.Sleep(delay)
	}
	tap(skill)
	if delay > 0 {
		time.Sleep(delay)
	}
	tap(claws)
}

func hookProc(code int, wParam, lParam uintptr) uintptr {
	if code >= 0 && (wParam == wmKeyDown || wParam == wmSysKeyDown) {
		info := (*kbdLLHookStruct)(unsafe.Pointer(lParam))
		if info.flags&llkhfInjected == 0 && info.vkCode < 256 {
			vk := uint16(info.vkCode)

			if vk == vkF1 {
				on := !active.Load()
				active.Store(on)
				state := uintptr(bstUnchecked)
				if on {
					state = bstChecked
					equipped.Store(false)
				}
				pPostMessageW.Call(uintptr(chkActive), bmSetCheck, state, 0)
				return 1
			}

			if active.Load() {
				c := cfg.Load()
				if c != nil && c.claws != 0 {
					if vk == c.claws {
						equipped.Store(!equipped.Load())
					} else if c.binds[vk] {
						if busy.CompareAndSwap(false, true) {
							go cast(c.claws, vk, c.delay)
						}
						return 1
					}
				}
			}
		}
	}
	ret, _, _ := pCallNextHookEx.Call(uintptr(hook), uintptr(code), wParam, lParam)
	return ret
}

func wndProc(hwnd syscall.Handle, m uint32, wParam, lParam uintptr) uintptr {
	switch m {
	case wmCreate:
		inst, _, _ := pGetModuleHandleW.Call(0)
		font, _, _ := pGetStockObject.Call(defaultGUIFont)
		claws, binds, delay := loadSaved()

		ctrl := func(class, text string, style uint32, y, h int) syscall.Handle {
			c, _, _ := pCreateWindowExW.Call(
				0,
				uintptr(unsafe.Pointer(u16(class))),
				uintptr(unsafe.Pointer(u16(text))),
				uintptr(wsChild|wsVisible|style),
				14, uintptr(y), 210, uintptr(h),
				uintptr(hwnd), 0, inst, 0,
			)
			pSendMessageW.Call(c, wmSetFont, font, 1)
			return syscall.Handle(c)
		}

		ctrl("STATIC", "boxing claws key:", 0, 12, 16)
		editClaws = ctrl("EDIT", claws, wsBorder|wsTabStop|esAutoHScroll, 30, 22)

		ctrl("STATIC", "boxing keybinds:", 0, 62, 16)
		editBinds = ctrl("EDIT", binds, wsBorder|wsTabStop|esAutoHScroll, 80, 22)

		ctrl("STATIC", "macro delay:", 0, 112, 16)
		editDelay = ctrl("EDIT", delay, wsBorder|wsTabStop|esAutoHScroll, 130, 22)

		chkActive = ctrl("BUTTON", "activate boxing macro (F1)", bsAutoCheckbox|wsTabStop, 164, 22)
		reloadConfig()
		uiReady = true

	case wmCommand:
		if syscall.Handle(lParam) == chkActive {
			checked, _, _ := pSendMessageW.Call(uintptr(chkActive), bmGetCheck, 0, 0)
			on := checked == bstChecked
			active.Store(on)
			if on {
				equipped.Store(false)
			}
		} else if uint16(wParam>>16) == enChange {
			reloadConfig()
		}

	case wmDestroy:
		pPostQuitMessage.Call(0)
		return 0
	}

	ret, _, _ := pDefWindowProcW.Call(uintptr(hwnd), uintptr(m), wParam, lParam)
	return ret
}

func main() {
	runtime.LockOSThread()

	inst, _, _ := pGetModuleHandleW.Call(0)
	cur, _, _ := pLoadCursorW.Call(0, idcArrow)
	cls := u16("messWndClass")

	wc := wndClassExW{
		cbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		lpfnWndProc:   syscall.NewCallback(wndProc),
		hInstance:     syscall.Handle(inst),
		hCursor:       syscall.Handle(cur),
		hbrBackground: syscall.Handle(colorBtnFace + 1),
		lpszClassName: cls,
	}
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	pCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(cls)),
		uintptr(unsafe.Pointer(u16("mess"))),
		wsOverlappedWindow|wsVisible,
		300, 300, 254, 236,
		0, 0, inst, 0,
	)

	h, _, _ := pSetWindowsHookExW.Call(whKeyboardLL, syscall.NewCallback(hookProc), inst, 0)
	hook = syscall.Handle(h)
	defer pUnhookWindowsHookEx.Call(uintptr(hook))

	var m msg
	for {
		ret, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}
