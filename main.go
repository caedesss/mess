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
	ole32    = syscall.NewLazyDLL("ole32.dll")

	pRegisterClassExW           = user32.NewProc("RegisterClassExW")
	pCreateWindowExW            = user32.NewProc("CreateWindowExW")
	pDefWindowProcW             = user32.NewProc("DefWindowProcW")
	pGetMessageW                = user32.NewProc("GetMessageW")
	pTranslateMessage           = user32.NewProc("TranslateMessage")
	pDispatchMessageW           = user32.NewProc("DispatchMessageW")
	pPostQuitMessage            = user32.NewProc("PostQuitMessage")
	pSetWindowsHookExW          = user32.NewProc("SetWindowsHookExW")
	pCallNextHookEx             = user32.NewProc("CallNextHookEx")
	pUnhookWindowsHookEx        = user32.NewProc("UnhookWindowsHookEx")
	pSendInput                  = user32.NewProc("SendInput")
	pMapVirtualKeyW             = user32.NewProc("MapVirtualKeyW")
	pGetWindowTextW             = user32.NewProc("GetWindowTextW")
	pSendMessageW               = user32.NewProc("SendMessageW")
	pPostMessageW               = user32.NewProc("PostMessageW")
	pLoadCursorW                = user32.NewProc("LoadCursorW")
	pCreateIconIndirect         = user32.NewProc("CreateIconIndirect")
	pDestroyIcon                = user32.NewProc("DestroyIcon")
	pRegisterWindowMessageW     = user32.NewProc("RegisterWindowMessageW")
	pGetForegroundWindow        = user32.NewProc("GetForegroundWindow")
	pGetWindowThreadProcessId   = user32.NewProc("GetWindowThreadProcessId")
	pGetModuleHandleW           = kernel32.NewProc("GetModuleHandleW")
	pOpenProcess                = kernel32.NewProc("OpenProcess")
	pCloseHandle                = kernel32.NewProc("CloseHandle")
	pQueryFullProcessImageNameW = kernel32.NewProc("QueryFullProcessImageNameW")
	pGetStockObject             = gdi32.NewProc("GetStockObject")
	pCreateDIBSection           = gdi32.NewProc("CreateDIBSection")
	pCreateBitmap               = gdi32.NewProc("CreateBitmap")
	pDeleteObject               = gdi32.NewProc("DeleteObject")
	pCoInitializeEx             = ole32.NewProc("CoInitializeEx")
	pCoCreateInstance           = ole32.NewProc("CoCreateInstance")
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
	wmLButtonDown      = 0x0201
	wmMButtonDown      = 0x0207
	wmXButtonDown      = 0x020B
	wmUserToggle       = 0x0401
	whKeyboardLL       = 13
	whMouseLL          = 14
	inputKeyboard      = 1
	keyeventfScancode  = 0x0008
	keyeventfKeyUp     = 0x0002
	defaultGUIFont     = 17
	colorBtnFace       = 15
	idcArrow           = 32512
	procQueryLimInfo   = 0x1000
	vkMButton          = 0x04
	vkXButton1         = 0x05
	vkXButton2         = 0x06
	vkReturn           = 0x0D
	vkEscape           = 0x1B
	vkF1               = 0x70
	vkSlash            = 0xBF
	selfTag            = 0x4D455353
)

type guid struct {
	data1 uint32
	data2 uint16
	data3 uint16
	data4 [8]byte
}

