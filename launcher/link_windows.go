package main

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"unicode/utf16"

	"golang.org/x/sys/windows"
)

// makeLink makes an NTFS junction, the kind of folder link that needs no administrator rights.
func makeLink(to, at string) error {
	to, err := filepath.Abs(to)
	if err != nil {
		return err
	}
	if err := os.Mkdir(at, 0o755); err != nil {
		return err
	}
	if err := setJunction(to, at); err != nil {
		os.Remove(at)
		return err
	}
	if _, err := os.Stat(at); err != nil {
		os.Remove(at)
		return fmt.Errorf("the link does not lead to %s: %w", to, err)
	}
	return nil
}

func setJunction(to, at string) error {
	p, err := windows.UTF16PtrFromString(at)
	if err != nil {
		return err
	}
	h, err := windows.CreateFile(p, windows.GENERIC_WRITE, 0, nil, windows.OPEN_EXISTING,
		windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(h)

	// REPARSE_DATA_BUFFER for a mount point: a header, then the real name and the name to show, each ended by a zero
	real, show := utf16.Encode([]rune(`\??\`+to)), utf16.Encode([]rune(to))
	var names []byte
	for _, s := range [][]uint16{real, show} {
		for _, c := range append(s, 0) {
			names = binary.LittleEndian.AppendUint16(names, c)
		}
	}
	buf := binary.LittleEndian.AppendUint32(nil, windows.IO_REPARSE_TAG_MOUNT_POINT)
	for _, v := range []int{8 + len(names), 0, 0, 2 * len(real), 2 * (len(real) + 1), 2 * len(show)} {
		buf = binary.LittleEndian.AppendUint16(buf, uint16(v))
	}
	buf = append(buf, names...)
	var n uint32
	return windows.DeviceIoControl(h, windows.FSCTL_SET_REPARSE_POINT, &buf[0], uint32(len(buf)), nil, 0, &n, nil)
}
