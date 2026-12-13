package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"strings"
)

// binFromZip pulls the program out of FleshCraft-Setup-Mac.zip ("FleshCraft Setup.app/Contents/MacOS/...").
func binFromZip(zipBytes []byte) ([]byte, error) {
	zr, err := zip.NewReader(bytes.NewReader(zipBytes), int64(len(zipBytes)))
	if err != nil {
		return nil, err
	}
	for _, f := range zr.File {
		if strings.Contains(f.Name, ".app/Contents/MacOS/") && !f.FileInfo().IsDir() && f.Mode()&0o111 != 0 {
			rc, err := f.Open()
			if err != nil {
				return nil, err
			}
			defer rc.Close()
			return io.ReadAll(rc)
		}
	}
	return nil, fmt.Errorf("no program in the update zip")
}
