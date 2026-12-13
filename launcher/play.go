package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// runPlay is what the Desktop icon does: update the launcher, update the pack, open FleshCraft.
func runPlay(st *state, allowSelfUpdate bool) error {
	lay := getLayout()
	st.openLog("play-log.txt", true)
	st.say(fmt.Sprintf("FleshCraft starter %s (%s/%s, %s).", launcherVersion, runtime.GOOS, runtime.GOARCH, time.Now().Format("2006-01-02 15:04")))
	if !fileExists(lay.PrismExe) || !fileExists(filepath.Join(lay.Inst, "instance.cfg")) {
		return fmt.Errorf("FleshCraft isn't installed on this computer yet. Run FleshCraft Setup once")
	}
	if allowSelfUpdate {
		st.setStatus("Checking for updates...")
		selfUpdate(st) // relaunches (and exits) when a newer launcher was installed
	}
	stripAutoJoin(st, lay)
	fixStarterIcon(st, lay)
	if prismRunning(lay) {
		st.say("   Prism Launcher is already open; bringing FleshCraft up there.")
	} else if err := updatePack(st, lay); err != nil {
		st.say(fmt.Sprintf("   (update before launch skipped: %v; the launcher tries again)", err))
	}
	st.setStatus("Opening FleshCraft...")
	st.setPercent(100)
	if os.Getenv("ML_NO_LAUNCH") != "" {
		return nil
	}
	if !hasAccount(lay) {
		st.set(func(s *state) { s.FirstSignIn = true })
		st.setStatus("Sign in with Microsoft in the launcher window, then press Launch.")
	}
	if err := startPrism(lay); err != nil {
		return fmt.Errorf("FleshCraft couldn't start: %v", err)
	}
	return nil
}

// prismArgs is how Prism is told to open FleshCraft. There is deliberately no --server: the game opens to the main menu.
func prismArgs(lay layout, account bool) []string { return prismArgsFor(runtime.GOOS, lay, account) }

func prismArgsFor(goos string, lay layout, account bool) []string {
	var a []string
	if goos == "darwin" {
		a = append(a, "-d", lay.Data)
	}
	if account {
		a = append(a, "--launch", instanceFolder)
	}
	return a
}

var progressRe = regexp.MustCompile("\\((\\d+)/(\\d+)\\)")

// updatePack runs packwiz before Prism starts, so the window shows progress. Prism runs it again (fast) as a pre-launch step.
func updatePack(st *state, lay layout) error {
	java := findJava(lay)
	bs := filepath.Join(lay.MC, "packwiz-installer-bootstrap.jar")
	if java == "" || !fileExists(bs) {
		return fmt.Errorf("no Java yet (first launch)")
	}
	st.setStatus("Updating FleshCraft...")
	cmd := exec.Command(java, "-jar", "packwiz-installer-bootstrap.jar", "-g", packURL())
	cmd.Dir = lay.MC
	hideWindow(cmd)
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	cmd.Stderr = cmd.Stdout
	if err := cmd.Start(); err != nil {
		return err
	}
	sc := bufio.NewScanner(out)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimRight(sc.Text(), "\r\n")
		if line == "" {
			continue
		}
		st.say("   packwiz: " + line)
		if m := progressRe.FindStringSubmatch(line); m != nil {
			a, _ := strconv.Atoi(m[1])
			b, _ := strconv.Atoi(m[2])
			if b > 0 {
				st.setPercent(float64(a) * 95 / float64(b))
			}
		}
	}
	return cmd.Wait()
}

// findJava finds the Java that Prism uses for FleshCraft (only there after the first launch).
func findJava(lay layout) string {
	if m := regexp.MustCompile("(?m)^JavaPath=(.+?)\r?$").FindStringSubmatch(readText(filepath.Join(lay.Inst, "instance.cfg"))); m != nil {
		p := strings.Trim(m[1], "\"")
		if runtime.GOOS == "windows" {
			// prefer java.exe over javaw.exe for reading the output
			if strings.HasSuffix(strings.ToLower(p), "javaw.exe") && fileExists(p[:len(p)-9]+"java.exe") {
				p = p[:len(p)-9] + "java.exe"
			}
		}
		if fileExists(p) {
			return p
		}
	}
	name := "java"
	if runtime.GOOS == "windows" {
		name = "java.exe"
	}
	var found string
	filepath.WalkDir(filepath.Join(lay.Data, "java"), func(p string, d os.DirEntry, err error) error {
		if err != nil || found != "" {
			return nil
		}
		if !d.IsDir() && d.Name() == name && filepath.Base(filepath.Dir(p)) == "bin" {
			if found == "" || strings.Contains(p, "17") {
				found = p
			}
		}
		return nil
	})
	return found
}
