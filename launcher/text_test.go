package main

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"io/fs"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Everything the launcher writes is drawn in square cells and coloured by the dither pattern. The checks here keep it
// that way: they fail when a text is left to the browser or to the system, when a letter is missing from the table, and
// when a sentence is too long for its place.

// source reads all of the launcher's own code and pages, without the tests.
func source(t *testing.T) map[string]string {
	t.Helper()
	files, _ := filepath.Glob("*.go")
	pages, _ := filepath.Glob("assets/ui/*.*")
	all := map[string]string{}
	for _, f := range append(append(files, pages...), "assets/window.js") {
		if !strings.HasSuffix(f, "_test.go") && filepath.Ext(f) != ".png" {
			all[filepath.ToSlash(f)] = readText(f)
		}
	}
	if len(all) < 40 {
		t.Fatalf("found only %d files", len(all))
	}
	return all
}

// letters gives one size of the launcher's letters, and makes sure that they were really read.
func letters(t *testing.T, kind string) lettering {
	t.Helper()
	l := readLettering(kind)
	if len(l.set) < 20 || len(l.near) < 20 {
		t.Fatalf("cannot read the letters for %s", kind)
	}
	return l
}

// lines counts the lines a text takes, the way assets/ui/pixel.js breaks it.
func (l lettering) lines(text string, wide int) int {
	n, line := 1, ""
	for _, word := range strings.Split(text, " ") {
		if line != "" && l.width(line+" "+word) > wide {
			n, line = n+1, ""
		}
		line = strings.TrimSpace(line + " " + word)
		for ; l.width(line) > wide; n++ { // one long word, a path for example
			line = line[max(1, wide/8):]
		}
	}
	return n
}

// TestTheBrowserWritesNothing: a text in the page either becomes a picture (data-px) or can only be heard (class vh, for
// screen readers).
func TestTheBrowserWritesNothing(t *testing.T) {
	page := source(t)["assets/ui/index.html"]
	n := 0
	for _, m := range regexp.MustCompile(`<(/?)(\w+)([^>]*)>([^<]*[^<\s][^<]*)<`).FindAllStringSubmatch(page, -1) {
		if n++; m[1] != "" || m[2] != "title" && !strings.Contains(m[3], "data-px=") && !strings.Contains(m[3], `class="vh"`) {
			t.Errorf("the browser would write %q itself", strings.TrimSpace(m[4]))
		}
	}
	if n < 30 {
		t.Errorf("found only %d texts", n)
	}
	for _, m := range regexp.MustCompile(` title="[^"]*"`).FindAllString(page, -1) {
		t.Errorf("a tooltip of the browser's own:%s", m)
	}
	// filled in by app.js later, so they are empty in the page
	for _, id := range []string{"setup-lead", "setup-text", "memory-big", "memory-text", "options-hint", "working-big", "working-status", "working-detail",
		"launching-status", "launching-ask", "launching-detail", "signin-text", "error-text"} {
		if !regexp.MustCompile(`<\w+ data-px="(text|small|title|huge)"[^>]* id="` + id + `"`).MatchString(page) {
			t.Errorf("%s is not drawn on the grid", id)
		}
	}
	writes := regexp.MustCompile("innerHTML|innerText|insertAdjacent|createTextNode|document\\.write|strokeText|fillText|(?:append|prepend|replaceWith)\\(['\"`]|(\\S*)\\.textContent\\s*=\\s*([^;=]+);")
	for f, js := range source(t) {
		if filepath.Ext(f) != ".js" || f == "assets/window.js" {
			continue
		}
		for _, m := range writes.FindAllStringSubmatch(js, -1) {
			heard, cleared := m[1] == "real" || m[1] == "this.real", m[2] == "''"
			if !(f == "assets/ui/pixel.js" && (heard || cleared || m[0] == "fillText")) { // fillText finds the dots of a letter that is not in the table
				t.Errorf("%s: %s", f, m[0])
			}
		}
	}
	if strings.Count(source(t)["assets/ui/pixel.js"], "fillText") != 1 {
		t.Error("only letterOf may ask the browser for a letter, and it cuts it to dots")
	}
}

