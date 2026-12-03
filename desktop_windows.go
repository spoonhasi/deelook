package main

// sdt-lab on a Windows desktop: the release build has no console window
// (-H windowsgui); it lives in the notification area as a tray icon whose
// menu opens the pages, the log and the data folder, and quits. With no
// console, the log goes to sdt-lab.log in the data folder, a startup error
// to a message box, and a logoff or shutdown arrives as WM_ENDSESSION to
// the tray's window (console control events do not reach a program that
// has windows), which waits for sampling to stop on every CNC.

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"log"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	user32   = windows.NewLazySystemDLL("user32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")

	procAttachConsole            = kernel32.NewProc("AttachConsole")
	procGetConsoleWindow         = kernel32.NewProc("GetConsoleWindow")
	procRegisterClassExW         = user32.NewProc("RegisterClassExW")
	procCreateWindowExW          = user32.NewProc("CreateWindowExW")
	procDefWindowProcW           = user32.NewProc("DefWindowProcW")
	procDestroyWindow            = user32.NewProc("DestroyWindow")
	procGetMessageW              = user32.NewProc("GetMessageW")
	procTranslateMessage         = user32.NewProc("TranslateMessage")
	procDispatchMessageW         = user32.NewProc("DispatchMessageW")
	procPostMessageW             = user32.NewProc("PostMessageW")
	procPostQuitMessage          = user32.NewProc("PostQuitMessage")
	procRegisterWindowMessageW   = user32.NewProc("RegisterWindowMessageW")
	procCreatePopupMenu          = user32.NewProc("CreatePopupMenu")
	procAppendMenuW              = user32.NewProc("AppendMenuW")
	procSetMenuDefaultItem       = user32.NewProc("SetMenuDefaultItem")
	procTrackPopupMenu           = user32.NewProc("TrackPopupMenu")
	procDestroyMenu              = user32.NewProc("DestroyMenu")
	procSetForegroundWindow      = user32.NewProc("SetForegroundWindow")
	procGetCursorPos             = user32.NewProc("GetCursorPos")
	procSetTimer                 = user32.NewProc("SetTimer")
	procGetSystemMetrics         = user32.NewProc("GetSystemMetrics")
	procCreateIconFromResourceEx = user32.NewProc("CreateIconFromResourceEx")
	procDestroyIcon              = user32.NewProc("DestroyIcon")
	procShellNotifyIconW         = shell32.NewProc("Shell_NotifyIconW")
)

// console: whether this process writes to a console window. noConsole: the
// windowsgui build started from Explorer or a shortcut, with none to show
// anything in.
var console, noConsole bool

// earlyLog holds the log lines written before the log file is open (the
// settings and data folder are known only then), for the file to start
// with them; a console shows them at once as well.
var earlyLog struct {
	sync.Mutex
	buf bytes.Buffer
}

func (w *earlyWriter) Write(p []byte) (int, error) {
	earlyLog.Lock()
	defer earlyLog.Unlock()
	return earlyLog.buf.Write(p)
}

type earlyWriter struct{}

func init() {
	if h, _, _ := procGetConsoleWindow.Call(); h != 0 {
		console = true // a console build (go run): doubleClicked stays a guess from the arguments
		log.SetOutput(io.MultiWriter(os.Stderr, &earlyWriter{}))
		return
	}
	// the windowsgui build: started from a terminal, write there too;
	// started from Explorer, nowhere to write until the log file opens
	const attachParentProcess = ^uintptr(0)
	if r, _, _ := procAttachConsole.Call(attachParentProcess); r != 0 {
		if f, err := os.OpenFile("CONOUT$", os.O_WRONLY, 0); err == nil {
			os.Stdout, os.Stderr = f, f
			console = true
		}
	}
	noConsole = !console
	doubleClicked = noConsole
	if console {
		log.SetOutput(io.MultiWriter(os.Stderr, &earlyWriter{}))
	} else {
		log.SetOutput(&earlyWriter{})
	}
}

// logToFile sends the log to sdt-lab.log in the data folder as well (only
// there without a console), with what was logged before; the file moves to
// sdt-lab.log.1 past 5 MB. It returns the file's path ("" if it cannot open).
func logToFile(dataDir string) string {
	path := filepath.Join(dataDir, "sdt-lab.log")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		log.Printf("log file: %v", err)
		return ""
	}
	if fi, err := os.Stat(path); err == nil && fi.Size() > 5<<20 {
		_ = os.Rename(path, path+".1")
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		log.Printf("log file: %v", err)
		return ""
	}
	earlyLog.Lock()
	_, _ = f.Write(earlyLog.buf.Bytes())
	earlyLog.buf.Reset()
	earlyLog.Unlock()
	if console {
		log.SetOutput(io.MultiWriter(os.Stderr, f))
	} else {
		log.SetOutput(f)
	}
	return path
}

