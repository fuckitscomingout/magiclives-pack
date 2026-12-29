package main

import (
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// This is the only file of the launcher that may use the internet (TestNoNetworkCode checks that), and only install calls
// it. Complementary Reimagined may not be handed out as a file of ours: its license (1.8, section 1.2) wants modpacks to
// bring it through Modrinth. So the kit only says where Modrinth has it, and each computer fetches its own original.

// download is a file the kit does not contain, only its place on Modrinth.
type download struct {
	Path   string `json:"path"` // in the game folder
	Name   string `json:"name"`
	URL    string `json:"url"`
	SHA512 string `json:"sha512"`
}

var (
	modrinth  = "https://cdn.modrinth.com/" // nothing is fetched from anywhere else
	fetchTime = 30 * time.Second            // for the whole file, which has less than 1 MB
)

const fetchMost = 32 << 20

// fetchAll gets the kit's downloads. A shader is a nicety: without it the install is still complete, so nothing here is an
// error. The game then runs without a shader until the file is there. A file with that name that is already there stays.
func (l *launcher) fetchAll(files []download) {
	for _, d := range files {
		dest := filepath.Join(l.lay.MC, filepath.FromSlash(d.Path))
		if fileExists(dest) {
			continue
		}
		l.progress(98, "Fetching the shader", d.Name)
		if err := fetch(d, dest); err != nil {
			l.say("   " + d.Name + " could not be downloaded, so the game starts without it: " + err.Error())
			continue
		}
		l.say("   downloaded " + path.Base(d.Path) + " from Modrinth")
	}
}

func fetch(d download, dest string) error {
	if !strings.HasPrefix(d.URL, modrinth) {
		return errors.New("its address is not on Modrinth")
	}
	c := http.Client{Timeout: fetchTime, CheckRedirect: func(r *http.Request, _ []*http.Request) error {
		if !strings.HasPrefix(r.URL.String(), modrinth) {
			return errors.New("Modrinth sent us to another address")
		}
		return nil
	}}
	req, err := http.NewRequest("GET", d.URL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "FleshCraft-Launcher/"+launcherVersion)
	r, err := c.Do(req)
	if err != nil {
		return err
	}
	defer r.Body.Close()
	if r.StatusCode != http.StatusOK {
		return fmt.Errorf("Modrinth answered %s", r.Status)
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	sum := sha512.New()
	defer os.Remove(dest + ".new")
	if err := writeFrom(dest+".new", io.TeeReader(io.LimitReader(r.Body, fetchMost), sum), 0o644); err != nil {
		return err
	}
	if !strings.EqualFold(hex.EncodeToString(sum.Sum(nil)), d.SHA512) {
		return errors.New("what arrived is not the original file")
	}
	return os.Rename(dest+".new", dest)
}
