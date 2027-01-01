package main

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"path"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// The window shows a page that this program serves to itself. The address is 127.0.0.1, which never leaves the
// computer, on a port that the system picks. Two locks keep other programs and web pages out: a random key that only
// our own window is given, and a check that the request was really made to this address.

const windowTitle, windowW, windowH = "FleshCraft", 1180, 740

// rules is what the page may load: its own files from this program, and nothing else. There are no fonts among them,
// because the page draws its letters itself.
const rules = "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; " +
	"base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

// kinds is spelled out because some Windows computers have wrong file types in their registry.
var kinds = map[string]string{".html": "text/html; charset=utf-8", ".js": "text/javascript; charset=utf-8", ".css": "text/css; charset=utf-8",
	".png": "image/png", ".ico": "image/x-icon", ".txt": "text/plain; charset=utf-8", ".flac": "audio/flac"}

type ui struct {
	l     *launcher
	host  string
	key   string
	url   string
	quit  chan struct{}
	once  sync.Once
	asked atomic.Int64 // when the page last asked for the state
	files fs.FS
	own   bool // the window is our own and already dark
}

// darkPage keeps a browser's window from starting white. In our own window it would turn our dark colour into a grey.
const darkPage = `<meta name="color-scheme" content="dark">`

func (u *ui) close() { u.once.Do(func() { close(u.quit) }) }

func serveUI(l *launcher) (*ui, error) {
	files, err := fs.Sub(uiFiles, "assets/ui")
	if err != nil {
		return nil, err
	}
	ln, err := net.Listen("tcp4", "127.0.0.1:"+env("ML_UI_PORT", "0"))
	for i := 0; err != nil && l.updated && i < 20; i++ { // the launcher that started this one may still hold the port
		time.Sleep(250 * time.Millisecond)
		ln, err = net.Listen("tcp4", "127.0.0.1:"+env("ML_UI_PORT", "0"))
	}
	if err != nil {
		return nil, err
	}
	u := &ui{l: l, host: ln.Addr().String(), key: rand.Text(), quit: make(chan struct{}), files: files}
	u.url = fmt.Sprintf("http://%s/?t=%s", u.host, u.key)
	go http.Serve(ln, u)
	return u, nil
}

func (u *ui) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Content-Security-Policy", rules)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Cache-Control", "no-store")
	if r.Host != u.host {
		http.Error(w, "wrong address", http.StatusForbidden)
		return
	}
	name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	job, isJob := strings.CutPrefix(name, "do/")
	if name != "state" && !isJob {
		if name == "" {
			name = "index.html"
		}
		b, err := fs.ReadFile(u.files, name)
		if name == "icon.ico" { // a browser's window takes its icon from the page
			b, err = iconICO, nil
		}
		if err != nil || r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		if u.own {
			b = bytes.Replace(b, []byte(darkPage), nil, 1)
		}
		h.Set("Content-Type", kinds[path.Ext(name)])
		w.Write(b)
		return
	}
	if r.Header.Get("X-FleshCraft") != u.key {
		http.Error(w, "wrong key", http.StatusForbidden)
		return
	}
	h.Set("Content-Type", "application/json")
	if name == "state" {
		u.asked.Store(time.Now().UnixMilli())
		if look := r.URL.Query().Get("look"); look != "" {
			u.l.leaveNote(look)
		}
		w.Write(u.l.json())
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	if err := u.do(job, r.URL.Query().Get("v")); err != nil {
		u.l.say("\"" + job + "\" did not work: " + err.Error())
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	b, _ := json.Marshal(map[string]json.RawMessage{"state": u.l.json()})
	w.Write(b)
}

// do carries out one button press.
func (u *ui) do(job, v string) error {
	l := u.l
	switch job {
	case "play":
		l.startPlay()
	case "install":
		l.startInstall()
	case "stop":
		l.stopPlay()
	case "retry":
		if l.lastJobWas("choose") {
			return u.choose()
		}
		l.retry()
	case "choose":
		return u.choose()
	case "later":
		l.mu.Lock()
		l.later, l.update = true, false
		l.mu.Unlock()
	case "back":
		l.back()
	case "check":
		l.checkSignIn()
	case "memory":
		mb, err := strconv.Atoi(v)
		if err != nil || mb != 0 && (mb < 2048 || mb > l.totalRAM) {
			return fmt.Errorf("not a possible amount of memory: %q", v)
		}
		l.change(func(s *settings) { s.MemoryMB = mb })
	case "auto":
		l.change(func(s *settings) { s.RightAway = !s.RightAway })
	case "motion":
		if v != "full" && v != "calm" {
			return fmt.Errorf("not a kind of motion: %q", v)
		}
		l.change(func(s *settings) { s.Motion = v })
	case "sound":
		l.change(func(s *settings) { s.SoundOff = !s.SoundOff })
	case "folder":
		return openFolder(l.lay.MC)
	case "icon":
		l.change(func(s *settings) { s.Icon = "" }) // make it anew, whatever is there
		if err := makeShortcuts(l, l.lay); err != nil {
			return err
		}
		l.look()
	case "signin":
		return l.openPrism()
	case "copy":
		return copyToClipboard(l.details())
	case "quit":
		u.close()
	default:
		return fmt.Errorf("unknown: %q", job)
	}
	return nil
}

// choose lets the player pick the FleshCraft files, and repairs an existing install with them right away.
func (u *ui) choose() error {
	p, err := chooseFile()
	if err == nil && p == "" {
		return nil // closed without choosing
	}
	if err == nil {
		err = u.l.useKit(p)
	}
	if err != nil {
		u.l.fail("choose", err)
	}
	return nil
}

// watch closes the program when a window we cannot see (a browser's) has been closed: its page stops asking. A page in
// a minimised window still asks once a minute.
func (u *ui) watch() {
	for {
		select {
		case <-u.quit:
			return
		case <-time.After(2 * time.Second):
		}
		if t := u.asked.Load(); t > 0 && time.Since(time.UnixMilli(t)) > 90*time.Second && !u.l.busy() {
			u.close()
			return
		}
	}
}

func runGUI(l *launcher) {
	u, err := serveUI(l)
	if err != nil {
		showMessage(l, "It would not open", "The launcher could not show its page. A virus scanner may be holding it back. Try again. The computer said: "+err.Error())
		return
	}
	l.onPlaying = func() {
		l.mu.Lock()
		onward := l.goesOn
		l.mu.Unlock()
		if onward {
			time.Sleep(goodbye)
		} else {
			time.Sleep(6 * time.Second) // the page says goodbye by itself after about two seconds; this is for when it cannot
		}
		u.close()
	}
	l.onRestart = u.close
	l.mu.Lock()
	rightAway := (l.set.RightAway || l.goOn) && l.ready && l.needs == "" && !l.update
	l.mu.Unlock()
	if rightAway {
		l.startPlay()
	} else {
		l.checkOnOpen()
	}
	openWindow(u) // returns when the window is closed
	for i := 0; i < 1200 && l.busy(); i++ {
		time.Sleep(250 * time.Millisecond) // closing the window does not break off a start or an install
	}
}