var (
	clsidTaskbarList = guid{0x56FDF344, 0xFD6D, 0x11D0, [8]byte{0x95, 0x8A, 0x00, 0x60, 0x97, 0xC9, 0xA0, 0x90}}
	iidTaskbarList3  = guid{0xEA1AFB91, 0x9E28, 0x4B86, [8]byte{0x90, 0xE9, 0x9E, 0x9F, 0x8A, 0x5E, 0xEF, 0xAF}}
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

type msLLHookStruct struct {
	pt          struct{ x, y int32 }
	mouseData   uint32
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

type bitmapInfoHeader struct {
	biSize          uint32
	biWidth         int32
	biHeight        int32
	biPlanes        uint16
	biBitCount      uint16
	biCompression   uint32
	biSizeImage     uint32
	biXPelsPerMeter int32
	biYPelsPerMeter int32
	biClrUsed       uint32
	biClrImportant  uint32
}

type iconInfo struct {
	fIcon    int32
	xHotspot uint32
	yHotspot uint32
	hbmMask  syscall.Handle
	hbmColor syscall.Handle
}

type config struct {
	claws uint16
	binds [256]uint16
	delay time.Duration
}

var (
	hwndMain     syscall.Handle
	editClaws    syscall.Handle
	editBinds    syscall.Handle
	editDelay    syscall.Handle
	chkActive    syscall.Handle
	kbdHook      syscall.Handle
	msHook       syscall.Handle
	taskbarObj   uintptr
	iconOn       syscall.Handle
	iconOff      syscall.Handle
	msgTbCreated uint32
	uiReady      bool

	active   atomic.Bool
	busy     atomic.Bool
	equipped atomic.Bool
	chatting atomic.Bool
	cfg      atomic.Pointer[config]
)

func u16(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

func makeBadgeIcon(outerARGB uint32) syscall.Handle {
	bi := bitmapInfoHeader{
		biSize:     uint32(unsafe.Sizeof(bitmapInfoHeader{})),
		biWidth:    16,
		biHeight:   -16,
		biPlanes:   1,
		biBitCount: 32,
	}
	var bits unsafe.Pointer
	hColor, _, _ := pCreateDIBSection.Call(0, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if hColor == 0 || bits == nil {
		return 0
	}
	defer pDeleteObject.Call(hColor)

	pixels := unsafe.Slice((*uint32)(bits), 16*16)
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			dx := float64(x) - 7.5
			dy := float64(y) - 7.5
			d2 := dx*dx + dy*dy
			switch {
			case d2 <= 9.0:
				pixels[y*16+x] = 0xFFFFFFFF
			case d2 <= 42.25:
				pixels[y*16+x] = outerARGB
			case d2 <= 56.25:
				pixels[y*16+x] = 0xFF1E1F22
			default:
				pixels[y*16+x] = 0x00000000
			}
		}
	}

	hMask, _, _ := pCreateBitmap.Call(16, 16, 1, 1, 0)
	if hMask == 0 {
		return 0
	}
	defer pDeleteObject.Call(hMask)

	ii := iconInfo{
		fIcon:    1,
		hbmMask:  syscall.Handle(hMask),
		hbmColor: syscall.Handle(hColor),
	}
	hIcon, _, _ := pCreateIconIndirect.Call(uintptr(unsafe.Pointer(&ii)))
	return syscall.Handle(hIcon)
}

func initTaskbar() {
	pCoInitializeEx.Call(0, 2)
	pCoCreateInstance.Call(
		uintptr(unsafe.Pointer(&clsidTaskbarList)),
		0,
		1,
		uintptr(unsafe.Pointer(&iidTaskbarList3)),
		uintptr(unsafe.Pointer(&taskbarObj)),
	)
	if taskbarObj != 0 {
		vtbl := *(*[21]uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(taskbarObj))))
		syscall.SyscallN(vtbl[3], taskbarObj)
	}
	iconOn = makeBadgeIcon(0xFF23A55A)
	iconOff = makeBadgeIcon(0xFFF23F43)
}

func updateOverlay() {
	if taskbarObj == 0 || hwndMain == 0 {
		return
	}
	ico := iconOff
	desc := u16("disabled")
	if active.Load() {
		ico = iconOn
		desc = u16("enabled")
	}
	vtbl := *(*[21]uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(taskbarObj))))
	syscall.SyscallN(vtbl[18], taskbarObj, uintptr(hwndMain), uintptr(ico), uintptr(unsafe.Pointer(desc)))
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
	claws, binds, delay := "1", "X2=U,C,V,G", "40"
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
	switch s {
	case "MB", "MMB", "M3":
		return vkMButton
	case "X1", "M4", "XBUTTON1":
		return vkXButton1
	case "X2", "M5", "XBUTTON2":
		return vkXButton2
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
		left, right, hasMap := strings.Cut(part, "=")
		trigger := parseKey(left)
		if trigger == 0 {
			continue
		}
		target := trigger
		if hasMap {
			if t := parseKey(right); t != 0 {
				target = t
			}
		}
		c.binds[trigger] = target
	}

	if ms, err := strconv.Atoi(strings.TrimSpace(rawDelay)); err == nil && ms > 0 {
		c.delay = time.Duration(ms) * time.Millisecond
	}

	cfg.Store(c)
}

func isRobloxFocused() bool {
	fg, _, _ := pGetForegroundWindow.Call()
	if fg == 0 {
		return false
	}
	var pid uint32
	pGetWindowThreadProcessId.Call(fg, uintptr(unsafe.Pointer(&pid)))
	if pid == 0 {
		return false
	}
	proc, _, _ := pOpenProcess.Call(procQueryLimInfo, 0, uintptr(pid))
	if proc == 0 {
		return strings.Contains(readText(syscall.Handle(fg)), "Roblox")
	}
	defer pCloseHandle.Call(proc)

	var buf [260]uint16
	size := uint32(len(buf))
	r, _, _ := pQueryFullProcessImageNameW.Call(proc, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)))
	if r == 0 {
		return false
	}
	exe := strings.ToLower(filepath.Base(syscall.UTF16ToString(buf[:size])))
	return strings.Contains(exe, "roblox")
}

