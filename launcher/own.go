package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

// A download holds the launcher and its kit in one piece, so there is nothing to put next to anything
// (tools/make-downloads.py makes them):
//
//   - Windows and Linux: the kit follows the program in the same file, as a zip. The end of a zip can carry a comment,
//     and this one says how long the program in front of it is.
//   - Mac: the kit is a folder inside the app.

const ownMark = "FleshCraft kit after "

// programSize is how much of a file is the program itself, without a kit behind it.
func programSize(p string) (int64, error) {
	fi, err := os.Stat(p)
	if err != nil {
		return 0, err
	}
	if zr, err := zip.OpenReader(p); err == nil {
		defer zr.Close()
		if n, err := strconv.ParseInt(strings.TrimPrefix(zr.Comment, ownMark), 10, 64); err == nil && strings.HasPrefix(zr.Comment, ownMark) && n > 0 && n < fi.Size() {
			return n, nil
		}
	}
	return fi.Size(), nil
}

// readProgram gives the program itself, for the copy that the Desktop icon opens.
func readProgram(p string) ([]byte, error) {
	n, err := programSize(p)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, n))
}

// kitIn finds the kit in a Mac app; every other path stays as it is.
func kitIn(p string) string {
	if strings.HasSuffix(strings.TrimRight(p, "/"), ".app") {
		return filepath.Join(p, "Contents", "Resources", kitFolder)
	}
	return p
}

// ownKit is the kit that came in the same download as this program. nil means that this is the launcher alone, like the
// copy that the Desktop icon opens. It cannot change while the program runs.
var ownKit = sync.OnceValue(func() *kit {
	exe, err := os.Executable()
	if err != nil {
		return nil
	}
	p := exe
	if app, _, ok := strings.Cut(exe, ".app/Contents/MacOS/"); ok {
		p = kitIn(app + ".app")
	} else if n, err := programSize(exe); err != nil || n == fileSize(exe) {
		return nil
	}
	k, err := readKit(p)
	if err != nil {
		return nil
	}
	return k
})

func fileSize(p string) int64 {
	if fi, err := os.Stat(p); err == nil {
		return fi.Size()
	}
	return 0
}

// id tells two downloads apart that have the same version number, also when only the launcher is new.
func (k *kit) id() string {
	b, _ := json.Marshal(k.kitList)
	s := newSHA()
	s.Write(append(b, launcherVersion...))
	return s.hex()[:16]
}

// brings says whether a kit has something newer than what is installed. An older download never replaces a newer install.
func (k *kit) brings(in installed) bool {
	return k != nil && (newer(k.Version, in.Version) || !newer(in.Version, k.Version) && k.id() != in.Kit)
}

func programSum(p string) [sha256.Size]byte {
	b, _ := readProgram(p)
	return sha256.Sum256(b)
}