// alert shows a startup error in a message box when there is no console to
// show it in, and reports whether it did.
func alert(msg string) bool {
	if !noConsole {
		return false
	}
	text, _ := windows.UTF16PtrFromString(msg)
	title, _ := windows.UTF16PtrFromString("sdt-lab")
	_, _ = windows.MessageBox(0, text, title, windows.MB_OK|windows.MB_ICONERROR|windows.MB_SETFOREGROUND)
	return true
}

// trayConfig is what the tray icon shows and does.
type trayConfig struct {
	url     string        // the page, for the "open" items
	logFile string        // "" if there is none
	dataDir string        //
	active  func() int    // machines sampling now
	quit    func()        // begins a clean stop (ends main's context)
	stopped chan struct{} // closed once sampling is stopped on every CNC
	welcome bool          // a balloon saying where sdt-lab went (started from Explorer)
}

type tray struct {
	cfg      trayConfig
	hwnd     uintptr
	icon     uintptr
	taskbar  uint32 // "TaskbarCreated": Explorer restarted, the icon must be added again
	quitting bool
	done     chan struct{} // the message loop has ended
}

const (
	wmDestroy         = 0x0002
	wmClose           = 0x0010
	wmQueryEndSession = 0x0011
	wmEndSession      = 0x0016
	wmTimer           = 0x0113
	wmLButtonDblClk   = 0x0203
	wmRButtonUp       = 0x0205
	wmApp             = 0x8000
	wmTrayIcon        = wmApp + 1
	wmTrayClose       = wmApp + 2

	nimAdd    = 0
	nimModify = 1
	nimDelete = 2
	nifMesg   = 0x01
	nifIcon   = 0x02
	nifTip    = 0x04
	nifInfo   = 0x10
	niifInfo  = 0x01

	mfString    = 0x0000
	mfSeparator = 0x0800

	tpmRightButton = 0x0002
	tpmBottomAlign = 0x0020
	tpmNoNotify    = 0x0080
	tpmReturnCmd   = 0x0100

	idYes = 6 // MessageBox's answer
)

// the tray menu's items
const (
	cmdOpen = iota + 1
	cmdSampling
	cmdHMI
	cmdLog
	cmdData
	cmdQuit
)

// notifyIconData is NOTIFYICONDATAW.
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
	GuidItem         windows.GUID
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

// startTray puts sdt-lab's icon in the notification area and runs its
// window's messages on a thread of their own. It returns nil if that fails
// (sdt-lab goes on without it).
func startTray(cfg trayConfig) *tray {
	t := &tray{cfg: cfg, done: make(chan struct{})}
	ready := make(chan bool)
	go t.run(ready)
	if !<-ready {
		return nil
	}
	return t
}

// the one tray of the process, for the window procedure
var theTray *tray

func (t *tray) run(ready chan<- bool) {
	runtime.LockOSThread() // a window belongs to the thread that made it
	defer close(t.done)
	var inst windows.Handle
	_ = windows.GetModuleHandleEx(0, nil, &inst)
	class, _ := windows.UTF16PtrFromString("sdtLabTray")
	wc := wndClassEx{LpfnWndProc: windows.NewCallback(trayProc), HInstance: uintptr(inst), LpszClassName: class}
	wc.CbSize = uint32(unsafe.Sizeof(wc))
	if r, _, err := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		log.Printf("tray: RegisterClassEx: %v", err)
		ready <- false
		return
	}
	theTray = t
	// a hidden top-level window: it gets the tray's clicks and, unlike a
	// message-only window, the session's end
	title, _ := windows.UTF16PtrFromString("sdt-lab")
	hwnd, _, err := procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)),
		0, 0, 0, 0, 0, 0, 0, uintptr(inst), 0)
	if hwnd == 0 {
		log.Printf("tray: CreateWindowEx: %v", err)
		ready <- false
		return
	}
	t.hwnd = hwnd
	tb, _ := windows.UTF16PtrFromString("TaskbarCreated")
	r, _, _ := procRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(tb)))
	t.taskbar = uint32(r)
	const smCxSmIcon = 49
	size, _, _ := procGetSystemMetrics.Call(smCxSmIcon)
	t.icon = makeIcon(int(max(size, 16)))
	if !t.add() {
		ready <- false
		return
	}
	if t.cfg.welcome {
		t.balloon("sdt-lab", "알림 영역에서 실행 중입니다. 아이콘을 두 번 누르면 열리고, 오른쪽 메뉴에서 끕니다.")
	}
	_, _, _ = procSetTimer.Call(hwnd, 1, 2000, 0) // the tooltip's sampling count
	ready <- true

	var m msg
	for {
		r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		_, _, _ = procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		_, _, _ = procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
	if t.icon != 0 {
		_, _, _ = procDestroyIcon.Call(t.icon)
	}
}

