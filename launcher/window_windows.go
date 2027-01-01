package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/jchv/go-webview2/pkg/edge"
	"github.com/jchv/go-webview2/webviewloader"
	"golang.org/x/sys/windows"
)

func init() { runtime.LockOSThread() } // a window belongs to the thread that made it

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")
	dwmapi   = windows.NewLazySystemDLL("dwmapi.dll")
	comdlg32 = windows.NewLazySystemDLL("comdlg32.dll")
)

// call runs a Windows function. The directive keeps Go from moving or freeing what the arguments point to meanwhile.
//
//go:uintptrescapes
func call(dll *windows.LazyDLL, name string, args ...uintptr) uintptr {
	p := dll.NewProc(name)
	if p.Find() != nil {
		return 0 // not on this version of Windows
	}
	r, _, _ := p.Call(args...)
	return r
}

var texts sync.Map // every text given to Windows stays in memory; there are only a few

func text(s string) uintptr {
	p, err := windows.UTF16PtrFromString(s)
	if err != nil {
		p = new(uint16)
	}
	kept, _ := texts.LoadOrStore(s, p)
	return uintptr(unsafe.Pointer(kept.(*uint16)))
}

type point struct{ X, Y int32 }
type rect struct{ Left, Top, Right, Bottom int32 }
type minMax struct{ Reserved, MaxSize, MaxPos, MinTrack, MaxTrack point }
type message struct {
	Hwnd    uintptr
	Message uint32
	W, L    uintptr
	Time    uint32
	Pt      point
	_       uint32
}
type windowClass struct {
	Size, Style            uint32
	Proc                   uintptr
	ClsExtra, WndExtra     int32
	Instance, Icon, Cursor uintptr
	Background             uintptr
	MenuName, ClassName    uintptr
	IconSm                 uintptr
}

const (
	wmMove, wmSize, wmActivate, wmClose, wmDestroy = 0x03, 0x05, 0x06, 0x10, 0x02
	wmGetMinMaxInfo, wmMoving, wmDpiChanged, wmApp = 0x24, 0x216, 0x2E0, 0x8000
	minimized                                      = 1
	overlappedWindow                               = 0xCF0000
	windowClassName                                = "FleshCraftLauncher"
	background                                     = 0x040207 // #070204, the page's own dark, written as Windows wants it (BGR)
	minW, minH                                     = 760, 520
)

// win is the launcher's window. There is only one.
var win struct {
	hwnd uintptr
	view *edge.Chromium
	mu   sync.Mutex
	todo []func()
}

// onWindow runs f on the window's own thread.
func onWindow(f func()) {
	win.mu.Lock()
	win.todo = append(win.todo, f)
	win.mu.Unlock()
	call(user32, "PostMessageW", win.hwnd, wmApp, 0, 0)
}

func windowProc(hwnd, msg, w, l uintptr) uintptr {
	switch msg {
	case wmSize:
		if win.view != nil && win.view.GetController() != nil {
			if w == minimized {
				win.view.Hide() // the page stops drawing until the window is back
				return 0
			}
			if shown := call(user32, "IsWindowVisible", hwnd) != 0; shown {
				win.view.Show()
			}
			win.view.Resize()
		}
		return 0
	case wmMove, wmMoving:
		if win.view != nil {
			win.view.NotifyParentWindowPositionChanged()
		}
	case wmActivate:
		if w&0xffff != 0 && win.view != nil && win.view.GetController() != nil {
			win.view.Focus()
		}
	case wmDpiChanged: // moved to a screen with another scale: Windows suggests the matching size
		r := *(**rect)(unsafe.Pointer(&l))
		call(user32, "SetWindowPos", hwnd, 0, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top), 0x14)
		return 0
	case wmGetMinMaxInfo:
		dpi := int32(max(call(user32, "GetDpiForWindow", hwnd), 96))
		(*(**minMax)(unsafe.Pointer(&l))).MinTrack = point{minW * dpi / 96, minH * dpi / 96}
		return 0
	case wmApp:
		win.mu.Lock()
		todo := win.todo
		win.todo = nil
		win.mu.Unlock()
		for _, f := range todo {
			f()
		}
		return 0
	case wmClose: // gone at once, but the page hears that nobody sees it any more and has a moment to let its hum fade
		call(user32, "ShowWindow", hwnd, 0)
		if win.view != nil && win.view.GetController() != nil {
			win.view.Hide()
		}
		time.AfterFunc(350*time.Millisecond, func() { onWindow(func() { call(user32, "DestroyWindow", hwnd) }) })
		return 0
	case wmDestroy:
		call(user32, "PostQuitMessage", 0)
		return 0
	}
	return call(user32, "DefWindowProcW", hwnd, msg, w, l)
}

