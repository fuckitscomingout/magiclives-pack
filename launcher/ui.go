package main

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

type ui struct {
	st       *state
	url      string
	quit     chan struct{}
	once     sync.Once
	lastPoll atomic.Int64
	jobMu    sync.Mutex
}

func (u *ui) close() { u.once.Do(func() { close(u.quit) }) }

func serveUI(st *state) (*ui, error) {
	u := &ui{st: st, quit: make(chan struct{})}
	ln, err := net.Listen("tcp", "127.0.0.1:"+env("ML_UI_PORT", "0"))
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(indexHTML)
	})
	mux.HandleFunc("/logo.png", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		w.Write(logoPNG)
	})
	mux.HandleFunc("/state", func(w http.ResponseWriter, r *http.Request) {
		u.lastPoll.Store(time.Now().UnixMilli())
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(st.json())
	})
	mux.HandleFunc("/start", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.Error(w, "POST only", 405)
			return
		}
		ram, _ := strconv.Atoi(r.URL.Query().Get("ram"))
		if st.Mode == "play" {
			u.startPlayJob()
		} else {
			u.startSetupJob(ram)
		}
	})
	mux.HandleFunc("/copy", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.Error(w, "POST only", 405)
			return
		}
		if err := copyToClipboard(st.details()); err != nil {
			http.Error(w, err.Error(), 500)
		}
	})
	mux.HandleFunc("/quit", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			u.close()
		}
	})
	go http.Serve(ln, mux)
	u.url = fmt.Sprintf("http://%s/?mode=%s", ln.Addr().String(), st.Mode)
	return u, nil
}

func (u *ui) finish(err error, after time.Duration) {
	st := u.st
	if err != nil {
		st.say(fmt.Sprintf("Something went wrong: %v", err))
		st.set(func(s *state) { s.Phase, s.Error = "error", friendlyMessage(err) })
		if st.Mode == "play" && friendlyMessage(err) == "Something got in the way. Press Try again; it picks up where it stopped." {
			st.set(func(s *state) {
				s.Error = "FleshCraft couldn't start. Press Try again, or run FleshCraft Setup again to repair it."
			})
		}
		return
	}
	st.setPhase("done")
	if os.Getenv("ML_UI_KEEP") == "" {
		go func() { time.Sleep(after); u.close() }()
	}
}

func (u *ui) startSetupJob(ram int) {
	u.jobMu.Lock()
	if u.st.running {
		u.jobMu.Unlock()
		return
	}
	u.st.running = true
	u.jobMu.Unlock()
	u.st.set(func(s *state) { s.Phase, s.Error, s.Step, s.Percent = "working", "", 1, 1 })
	go func() {
		defer func() { u.jobMu.Lock(); u.st.running = false; u.jobMu.Unlock() }()
		err := runSetup(u.st, ram)
		if err == nil {
			u.st.setStatus("Opening FleshCraft...")
			err = launchAfterSetup(u.st)
		}
		u.finish(err, 12*time.Second)
	}()
}

func (u *ui) startPlayJob() {
	u.jobMu.Lock()
	if u.st.running {
		u.jobMu.Unlock()
		return
	}
	u.st.running = true
	u.jobMu.Unlock()
	u.st.set(func(s *state) { s.Phase, s.Error, s.Percent = "working", "", 0 })
	go func() {
		defer func() { u.jobMu.Lock(); u.st.running = false; u.jobMu.Unlock() }()
		err := runPlay(u.st, true)
		after := 2500 * time.Millisecond
		if u.st.FirstSignIn {
			after = 8 * time.Second
		}
		u.finish(err, after)
	}()
}

func (u *ui) jobRunning() bool { u.jobMu.Lock(); defer u.jobMu.Unlock(); return u.st.running }

// watchHeartbeat closes the program when a browser-based window stops polling (it was closed) and no job is running.
func (u *ui) watchHeartbeat() {
	for {
		select {
		case <-u.quit:
			return
		case <-time.After(2 * time.Second):
		}
		lp := u.lastPoll.Load()
		if lp > 0 && time.Since(time.UnixMilli(lp)) > 20*time.Second && !u.jobRunning() {
			u.close()
			return
		}
	}
}

func runGUI(st *state) {
	u, err := serveUI(st)
	if err != nil {
		uiFatal(err.Error())
		return
	}
	if st.Mode == "play" {
		u.startPlayJob()
	} else if os.Getenv("ML_UI_AUTOSTART") != "" {
		u.startSetupJob(0)
	}
	w, h := 960, 620
	if st.Mode == "play" {
		w, h = 520, 320
	}
	openWindow(u, "FleshCraft", w, h) // blocks until the window is closed or u.quit fires
	// a closed window while the game is being opened: let the start finish quietly
	for i := 0; i < 600 && u.jobRunning(); i++ {
		time.Sleep(500 * time.Millisecond)
	}
}
