package main

import (
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

func getLayout() layout {
	if own := os.Getenv("ML_ROOT"); own != "" {
		return windowsLayout("", own)
	}
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		h, _ := os.UserHomeDir()
		base = filepath.Join(h, "AppData", "Local")
	}
	lay := windowsLayout(base, "")
	if shared := os.Getenv("ProgramData"); shared != "" && !javaCanRead(base) && !fileExists(filepath.Join(lay.MC, "saves")) {
		if dir, err := privateFolder(shared); err == nil {
			return windowsLayout("", dir) // no worlds yet, so the game never ran in the player's own folder
		}
	}
	return lay
}

// privateFolder gives the player a folder in ProgramData, like MagicLives-1001. Everybody who uses the computer may look
// into ProgramData, but nobody else into this folder: Prism keeps the keys to the player's account there.
func privateFolder(shared string) (string, error) {
	me, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return "", err
	}
	id := me.User.Sid.String()
	dir := filepath.Join(shared, "MagicLives"+id[strings.LastIndex(id, "-"):])
	name, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return "", err
	}
	const all = "A;OICI;FA;;;"
	lock, err := windows.SecurityDescriptorFromString("D:P(" + all + id + ")(" + all + "SY)(" + all + "BA)") // the player, Windows itself, administrators
	if err != nil {
		return "", err
	}
	how := windows.SecurityAttributes{SecurityDescriptor: lock}
	how.Length = uint32(unsafe.Sizeof(how))
	err = windows.CreateDirectory(name, &how)
	if err == windows.ERROR_ALREADY_EXISTS && isMine(dir, me.User.Sid) {
		err = nil
	}
	return dir, err
}

// isMine says whether a folder was made by this player or an administrator. Everybody may make folders in ProgramData,
// so one with the right name could be somebody else's, or a link to a place that everybody can read.
func isMine(dir string, me *windows.SID) bool {
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() {
		return false
	}
	about, err := windows.GetNamedSecurityInfo(dir, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION)
	if err != nil {
		return false
	}
	owner, _, err := about.Owner()
	return err == nil && owner != nil && (owner.Equals(me) || owner.IsWellKnown(windows.WinBuiltinAdministratorsSid))
}

// javaCanRead says whether Java 17 can run from this folder. It knows only the letters of the alphabet that Windows is
// set to: a Russian user name on an English Windows stops it before it says a word.
func javaCanRead(dir string) bool {
	text, err := windows.UTF16FromString(dir)
	if err != nil {
		return true
	}
	// Windows may give a short form without such letters, like C:\Users\E431~1. Java looks up the real name behind it.
	long := make([]uint16, windows.MAX_LONG_PATH)
	if n, err := windows.GetLongPathName(&text[0], &long[0], uint32(len(long))); err == nil && int(n) < len(long) {
		text = long[:n+1]
	}
	var lost uint32
	const ansi, exactly = 0, 0x400 // CP_ACP, WC_NO_BEST_FIT_CHARS
	windows.NewLazySystemDLL("kernel32.dll").NewProc("WideCharToMultiByte").Call(ansi, exactly, uintptr(unsafe.Pointer(&text[0])), uintptr(len(text)), 0, 0, 0, uintptr(unsafe.Pointer(&lost)))
	return lost == 0
}
