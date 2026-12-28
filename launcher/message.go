package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Two messages have to work without the launcher's page: that the page could not be served, and, on a Mac, that the
// Desktop icon no longer finds the launcher. Every system has message boxes for that, but they write in the system's own
// smooth letters. So the message is a picture, made here from the same letters, colours and dots as the page (see
// assets/ui/pixel.js), and the launcher's normal window shows it.

// showMessage opens the window with nothing but a message in it, and returns when it is closed.
func showMessage(l *launcher, title, text string) {
	l.say(title + ": " + text)
	for _, dir := range []string{filepath.Join(l.lay.Root, "window"), os.TempDir()} {
		os.MkdirAll(dir, 0o755)
		p := filepath.Join(dir, "message.html")
		if os.WriteFile(p, messagePage(title, text), 0o644) != nil {
			continue
		}
		at := strings.NewReplacer("%", "%25", " ", "%20", "#", "%23", "?", "%3F").Replace(filepath.ToSlash(p))
		u := &ui{l: l, url: "file:///" + strings.TrimPrefix(at, "/"), quit: make(chan struct{})}
		u.asked.Store(time.Now().Add(time.Hour).UnixMilli()) // this page never asks for the state, which does not mean that it is closed
		openWindow(u)
		return
	}
}

// messagePage is a whole page in one file: the letters FLESH CRAFT and the message, as one picture.
func messagePage(title, text string) []byte {
	const w, h = windowW / 3, windowH / 3 // the page's grid: one cell is three pixels wide
	p := picture{image.NewRGBA(image.Rect(0, 0, w, h))}
	for y := range h {
		for x := range w {
			far := math.Hypot(float64(x)/w-0.72, (float64(y)/h-0.46)*0.7)
			p.dot(x, y, flesh[:2], 0.75-far*1.9)
		}
	}
	b, _ := uiFiles.ReadFile("assets/ui/word.png")
	if word, err := png.Decode(bytes.NewReader(b)); err == nil {
		for y := range word.Bounds().Dy() {
			for x := range word.Bounds().Dx() {
				if r, _, _, _ := word.At(x, y).RGBA(); r < 0x8000 {
					continue
				} else if y > 53 {
					p.dot(x, y, flesh, 0.80-0.26*float64(y-57)/36)
				} else {
					p.dot(x, y, bone, 1.02-0.50*float64(y-14)/36)
				}
			}
		}
	}
	p.write(readLettering("title"), title, 14, 128, 15, 20)
	p.write(readLettering("text"), text, 14, 146, 8, 12)
	var out bytes.Buffer
	png.Encode(&out, p)
	keys, _ := uiFiles.ReadFile("assets/ui/keys.js")
	return fmt.Appendf(nil, "<!doctype html>\n<html lang=\"en\"><head><meta charset=\"utf-8\">%s<title>FleshCraft</title></head>\n"+
		"<body bgcolor=\"#070204\" style=\"margin:0;overflow:hidden\"><img width=\"%d\" height=\"%d\" style=\"display:block;image-rendering:pixelated\" alt=\"%s\" src=\"data:image/png;base64,%s\">\n<script>\n%s</script></body></html>\n",
		darkPage, w*3, h*3, html.EscapeString(title+". "+text), base64.StdEncoding.EncodeToString(out.Bytes()), keys)
}

// The page's colours: flesh runs from black to a wet glint, bone is what letters are made of.
var (
	flesh = []color.RGBA{{7, 2, 4, 255}, {37, 5, 11, 255}, {98, 10, 19, 255}, {185, 21, 30, 255}, {255, 75, 65, 255}, {255, 226, 205, 255}}
	bone  = []color.RGBA{{122, 34, 33, 255}, {197, 146, 118, 255}, {255, 252, 244, 255}}
)

type picture struct{ *image.RGBA }

// dot gives one cell the lighter or the darker of the two colours nearest to a brightness between 0 and 1. Which one it
// is depends on the cell's place in a fixed pattern of 8 by 8 thresholds.
func (p picture) dot(x, y int, list []color.RGBA, light float64) {
	q := x ^ y
	place := (q&1)<<5 | (y&1)<<4 | (q&2)<<2 | (y&2)<<1 | (q&4)>>1 | (y&4)>>2
	v := min(max(light, 0), 0.999) * float64(len(list)-1)
	i := int(v)
	if v-float64(i) > (float64(place)+0.5)/64 {
		i++
	}
	p.SetRGBA(x, y, list[i])
}

// letter is one entry of assets/ui/glyphs.js.
type letter struct {
	step, left, top, across int
	dots                    string
}

func (g *letter) UnmarshalJSON(b []byte) error {
	return json.Unmarshal(b, &[]any{&g.step, &g.left, &g.top, &g.across, &g.dots})
}

// lettering is one size of the launcher's letters, and the pairs that stand closer together or further apart.
type lettering struct {
	set  map[string]letter
	near map[string]int
}

func readLettering(kind string) (l lettering) {
	js, _ := uiFiles.ReadFile("assets/ui/glyphs.js")
	for i, m := range regexp.MustCompile(`(?m)^  `+kind+`: (\{.*\}),$`).FindAllSubmatch(js, 2) {
		json.Unmarshal(m[1], []any{&l.set, &l.near}[i])
	}
	return l
}

// width is how many cells a line of text takes.
func (l lettering) width(text string) (w int) {
	last := ""
	for _, c := range strings.Split(text, "") {
		w, last = w+l.set[c].step+l.near[last+c], c
	}
	return w
}

// write draws text from column x on, in lines of at most 179 cells. The first line stands on row y, its capitals are
// tall rows high, and the next line is that many rows further down.
func (p picture) write(l lettering, text string, x, y, tall, next int) {
	const wide = 179
	line := ""
	var lines []string
	for _, word := range strings.Fields(text) {
		if line != "" && l.width(line+" "+word) > wide {
			lines, line = append(lines, line), ""
		}
		for line = strings.TrimSpace(line + " " + word); l.width(line) > wide; {
			n := len(line) - 1
			for n > 1 && l.width(line[:n]) > wide {
				n--
			}
			lines, line = append(lines, line[:n]), line[n:]
		}
	}
	for i, line := range append(lines, line) {
		pen, last := x, ""
		for _, c := range strings.Split(line, "") {
			g := l.set[c]
			pen, last = pen+l.near[last+c], c
			for k := range len(g.dots) * 4 {
				if strings.IndexByte("0123456789abcdef", g.dots[k/4])>>(3-k%4)&1 == 1 {
					row := k/g.across - g.top
					p.dot(pen+g.left+k%g.across, y+i*next+row, bone, 1.02-0.50*float64(tall+row)/float64(tall))
				}
			}
			pen += g.step
		}
	}
}
