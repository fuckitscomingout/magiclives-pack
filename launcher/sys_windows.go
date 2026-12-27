package main

import (
	"os"
	"os/exec"
	"path/filepath"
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

func startPrism(lay layout, args ...string) error {
	cmd := exec.Command(lay.PrismExe, args...)
	cmd.Dir = lay.PrismDir
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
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
