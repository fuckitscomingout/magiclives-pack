package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
	"golang.org/x/sys/windows"
)

func openWindow(u *ui, title string, w, h int) {
	lay := getLayout()
	os.MkdirAll(lay.Root, 0o755)
	if os.Getenv("ML_NO_WEBVIEW2") == "" {
		wv := webview2.NewWithOptions(webview2.WebViewOptions{
			DataPath:  filepath.Join(lay.Root, "webview"),
			AutoFocus: true,
			WindowOptions: webview2.WindowOptions{
				Title: title, Width: uint(w), Height: uint(h), IconId: 1, Center: true,
			},
		})
		if wv != nil {
			go func() { <-u.quit; wv.Dispatch(func() { wv.Terminate() }) }()
			wv.Navigate(u.url)
			wv.Run()
			wv.Destroy()
			u.close()
			return
		}
	}
	// no WebView2: an Edge app window, then the default browser
	for _, base := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles")} {
		edge := filepath.Join(base, "Microsoft", "Edge", "Application", "msedge.exe")
		if base == "" || !fileExists(edge) {
			continue
		}
		cmd := exec.Command(edge, "--app="+u.url, fmt.Sprintf("--window-size=%d,%d", w, h), "--no-first-run",
			"--no-default-browser-check", "--user-data-dir="+filepath.Join(lay.Root, "webview", "edge"))
		if cmd.Start() == nil {
			go u.watchHeartbeat()
			<-u.quit
			return
		}
	}
	openURL(u.url)
	go u.watchHeartbeat()
	select {
	case <-u.quit:
	case <-time.After(2 * time.Hour):
	}
}

func uiFatal(msg string) {
	t, _ := syscall.UTF16PtrFromString("FleshCraft")
	m, _ := syscall.UTF16PtrFromString(msg)
	windows.NewLazySystemDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), 0x10)
}
