package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

var httpClient = &http.Client{Timeout: 0}

func userAgent() string { return "FleshCraft-Launcher/" + launcherVersion }

// get fetches a small document (pack.toml, launcher.json, the GitHub API).
func get(url string) ([]byte, error) {
	c := &http.Client{Timeout: 30 * time.Second}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent())
	req.Header.Set("Cache-Control", "no-cache")
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 8<<20))
}

type progReader struct {
	r     io.Reader
	n     int64
	total int64
	cb    func(done, total int64)
	last  time.Time
}

func (p *progReader) Read(b []byte) (int, error) {
	n, err := p.r.Read(b)
	p.n += int64(n)
	if p.cb != nil && (time.Since(p.last) > 150*time.Millisecond || err == io.EOF) {
		p.last = time.Now()
		p.cb(p.n, p.total)
	}
	return n, err
}

// download saves url to dest (via dest.part), retrying a few times. wantSHA (hex) is checked when set.
func download(st *state, url, dest, wantSHA string, cb func(done, total int64)) error {
	var err error
	for try := 0; try < 3; try++ {
		if try > 0 {
			st.say(fmt.Sprintf("   (download problem, trying again: %v)", err))
			time.Sleep(time.Duration(try*2) * time.Second)
		}
		if err = downloadOnce(url, dest, wantSHA, cb); err == nil {
			return nil
		}
		if strings.Contains(err.Error(), "checksum") {
			break
		}
	}
	return err
}

func downloadOnce(url, dest, wantSHA string, cb func(done, total int64)) error {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", userAgent())
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	part := dest + ".part"
	f, err := os.Create(part)
	if err != nil {
		return err
	}
	h := sha256.New()
	pr := &progReader{r: resp.Body, total: resp.ContentLength, cb: cb}
	_, err = io.Copy(io.MultiWriter(f, h), pr)
	cerr := f.Close()
	if err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(part)
		return err
	}
	if wantSHA != "" && !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), wantSHA) {
		os.Remove(part)
		return fmt.Errorf("checksum mismatch for %s", url)
	}
	os.Remove(dest)
	return os.Rename(part, dest)
}

func fileSHA256(p string) (string, int64, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	return hex.EncodeToString(h.Sum(nil)), n, err
}

// isZip says whether p looks like a complete zip/jar.
func isZip(p string) bool {
	f, err := os.Open(p)
	if err != nil {
		return false
	}
	defer f.Close()
	b := make([]byte, 4)
	if _, err := io.ReadFull(f, b); err != nil {
		return false
	}
	return string(b) == "PK\x03\x04"
}

// friendlyMessage turns an error into a sentence for the window.
func friendlyMessage(err error) string {
	if err == nil {
		return ""
	}
	e := strings.ToLower(err.Error())
	switch {
	case strings.Contains(e, "still open") || strings.Contains(e, "in use"):
		return "Prism Launcher or the game is still open. Close it and press Try again."
	case strings.Contains(e, "no such host") || strings.Contains(e, "dial tcp") || strings.Contains(e, "timeout") ||
		strings.Contains(e, "connection") || strings.Contains(e, "http ") || strings.Contains(e, "download"):
		return "We couldn't reach the internet. Check your connection and press Try again."
	case strings.Contains(e, "permission") || strings.Contains(e, "access is denied"):
		return "Your computer didn't let us save files. Restart the computer and press Try again."
	case strings.Contains(e, "space"):
		return "Your disk is full. Free up about 2 GB and press Try again."
	}
	return "Something got in the way. Press Try again; it picks up where it stopped."
}