func tap(vk uint16) {
	scan, _, _ := pMapVirtualKeyW.Call(uintptr(vk), 0)
	down := input{itype: inputKeyboard, ki: keybdInput{wScan: uint16(scan), dwFlags: keyeventfScancode, dwExtraInfo: selfTag}}
	up := input{itype: inputKeyboard, ki: keybdInput{wScan: uint16(scan), dwFlags: keyeventfScancode | keyeventfKeyUp, dwExtraInfo: selfTag}}

	pSendInput.Call(1, uintptr(unsafe.Pointer(&down)), unsafe.Sizeof(down))
	time.Sleep(15 * time.Millisecond)
	pSendInput.Call(1, uintptr(unsafe.Pointer(&up)), unsafe.Sizeof(up))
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

func handleTrigger(vk uint16) bool {
	if !active.Load() || chatting.Load() || !isRobloxFocused() {
		return false
	}
	c := cfg.Load()
	if c == nil || c.claws == 0 {
		return false
	}
	if vk == c.claws {
		equipped.Store(!equipped.Load())
		return false
	}
	if target := c.binds[vk]; target != 0 {
		if busy.CompareAndSwap(false, true) {
			go cast(c.claws, target, c.delay)
		}
		return true
	}
	return false
}

func kbdHookProc(code int, wParam, lParam uintptr) uintptr {
	if code >= 0 && (wParam == wmKeyDown || wParam == wmSysKeyDown) {
		info := (*kbdLLHookStruct)(unsafe.Pointer(lParam))
		if info.dwExtraInfo != selfTag && info.vkCode < 256 {
			vk := uint16(info.vkCode)

			if vk == vkF1 {
				on := !active.Load()
				active.Store(on)
				chatting.Store(false)
				if on {
					equipped.Store(false)
				}
				pPostMessageW.Call(uintptr(hwndMain), wmUserToggle, 0, 0)
				return 1
			}

			if active.Load() && isRobloxFocused() {
				switch vk {
				case vkSlash:
					chatting.Store(true)
				case vkReturn, vkEscape:
					chatting.Store(false)
				default:
					if handleTrigger(vk) {
						return 1
					}
				}
			}
		}
	}
	ret, _, _ := pCallNextHookEx.Call(uintptr(kbdHook), uintptr(code), wParam, lParam)
	return ret
}

func msHookProc(code int, wParam, lParam uintptr) uintptr {
	if code >= 0 && active.Load() {
		info := (*msLLHookStruct)(unsafe.Pointer(lParam))
		if info.dwExtraInfo != selfTag {
			if wParam == wmLButtonDown {
				chatting.Store(false)
			} else if isRobloxFocused() {
				var vk uint16
				switch wParam {
				case wmMButtonDown:
					vk = vkMButton
				case wmXButtonDown:
					btn := uint16(info.mouseData >> 16)
					if btn == 1 {
						vk = vkXButton1
					} else if btn == 2 {
						vk = vkXButton2
					}
				}
				if vk != 0 && handleTrigger(vk) {
					return 1
				}
			}
		}
	}
	ret, _, _ := pCallNextHookEx.Call(uintptr(msHook), uintptr(code), wParam, lParam)
	return ret
}

func wndProc(hwnd syscall.Handle, m uint32, wParam, lParam uintptr) uintptr {
	if msgTbCreated != 0 && m == msgTbCreated {
		updateOverlay()
		return 0
	}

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

	case wmUserToggle:
		state := uintptr(bstUnchecked)
		if active.Load() {
			state = bstChecked
		}
		pSendMessageW.Call(uintptr(chkActive), bmSetCheck, state, 0)
		updateOverlay()

	case wmCommand:
		if syscall.Handle(lParam) == chkActive {
			checked, _, _ := pSendMessageW.Call(uintptr(chkActive), bmGetCheck, 0, 0)
			on := checked == bstChecked
			active.Store(on)
			chatting.Store(false)
			if on {
				equipped.Store(false)
			}
			updateOverlay()
		} else if uint16(wParam>>16) == enChange {
			reloadConfig()
		}

	case wmDestroy:
		if iconOn != 0 {
			pDestroyIcon.Call(uintptr(iconOn))
		}
		if iconOff != 0 {
			pDestroyIcon.Call(uintptr(iconOff))
		}
		pPostQuitMessage.Call(0)
		return 0
	}

	ret, _, _ := pDefWindowProcW.Call(uintptr(hwnd), uintptr(m), wParam, lParam)
	return ret
}

func main() {
	runtime.LockOSThread()

	tbMsg, _, _ := pRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(u16("TaskbarButtonCreated"))))
	msgTbCreated = uint32(tbMsg)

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

	hMain, _, _ := pCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(cls)),
		uintptr(unsafe.Pointer(u16("mess"))),
		wsOverlappedWindow|wsVisible,
		300, 300, 254, 236,
		0, 0, inst, 0,
	)
	hwndMain = syscall.Handle(hMain)

	initTaskbar()
	updateOverlay()

	kh, _, _ := pSetWindowsHookExW.Call(whKeyboardLL, syscall.NewCallback(kbdHookProc), inst, 0)
	kbdHook = syscall.Handle(kh)
	defer pUnhookWindowsHookEx.Call(uintptr(kbdHook))

	mh, _, _ := pSetWindowsHookExW.Call(whMouseLL, syscall.NewCallback(msHookProc), inst, 0)
	msHook = syscall.Handle(mh)
	defer pUnhookWindowsHookEx.Call(uintptr(msHook))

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