// TestNoFont: without a font the browser cannot draw a smooth letter of ours by accident.
func TestNoFont(t *testing.T) {
	fs.WalkDir(uiFiles, ".", func(p string, d fs.DirEntry, _ error) error {
		if regexp.MustCompile(`(?i)\.(woff2?|ttf|otf|eot)$`).MatchString(p) {
			t.Errorf("a font in the page: %s", p)
		}
		return nil
	})
	if m := regexp.MustCompile(`@font-face|\bfont(-\w+)?:|::(before|after)|\scontent:`).FindString(source(t)["assets/ui/style.css"]); m != "" {
		t.Errorf("the page's style has %s", m)
	}
	hasNot(t, rules, "font-src")
	has(t, rules, "default-src 'none'")
}

// TestNoMessageBoxes: the systems' own boxes write in smooth letters. The launcher shows its messages itself (message.go).
func TestNoMessageBoxes(t *testing.T) {
	for f, text := range source(t) {
		if m := regexp.MustCompile(`MessageBox|TaskDialog|display (dialog|alert|notification)|NSAlert|notify-send|--(error|info|warning|question|msgbox|sorry)\b|\b(alert|confirm|prompt)\(`).FindString(text); m != "" {
			t.Errorf("%s uses %s", f, m)
		}
	}
}

// TestLinesThatAreGone: these lines were taken out for good.
func TestLinesThatAreGone(t *testing.T) {
	for f, text := range source(t) {
		if m := regexp.MustCompile(`(?i)everything here is alive|most of it is hungry|everything it needs is on|tagline`).FindString(text); m != "" {
			t.Errorf("%s still has %q", f, m)
		}
	}
	has(t, source(t)["assets/ui/index.html"], `<p data-px="small" data-ink="dim" id="home-foot">No internet? Single-player still works.</p><p data-px="small" data-ink="dim" class="version"></p>`)
	has(t, source(t)["assets/ui/app.js"], "set(s.game ? `Version ${s.game}` : '')")
}

// TestLinesStayTrue: PLAY signs the player in now, so nothing may promise that it makes no connections.
func TestLinesStayTrue(t *testing.T) {
	for f, text := range source(t) {
		if m := regexp.MustCompile(`(?i)plays offline|makes no connections|press launch once|works offline`).FindString(text); m != "" {
			t.Errorf("%s still says %q", f, m)
		}
	}
}

// The page's letters are drawn on a part of the window that is 200 cells wide, and 14 of them are margin. A longer title
// would be cut off.
func TestTitlesFit(t *testing.T) {
	l := letters(t, "title")
	if w := l.width("Not for this machine"); w < 170 || w > 186 {
		t.Fatalf("measured %d cells", w)
	}
	titles := regexp.MustCompile(`&problem\{"([^"]+)"|, \d+, "([^"]+)"\}|l\.progress\([^,]+, "([^"]+)"|data-px="title"[^>]*>([^<]+)<|errorTitle \|\| '([^']+)'|p(?:roblem\{|\.)title(?:: | = )"([^"]+)"|(?:showMessage\(l, |messagePage\()"([^"]+)"|job\.Ask = "([^"]+)"`)
	n := 0
	for f, text := range source(t) {
		for _, m := range titles.FindAllStringSubmatch(text, -1) {
			title := strings.Join(m[1:], "")
			if n++; l.width(title) > 188 { // the last letter's own gap does not count
				t.Errorf("%s: %q is %d cells wide", f, title, l.width(title))
			}
			for _, c := range strings.Split(title, "") {
				if _, ok := l.set[c]; !ok {
					t.Errorf("%s: no %q in the letters for titles", f, c)
				}
			}
		}
	}
	if n < 36 {
		t.Errorf("found only %d titles", n)
	}
}

// TestSentencesFit: an error has room for seven lines, the hint under the options for two lines in the smallest window.
func TestSentencesFit(t *testing.T) {
	text, small, all := letters(t, "text"), letters(t, "small"), source(t)
	fits := func(l lettering, s string, wide, most int) {
		t.Helper()
		if n := l.lines(s, wide); n > most {
			t.Errorf("%d lines instead of %d: %s", n, most, s)
		}
		for _, c := range strings.Split(s, "") {
			if _, ok := l.set[c]; !ok {
				t.Errorf("no %q in the letters: %s", c, s)
			}
		}
	}
	errors := 0
	for _, f := range []string{"kit.go", "launch.go", "launcher.go", "sys_linux.go"} {
		for _, m := range regexp.MustCompile(`(?:&problem\{"[^"]+", |p\.text = )(.+?)\}?\n`).FindAllStringSubmatch(all[f], -1) {
			said := regexp.MustCompile(`"([^"]*)"`).ReplaceAllString(regexp.MustCompile(` \+ (err\.Error\(\)|f\.Path|what|platformKey\(\)|javaKey|getLayout\(\)\.Root)|(f\.Path|what) \+ `).ReplaceAllString(m[1], `"mods/ferritecore-6.0.1-forge.jar"`), "$1")
			errors++
			if strings.Contains(m[1], "err.Error()") {
				continue // it ends with the computer's own words, which can be long: they are what gets cut off
			}
			fits(text, strings.ReplaceAll(said, " + ", ""), 179, 7)
		}
	}
	if errors < 17 {
		t.Errorf("found only %d errors", errors)
	}
	hints := regexp.MustCompile(`data-hint="([^"]+)"`).FindAllStringSubmatch(all["assets/ui/index.html"], -1)
	for _, m := range hints {
		fits(small, m[1], 360-28, 2)
	}
	if len(hints) != 8 {
		t.Errorf("found %d hints", len(hints))
	}
	for _, m := range regexp.MustCompile(`data-px="small"[^>]*>([^<]+)</p>(<p [^>]*class="version")?`).FindAllStringSubmatch(all["assets/ui/index.html"], -1) {
		room := 360 - 28 // the small print in the smallest window
		if m[2] != "" {
			room -= 6 + small.width("Version "+launcherVersion)
		}
		fits(small, m[1], room, 1)
	}
	foot := regexp.MustCompile(`text\('#home-foot', s\.first \? '([^']+)' : '([^']+)'\)`).FindStringSubmatch(all["assets/ui/app.js"])
	for _, s := range foot[1:] {
		fits(small, s, 360-28-6-small.width("Version "+launcherVersion), 1)
	}
}

// TestMessagePage: the page for a message that has to work without the rest is one picture in the launcher's look.
func TestMessagePage(t *testing.T) {
	const title, said = "It would not open", `Try again. The computer said: <listen> "no" & a very-long-path-without-any-room-to-break-it-in-two/and-on-and-on`
	page := string(messagePage(title, said))
	has(t, page, darkPage, "image-rendering:pixelated", `width="1179" height="738"`, `alt="It would not open. Try again. The computer said: &lt;listen&gt; &#34;no&#34; &amp;`)
	keys := source(t)["assets/ui/keys.js"] // a browser that serves as the window must not write anything either
	has(t, page, "<script>\n"+keys+"</script>")
	has(t, source(t)["assets/ui/app.js"], "import './keys.js';")
	page = strings.Replace(page, keys, "", 1)
	if left := regexp.MustCompile(`<[^>]*>`).ReplaceAllString(page, ""); strings.TrimSpace(left) != windowTitle {
		t.Errorf("the browser would write %q", left)
	}
	b, _ := base64.StdEncoding.DecodeString(regexp.MustCompile(`base64,([^"]+)"`).FindStringSubmatch(page)[1])
	p, err := png.Decode(bytes.NewReader(b))
	if err != nil || p.Bounds() != image.Rect(0, 0, 393, 246) {
		t.Fatalf("the picture: %v %v", err, p.Bounds())
	}
	ours, ink, rows := map[[3]uint32]bool{}, map[[3]uint32]bool{}, map[int]int{}
	for i, c := range append(append(flesh[:0:0], flesh...), bone...) {
		key := [3]uint32{uint32(c.R), uint32(c.G), uint32(c.B)}
		ours[key], ink[key] = true, i >= len(flesh)
	}
	used := map[[3]uint32]int{}
	for y := range 246 {
		for x := range 393 {
			r, g, b, _ := p.At(x, y).RGBA()
			key := [3]uint32{r >> 8, g >> 8, b >> 8}
			if !ours[key] {
				t.Fatalf("a colour that is not the launcher's at %d, %d: %v", x, y, key)
			}
			if ink[key] && y > 100 {
				used[key]++
				rows[y]++
				if x < 13 || x > 14+188 { // some slanted letters begin one cell before the margin
					t.Errorf("a letter leaves its column at %d, %d", x, y)
				}
			}
		}
	}
	if len(used) != 3 { // raw, tan and white: a smooth letter would have many shades, a plain one only one
		t.Errorf("letters in %d colours", len(used))
	}
	if rows[120] == 0 || rows[142] == 0 || rows[154] == 0 || rows[134] != 0 {
		t.Errorf("the lines are not where they should be: %v", rows)
	}
}