func (t *tray) data(flags uint32) *notifyIconData {
	nid := &notifyIconData{HWnd: t.hwnd, UID: 1, UFlags: flags, UCallbackMessage: wmTrayIcon, HIcon: t.icon}
	nid.CbSize = uint32(unsafe.Sizeof(*nid))
	return nid
}

func (t *tray) add() bool {
	nid := t.data(nifMesg | nifIcon | nifTip)
	copy(nid.SzTip[:127], windows.StringToUTF16(t.tip()))
	if r, _, err := procShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(nid))); r == 0 {
		log.Printf("tray: Shell_NotifyIcon: %v", err)
		return false
	}
	return true
}

func (t *tray) tip() string {
	if t.quitting {
		return "sdt-lab: 수집을 멈추고 끄는 중"
	}
	state := "수집 없음"
	if n := t.cfg.active(); n > 0 {
		state = fmt.Sprintf("수집 중 %d대", n)
	}
	return fmt.Sprintf("sdt-lab %s · %s\n%s", version, state, t.cfg.url)
}

func (t *tray) setTip() {
	nid := t.data(nifTip)
	copy(nid.SzTip[:127], windows.StringToUTF16(t.tip()))
	_, _, _ = procShellNotifyIconW.Call(nimModify, uintptr(unsafe.Pointer(nid)))
}

func (t *tray) balloon(title, text string) {
	nid := t.data(nifInfo)
	copy(nid.SzInfoTitle[:63], windows.StringToUTF16(title))
	copy(nid.SzInfo[:255], windows.StringToUTF16(text))
	nid.DwInfoFlags = niifInfo
	_, _, _ = procShellNotifyIconW.Call(nimModify, uintptr(unsafe.Pointer(nid)))
}

// close takes the icon away once sdt-lab has stopped.
func (t *tray) close() {
	if t == nil {
		return
	}
	_, _, _ = procPostMessageW.Call(t.hwnd, wmTrayClose, 0, 0)
	select {
	case <-t.done:
	case <-time.After(2 * time.Second):
	}
}

// stop asks main to stop, once.
func (t *tray) stop() {
	if !t.quitting {
		t.quitting = true
		t.setTip()
		t.cfg.quit()
	}
}

func trayProc(hwnd, message, wParam, lParam uintptr) uintptr {
	t := theTray
	if t == nil || t.hwnd == 0 { // still being made
		r, _, _ := procDefWindowProcW.Call(hwnd, message, wParam, lParam)
		return r
	}
	switch uint32(message) {
	case wmTrayIcon:
		switch uint32(lParam) {
		case wmLButtonDblClk:
			openBrowser(t.cfg.url)
		case wmRButtonUp:
			t.menu()
		}
		return 0
	case wmTimer:
		t.setTip()
		return 0
	case wmQueryEndSession:
		return 1 // yes: sdt-lab stops sampling when the session ends
	case wmEndSession:
		if wParam != 0 {
			// Windows may end the process once this returns: stop sampling
			// on every CNC first (an extended sampling left running stays
			// stuck on a real CNC until it is switched off)
			log.Printf("the Windows session is ending: stopping")
			t.stop()
			select {
			case <-t.cfg.stopped:
			case <-time.After(4500 * time.Millisecond):
			}
		}
		return 0
	case wmClose:
		t.stop() // not destroyed here: main closes the tray once it has stopped
		return 0
	case wmTrayClose:
		nid := t.data(0)
		_, _, _ = procShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(nid)))
		_, _, _ = procDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		_, _, _ = procPostQuitMessage.Call(0)
		return 0
	}
	if t.taskbar != 0 && uint32(message) == t.taskbar {
		t.add()
		return 0
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, message, wParam, lParam)
	return r
}