// windowPlace measures the inside of our window on the screen: x, y, width, height, and 1 if it is maximized. While it is
// asked for this, the game is about to open its own window, and Windows only lets that come to the front if the program in
// front says so.
func windowPlace() []float64 {
	if win.hwnd == 0 {
		return nil
	}
	call(user32, "AllowSetForegroundWindow", 0xFFFFFFFF)
	var in rect
	var at point
	if call(user32, "GetClientRect", win.hwnd, uintptr(unsafe.Pointer(&in))) == 0 || call(user32, "ClientToScreen", win.hwnd, uintptr(unsafe.Pointer(&at))) == 0 {
		return nil
	}
	return []float64{float64(at.X), float64(at.Y), float64(in.Right), float64(in.Bottom), float64(call(user32, "IsZoomed", win.hwnd))}
}

// middle fits a window onto the screen: in the middle, and smaller when the screen is small.
func middle(w, h int32) (x, y, fitW, fitH int32) {
	area := rect{0, 0, 1280, 720}
	call(user32, "SystemParametersInfoW", 0x30, 0, uintptr(unsafe.Pointer(&area)), 0) // the screen without the taskbar
	sw, sh := area.Right-area.Left, area.Bottom-area.Top
	w, h = min(w, sw*94/100), min(h, sh) // a small screen gives all its height
	return area.Left + (sw-w)/2, area.Top + (sh-h)/2, w, h
}

// makeWindow creates the window, still hidden: the right size for the screen's scale, in the middle, dark all over.
func makeWindow() uintptr {
	var inst windows.Handle
	windows.GetModuleHandleEx(0, nil, &inst)
	const shared = 0x8040 // LR_DEFAULTSIZE | LR_SHARED
	icon := call(user32, "LoadImageW", uintptr(inst), 1, 1, 0, 0, shared)
	wc := windowClass{Proc: windows.NewCallback(windowProc), Instance: uintptr(inst), Icon: icon, IconSm: icon,
		Cursor: call(user32, "LoadCursorW", 0, 32512), Background: call(gdi32, "CreateSolidBrush", background), ClassName: text(windowClassName)}
	wc.Size = uint32(unsafe.Sizeof(wc))
	call(user32, "RegisterClassExW", uintptr(unsafe.Pointer(&wc)))

	dpi := int32(max(call(user32, "GetDpiForSystem"), 96))
	size := rect{0, 0, windowW * dpi / 96, windowH * dpi / 96}
	if call(user32, "AdjustWindowRectExForDpi", uintptr(unsafe.Pointer(&size)), overlappedWindow, 0, 0, uintptr(dpi)) == 0 {
		call(user32, "AdjustWindowRectEx", uintptr(unsafe.Pointer(&size)), overlappedWindow, 0, 0)
	}
	x, y, w, h := middle(size.Right-size.Left, size.Bottom-size.Top)
	hwnd := call(user32, "CreateWindowExW", 0, text(windowClassName), text(windowTitle), overlappedWindow,
		uintptr(x), uintptr(y), uintptr(w), uintptr(h), 0, 0, uintptr(inst), 0)
	for _, a := range [][2]uint32{{20, 1}, {35, background}, {34, background}, {36, 0xB9C9DA}} { // dark title bar; Windows 11 also takes its colours
		call(dwmapi, "DwmSetWindowAttribute", hwnd, uintptr(a[0]), uintptr(unsafe.Pointer(&a[1])), 4)
	}
	return hwnd
}

