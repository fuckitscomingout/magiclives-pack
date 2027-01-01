package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

type memStatusEx struct {
	Length, MemoryLoad                                               uint32
	TotalPhys, AvailPhys, TotalPageFile, AvailPageFile, TotalVirtual uint64
	AvailVirtual, AvailExtendedVirtual                               uint64
}

func launcherFolder() string { exe, _ := os.Executable(); return filepath.Dir(exe) }

func totalRAMMB() int {
	var m memStatusEx
	m.Length = uint32(unsafe.Sizeof(m))
	proc := windows.NewLazySystemDLL("kernel32.dll").NewProc("GlobalMemoryStatusEx")
	if r, _, _ := proc.Call(uintptr(unsafe.Pointer(&m))); r == 0 {
		return 8192
	}
	return int(m.TotalPhys / (1 << 20))
}

func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
}

// processes lists our own Prism and the Java it started, by where their programs are on the disk.
func processes(lay layout) (list []process) {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil
	}
	defer windows.CloseHandle(snap)
	var pe windows.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	folder, java := strings.ToLower(filepath.Clean(lay.PrismDir))+`\`, strings.ToLower(filepath.Clean(findJava(lay)))
	ours, parents := map[int]bool{}, []int{}
	for err = windows.Process32First(snap, &pe); err == nil; err = windows.Process32Next(snap, &pe) {
		name := strings.ToLower(windows.UTF16ToString(pe.ExeFile[:]))
		if name != "prismlauncher.exe" && name != "javaw.exe" && name != "java.exe" {
			continue
		}
		h, e := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pe.ProcessID)
		if e != nil {
			continue
		}
		buf := make([]uint16, windows.MAX_LONG_PATH)
		n := uint32(len(buf))
		e = windows.QueryFullProcessImageName(h, 0, &buf[0], &n)
		line := commandLine(h)
		windows.CloseHandle(h)
		if at := strings.ToLower(windows.UTF16ToString(buf[:n])); e == nil && (strings.HasPrefix(at, folder) || at == java) {
			p := process{pid: int(pe.ProcessID), game: name != "prismlauncher.exe", ours: isOurs(lay, line) || line == ""}
			list, parents, ours[p.pid] = append(list, p), append(parents, int(pe.ParentProcessID)), p.ours
		}
	}
	for i := range list { // Java gets the folder in a short form when its name has unusual letters; then its parent tells
		list[i].ours = list[i].ours || list[i].game && ours[parents[i]]
	}
	return list
}

// commandLine asks Windows how a program was started.
func commandLine(h windows.Handle) string {
	var n uint32
	windows.NtQueryInformationProcess(h, windows.ProcessCommandLineInformation, nil, 0, &n) // only how long it is
	if n == 0 {
		return ""
	}
	buf := make([]byte, n)
	if windows.NtQueryInformationProcess(h, windows.ProcessCommandLineInformation, unsafe.Pointer(&buf[0]), n, &n) != nil {
		return ""
	}
	return (*windows.NTUnicodeString)(unsafe.Pointer(&buf[0])).String()
}

// startPrism starts Prism. When it only starts the game, its first window stays small in the taskbar: that is always
// its "please wait" box, which would lie over the loading screen. Windows after that one, like an error, open normally.
func startPrism(lay layout, args ...string) error {
	exe, err := windows.UTF16PtrFromString(lay.PrismExe)
	if err != nil {
		return err
	}
	line, err := windows.UTF16PtrFromString(windows.ComposeCommandLine(append([]string{lay.PrismExe}, args...)))
	if err != nil {
		return err
	}
	if !javaCanRead(os.TempDir()) { // Java unpacks parts of the game there, and then has to load them from there
		temp := filepath.Join(lay.Root, "temp")
		os.MkdirAll(temp, 0o755)
		os.Setenv("TEMP", temp)
		os.Setenv("TMP", temp)
	}
	dir, _ := windows.UTF16PtrFromString(lay.PrismDir)
	how := windows.StartupInfo{Cb: uint32(unsafe.Sizeof(windows.StartupInfo{}))}
	if slices.Contains(args, "--launch") {
		how.Flags, how.ShowWindow = windows.STARTF_USESHOWWINDOW, windows.SW_SHOWMINNOACTIVE
	}
	var p windows.ProcessInformation
	if err := windows.CreateProcess(exe, line, nil, nil, false, 0, nil, dir, &how, &p); err != nil {
		return err
	}
	if how.Flags == 0 {
		go raisePrism(lay)
	}
	windows.CloseHandle(p.Thread)
	return windows.CloseHandle(p.Process)
}

// raisePrism waits for Prism's window. Windows may open it behind ours, when that one belongs to a browser.
func raisePrism(lay layout) {
	for i := 0; i < 100; i++ {
		if len(openWindows(lay, false, "")) > 0 {
			showPrism(lay)
			return
		}
		time.Sleep(150 * time.Millisecond)
	}
}

// openWindows lists what the game, or Prism, has on the screen. An empty kind means every kind of window.
func openWindows(lay layout, game bool, kind string) (list []uintptr) {
	ours := map[uint32]bool{}
	for _, p := range processes(lay) {
		ours[uint32(p.pid)] = p.game == game && (p.ours || !game) // the player may have opened Prism for the account
	}
	var class *uint16
	if kind != "" {
		class, _ = windows.UTF16PtrFromString(kind)
	}
	next := func(after uintptr) uintptr {
		return call(user32, "FindWindowExW", 0, after, uintptr(unsafe.Pointer(class)), 0)
	}
	for w := next(0); w != 0; w = next(w) {
		var pid uint32
		call(user32, "GetWindowThreadProcessId", w, uintptr(unsafe.Pointer(&pid)))
		if ours[pid] && call(user32, "IsWindowVisible", w) != 0 {
			list = append(list, w)
		}
	}
	return list
}

// javaBox tells whether Java shows an error box of its own. It does that when it cannot start, for example with too
// much memory, and then waits for the player's OK instead of ending.
func javaBox(lay layout) bool { return len(openWindows(lay, true, "#32770")) > 0 }

// showPrism brings Prism's windows to the front, also the one that was started small.
func showPrism(lay layout) {
	for _, w := range openWindows(lay, false, "") {
		if call(user32, "IsIconic", w) != 0 {
			call(user32, "ShowWindow", w, windows.SW_RESTORE)
		}
		// Windows only lets the program in front hand over the keyboard. Being on top for a moment is always allowed
		const stay = 0x13 // do not move it, change its size or take the keyboard
		call(user32, "SetWindowPos", w, ^uintptr(0), 0, 0, 0, 0, stay)
		call(user32, "SetWindowPos", w, ^uintptr(1), 0, 0, 0, 0, stay)
		call(user32, "SetForegroundWindow", w)
	}
}

func copyToClipboard(text string) error {
	cmd := exec.Command("powershell.exe", "-NoProfile", "-Command", "[Console]::InputEncoding=[Text.Encoding]::UTF8;[Console]::In.ReadToEnd() | Set-Clipboard")
	hideWindow(cmd)
	cmd.Stdin = strings.NewReader(text)
	return cmd.Run()
}

func openFolder(p string) error {
	return exec.Command(filepath.Join(os.Getenv("SystemRoot"), "explorer.exe"), p).Start()
}