func (t *tray) menu() {
	m, _, _ := procCreatePopupMenu.Call()
	if m == 0 {
		return
	}
	defer procDestroyMenu.Call(m)
	item := func(id int, text string) {
		s, _ := windows.UTF16PtrFromString(text)
		_, _, _ = procAppendMenuW.Call(m, mfString, uintptr(id), uintptr(unsafe.Pointer(s)))
	}
	sep := func() { _, _, _ = procAppendMenuW.Call(m, mfSeparator, 0, 0) }
	item(cmdOpen, "sdt-lab 열기")
	item(cmdSampling, "시계열 수집")
	item(cmdHMI, "HMI 화면")
	sep()
	if t.cfg.logFile != "" {
		item(cmdLog, "로그 보기")
	}
	item(cmdData, "데이터 폴더 열기")
	sep()
	item(cmdQuit, "종료")
	_, _, _ = procSetMenuDefaultItem.Call(m, cmdOpen, 0)

	var pt struct{ X, Y int32 }
	_, _, _ = procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	_, _, _ = procSetForegroundWindow.Call(t.hwnd) // or the menu does not close when clicked away
	cmd, _, _ := procTrackPopupMenu.Call(m, tpmRightButton|tpmBottomAlign|tpmNoNotify|tpmReturnCmd,
		uintptr(pt.X), uintptr(pt.Y), 0, t.hwnd, 0)
	_, _, _ = procPostMessageW.Call(t.hwnd, 0, 0, 0) // WM_NULL, as the documentation of TrackPopupMenu asks
	switch int(cmd) {
	case cmdOpen:
		openBrowser(t.cfg.url)
	case cmdSampling:
		openBrowser(t.cfg.url + "sampling")
	case cmdHMI:
		openBrowser(t.cfg.url + "hmi")
	case cmdLog:
		openBrowser(t.cfg.logFile)
	case cmdData:
		openBrowser(t.cfg.dataDir)
	case cmdQuit:
		if n := t.cfg.active(); n > 0 {
			text, _ := windows.UTF16PtrFromString(fmt.Sprintf("수집 중인 기계가 %d대 있습니다.\n수집을 멈추고 sdt-lab을 끌까요?", n))
			title, _ := windows.UTF16PtrFromString("sdt-lab")
			r, _ := windows.MessageBox(windows.HWND(t.hwnd), text, title, windows.MB_YESNO|windows.MB_ICONQUESTION|windows.MB_SETFOREGROUND)
			if r != idYes {
				return
			}
		}
		log.Printf("quit from the tray icon")
		t.stop()
	}
}

// makeIcon draws sdt-lab's tray icon, a waveform on a rounded square, as
// an icon of size×size pixels (an HICON made from PNG data).
func makeIcon(size int) uintptr {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	bg := color.NRGBA{0x0f, 0x76, 0x6e, 0xff} // teal
	fg := color.NRGBA{0xff, 0xff, 0xff, 0xff}
	r := float64(size) / 5 // corner radius
	inside := func(x, y float64) bool {
		cx := math.Max(r, math.Min(float64(size)-r, x))
		cy := math.Max(r, math.Min(float64(size)-r, y))
		return (x-cx)*(x-cx)+(y-cy)*(y-cy) <= r*r
	}
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			if inside(float64(x)+0.5, float64(y)+0.5) {
				img.SetNRGBA(x, y, bg)
			}
		}
	}
	// one and a half periods of a sine, as thick as an eighth of the icon
	pad, thick := float64(size)*0.16, math.Max(1, float64(size)/8)
	w, mid, amp := float64(size)-2*pad, float64(size)/2, float64(size)*0.24
	for i := 0; i <= size*8; i++ {
		x := pad + w*float64(i)/float64(size*8)
		y := mid - amp*math.Sin(3*math.Pi*(x-pad)/w)
		for dy := -thick / 2; dy <= thick/2; dy += 0.5 {
			for dx := -thick / 2; dx <= thick/2; dx += 0.5 {
				px, py := int(x+dx), int(y+dy)
				if px >= 0 && py >= 0 && px < size && py < size && dx*dx+dy*dy <= thick*thick/4 {
					img.SetNRGBA(px, py, fg)
				}
			}
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		return 0
	}
	data := b.Bytes()
	const lrDefaultColor = 0
	h, _, _ := procCreateIconFromResourceEx.Call(uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)), 1, 0x00030000,
		uintptr(size), uintptr(size), lrDefaultColor)
	runtime.KeepAlive(data)
	return h
}
