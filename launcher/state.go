package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type state struct {
	mu          sync.Mutex
	Mode        string
	Phase       string
	Step        int
	Steps       int
	Percent     float64
	Status      string
	Detail      string
	Error       string
	RAMTotal    int
	RAMAuto     int
	Installed   bool
	FirstSignIn bool

	lines   []string
	logFile *os.File
	running bool
	echo    bool
}

func newState(mode string) *state {
	st := &state{Mode: mode, Phase: "welcome", Steps: 5, echo: os.Getenv("ML_NO_GUI") != ""}
	st.RAMTotal = totalRAMMB()
	st.RAMAuto = autoRAM(st.RAMTotal)
	lay := getLayout()
	st.Installed = fileExists(lay.PrismExe) && fileExists(filepath.Join(lay.Inst, "instance.cfg"))
	if mode == "play" {
		st.Phase = "working"
	}
	return st
}

// openLog starts setup-log.txt (fresh each run) or play-log.txt (appended, trimmed).
func (s *state) openLog(name string, appendMode bool) {
	lay := getLayout()
	os.MkdirAll(lay.Root, 0o755)
	p := filepath.Join(lay.Root, name)
	flags := os.O_CREATE | os.O_WRONLY | os.O_TRUNC
	if appendMode {
		if fi, err := os.Stat(p); err == nil && fi.Size() > 400_000 {
			if b, err := os.ReadFile(p); err == nil {
				os.WriteFile(p, b[len(b)-200_000:], 0o644)
			}
		}
		flags = os.O_CREATE | os.O_WRONLY | os.O_APPEND
	}
	f, err := os.OpenFile(p, flags, 0o644)
	if err == nil {
		s.mu.Lock()
		if s.logFile != nil {
			s.logFile.Close()
		}
		s.logFile = f
		s.mu.Unlock()
	}
}

func (s *state) closeLog() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.logFile != nil {
		s.logFile.Close()
		s.logFile = nil
	}
}

func (s *state) say(msg string) {
	ts := time.Now().Format("15:04:05")
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lines = append(s.lines, ts+" "+msg)
	if len(s.lines) > 2000 {
		s.lines = s.lines[len(s.lines)-1500:]
	}
	if s.logFile != nil {
		fmt.Fprintf(s.logFile, "%s %s\n", ts, msg)
	}
	if s.echo {
		fmt.Printf("%s %s\n", ts, msg)
	}
}

func (s *state) step(n int, total int, what string) {
	s.say("")
	s.say(fmt.Sprintf("Installing FleshCraft... %d of %d: %s", n, total, what))
	s.mu.Lock()
	s.Step, s.Status, s.Detail, s.Percent = n, what, "", float64(n-1)*100/float64(total)
	s.mu.Unlock()
}

func (s *state) set(f func(*state))   { s.mu.Lock(); f(s); s.mu.Unlock() }
func (s *state) setStatus(v string)   { s.set(func(s *state) { s.Status = v }) }
func (s *state) setDetail(v string)   { s.set(func(s *state) { s.Detail = v }) }
func (s *state) setPercent(v float64) { s.set(func(s *state) { s.Percent = v }) }
func (s *state) setPhase(v string)    { s.set(func(s *state) { s.Phase = v }) }

func (s *state) json() []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, _ := json.Marshal(map[string]any{
		"mode": s.Mode, "phase": s.Phase, "step": s.Step, "steps": s.Steps, "percent": s.Percent,
		"status": s.Status, "detail": s.Detail, "error": s.Error, "server": serverAddr, "launcher": launcherVersion,
		"ramTotalMB": s.RAMTotal, "ramAutoMB": s.RAMAuto, "installed": s.Installed, "firstSignIn": s.FirstSignIn,
	})
	return b
}

func (s *state) details() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	head := fmt.Sprintf("FleshCraft launcher %s (%s)\n", launcherVersion, platformKey())
	if s.Error != "" {
		head += "Error: " + s.Error + "\n"
	}
	return head + "\n" + strings.Join(s.lines, "\n") + "\n"
}

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }
