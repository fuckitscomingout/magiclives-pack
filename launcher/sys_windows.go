package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

type memStatusEx struct {
	Length, MemoryLoad                                               uint32
	TotalPhys, AvailPhys, TotalPageFile, AvailPageFile, TotalVirtual uint64
	AvailVirtual, AvailExtendedVirtual                               uint64
}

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
		windows.CloseHandle(h)
		if at := strings.ToLower(windows.UTF16ToString(buf[:n])); e == nil && (strings.HasPrefix(at, folder) || at == java) {
			list = append(list, process{int(pe.ProcessID), name != "prismlauncher.exe"})
		}
	}
	return list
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
	dir, _ := windows.UTF16PtrFromString(lay.PrismDir)
	how := windows.StartupInfo{Cb: uint32(unsafe.Sizeof(windows.StartupInfo{}))}
	if slices.Contains(args, "--launch") {
		how.Flags, how.ShowWindow = windows.STARTF_USESHOWWINDOW, windows.SW_SHOWMINNOACTIVE
	}
	var p windows.ProcessInformation
	if err := windows.CreateProcess(exe, line, nil, nil, false, 0, nil, dir, &how, &p); err != nil {
		return err
	}
	windows.CloseHandle(p.Thread)
	return windows.CloseHandle(p.Process)
}

// showPrism brings Prism's windows to the front, also the one that was started small.
func showPrism(lay layout) {
	ours := map[uint32]bool{}
	for _, p := range processes(lay) {
		ours[uint32(p.pid)] = !p.game
	}
	call(user32, "EnumWindows", windows.NewCallback(func(hwnd, _ uintptr) uintptr {
		var pid uint32
		call(user32, "GetWindowThreadProcessId", hwnd, uintptr(unsafe.Pointer(&pid)))
		if ours[pid] && call(user32, "IsWindowVisible", hwnd) != 0 {
			if call(user32, "IsIconic", hwnd) != 0 {
				call(user32, "ShowWindow", hwnd, windows.SW_RESTORE)
			}
			call(user32, "SetForegroundWindow", hwnd)
		}
		return 1
	}), 0)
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