func openWindow(u *ui) {
	os.Remove(u.l.lay.Starter + ".old") // left over from an update of the copy the Desktop icon opens
	other := call(user32, "FindWindowW", text(windowClassName), 0)
	for i := 0; u.l.updated && other != 0 && i < 50; i++ { // the window of the launcher that hands over is about to close
		time.Sleep(100 * time.Millisecond)
		other = call(user32, "FindWindowW", text(windowClassName), 0)
	}
	if other != 0 {
		call(user32, "ShowWindow", other, 9) // already open: bring that window to the front instead
		call(user32, "SetForegroundWindow", other)
		return
	}
	if v, err := webviewloader.GetInstalledVersion(); err == nil && v != "" && os.Getenv("ML_NO_WEBVIEW2") == "" {
		u.l.say("Window: WebView2 " + v)
		if showWebView(u) {
			u.close()
			return
		}
	}
	openInBrowser(u)
}

func showWebView(u *ui) bool {
	os.Setenv("WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS", quoted(engineFlags)+" "+os.Getenv("ML_BROWSER_FLAGS"))
	win.hwnd = makeWindow()
	if win.hwnd == 0 {
		return false
	}
	view := edge.NewChromium()
	view.DataPath = windowDir(u.l.lay)
	view.AcceleratorKeyCallback = func(key uint) bool { // F5, Ctrl+P and the like belong to a browser, not to a launcher
		const f4 = 0x73
		ctrl := call(user32, "GetKeyState", 0x11)&0x8000 != 0
		return key >= 0x70 && key <= 0x7B && key != f4 || ctrl && key != 0x11
	}
	if !view.Embed(win.hwnd) {
		call(user32, "DestroyWindow", win.hwnd)
		return false
	}
	win.view, u.own = view, true
	if s, err := view.GetSettings(); err == nil {
		s.PutAreDefaultContextMenusEnabled(false)
		s.PutAreDevToolsEnabled(false)
		s.PutIsStatusBarEnabled(false)
		s.PutIsZoomControlEnabled(false)
		s.PutIsBuiltInErrorPageEnabled(false)
	}
	if c := view.GetController().GetICoreWebView2Controller2(); c != nil {
		c.PutDefaultBackgroundColor(edge.COREWEBVIEW2_COLOR{A: 255, R: 7, G: 2, B: 4}) // no white flash
	}
	view.Resize()
	var once sync.Once
	show := func() {
		once.Do(func() {
			call(user32, "ShowWindow", win.hwnd, 5)
			view.Show() // WebView2 was made in a hidden window and draws nothing until it is told that it can be seen
			call(user32, "SetForegroundWindow", win.hwnd)
			view.Focus()
		})
	}
	view.NavigationCompletedCallback = func(*edge.ICoreWebView2, *edge.ICoreWebView2NavigationCompletedEventArgs) { show() }
	time.AfterFunc(4*time.Second, func() { onWindow(show) })
	view.Navigate(u.url)
	go func() { <-u.quit; onWindow(func() { call(user32, "DestroyWindow", win.hwnd) }) }()

	var m message
	for int32(call(user32, "GetMessageW", uintptr(unsafe.Pointer(&m)), 0, 0, 0)) > 0 {
		call(user32, "TranslateMessage", uintptr(unsafe.Pointer(&m)))
		call(user32, "DispatchMessageW", uintptr(unsafe.Pointer(&m)))
	}
	win.hwnd = 0
	return true
}

// openInBrowser is for Windows without WebView2: an Edge window without the browser's bars, or the normal browser.
func openInBrowser(u *ui) {
	dpi := int32(max(call(user32, "GetDpiForSystem"), 96))
	x, y, w, h := middle(windowW*dpi/96, windowH*dpi/96)
	place := fmt.Sprintf("--window-position=%d,%d --window-size=%d,%d", x*96/dpi, y*96/dpi, w*96/dpi, h*96/dpi) // Edge counts without the scale
	for _, base := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles")} {
		exe := filepath.Join(base, "Microsoft", "Edge", "Application", "msedge.exe")
		if base == "" || !fileExists(exe) {
			continue
		}
		cmd := exec.Command(exe, slices.Concat(strings.Fields(place), browserFlags,
			[]string{"--app=" + u.url, "--user-data-dir=" + filepath.Join(windowDir(u.l.lay), "edge")})...)
		if cmd.Start() == nil {
			playing := u.l.onPlaying
			u.l.onPlaying = func() { gameToFront(u.l.lay); playing() }
			u.follow(cmd)
			return
		}
	}
	exec.Command("rundll32", "url.dll,FileProtocolHandler", u.url).Start()
	go u.watch()
	<-u.quit
}

// gameToFront puts the game's window in front while the player still looks at the launcher. The game tries that itself,
// but Windows only listens to the program that was used last. Here that is Edge, not the launcher.
func gameToFront(lay layout) {
	for range 30 {
		ours := call(user32, "FindWindowW", text("Chrome_WidgetWin_1"), text(windowTitle))
		if ours == 0 || ours != call(user32, "GetForegroundWindow") {
			return // the game is in front already, or the player is doing something else
		}
		if game := openWindows(lay, true, ""); len(game) > 0 {
			call(user32, "mouse_event", 0, 0, 0, 0, 0) // moves and presses nothing, but from now on the launcher counts as used last
			call(user32, "SetForegroundWindow", game[0])
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func quoted(args []string) string {
	var out []string
	for _, a := range args {
		if k, v, ok := strings.Cut(a, "="); ok && strings.Contains(v, " ") {
			a = k + `="` + v + `"`
		}
		out = append(out, a)
	}
	return strings.Join(out, " ")
}

type openFileName struct {
	Size                                           uint32
	Owner, Instance, Filter, CustomFilter          uintptr
	MaxCustFilter, FilterIndex                     uint32
	File                                           uintptr
	MaxFile                                        uint32
	FileTitle                                      uintptr
	MaxFileTitle                                   uint32
	InitialDir, Title                              uintptr
	Flags                                          uint32
	FileOffset, FileExtension                      uint16
	DefExt, CustData, Hook, TemplateName, Reserved uintptr
	DwReserved, FlagsEx                            uint32
}

// chooseFile shows the normal Windows window for opening a file.
func chooseFile() (string, error) {
	picked := make(chan string, 1)
	ask := func() {
		name := make([]uint16, 4096)
		filter := []uint16{}
		for _, s := range []string{"FleshCraft files", "FleshCraft*.exe;*.zip;fleshcraft-files.json"} {
			u, _ := windows.UTF16FromString(s)
			filter = append(filter, u...)
		}
		filter = append(filter, 0)
		o := openFileName{Owner: win.hwnd, Filter: uintptr(unsafe.Pointer(&filter[0])), File: uintptr(unsafe.Pointer(&name[0])), MaxFile: uint32(len(name)),
			Title: text("Choose the FleshCraft file you downloaded"), Flags: 0x81804 | 0x8} // must exist, no read-only box, keep the current folder
		o.Size = uint32(unsafe.Sizeof(o))
		if call(comdlg32, "GetOpenFileNameW", uintptr(unsafe.Pointer(&o))) == 0 {
			name[0] = 0
		}
		runtime.KeepAlive(filter)
		runtime.KeepAlive(name)
		picked <- windows.UTF16ToString(name)
	}
	if win.hwnd != 0 {
		onWindow(ask)
	} else {
		go func() { runtime.LockOSThread(); ask() }()
	}
	return <-picked, nil
}
