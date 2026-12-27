// Copyright 2026 Zack Guo <zack.y.guo@gmail.com>. All rights reserved.
// Use of this source code is governed by a MIT license that can
// be found in the LICENSE file.

// Command beforeafter records two terminal programs running side by side in
// tmux, drives them with the same keys, and renders the result as an animated
// GIF labelled BEFORE and AFTER. It produces the review evidence attached to
// bug-fix pull requests.
//
// Usage:
//
//	go run ./internal/cmd/beforeafter -title "#248 colour tags on the selected row" \
//	    -before ./list-before -after ./list-after -keys j,j,q -out docs/fixes/248.gif
//
// Requirements: tmux, ImageMagick (magick) and ffmpeg. Not supported on Windows.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	rw "github.com/mattn/go-runewidth"
)

type cell struct {
	r         rune
	w         int
	fg, bg    int // -1 = terminal default, else 0..255
	bold, rev bool
}

type screen struct {
	w, h int
	rows [][]cell
}

type options struct {
	title                   string
	before, after           string
	keys                    []string
	width, height           int
	lead, hold              time.Duration
	fps                     int
	out                     string
	keep                    bool
	font, braille, wide     string
	pointsize               int
	labelBefore, labelAfter string
}

var (
	defaultFG = "#e6e6e6"
	bgColor   = "#1e1e1e"
	labelB    = "#ff6b6b"
	labelA    = "#50fa7b"
	sepColor  = "#555555"
)

func main() {
	o := options{}
	flag.StringVar(&o.title, "title", "", "caption shown above the two panes")
	flag.StringVar(&o.before, "before", "", "command to record on the left (the old behaviour)")
	flag.StringVar(&o.after, "after", "", "command to record on the right (the new behaviour)")
	keys := flag.String("keys", "q", "comma-separated tmux key names sent to both programs, e.g. j,j,q")
	size := flag.String("size", "60x10", "terminal size of each pane, COLUMNSxROWS")
	flag.DurationVar(&o.lead, "lead", 1200*time.Millisecond, "how long to record before the first key")
	flag.DurationVar(&o.hold, "hold", 700*time.Millisecond, "how long to record after each key")
	flag.IntVar(&o.fps, "fps", 4, "frames per second")
	flag.StringVar(&o.out, "out", "beforeafter.gif", "output GIF path")
	flag.BoolVar(&o.keep, "keep", false, "keep the rendered PNG frames and print their directory")
	flag.StringVar(&o.font, "font", defaultFont(), "monospace font file")
	flag.StringVar(&o.braille, "font-braille", defaultBrailleFont(), "font file with braille patterns, for Plot and Canvas")
	flag.StringVar(&o.wide, "font-wide", defaultWideFont(), "font file with CJK glyphs, for double-width characters")
	flag.IntVar(&o.pointsize, "pointsize", 16, "font size in points")
	flag.StringVar(&o.labelBefore, "label-before", "BEFORE", "label for the left pane")
	flag.StringVar(&o.labelAfter, "label-after", "AFTER", "label for the right pane")
	flag.Parse()

	if o.before == "" || o.after == "" {
		fatal("-before and -after are required")
	}
	for _, k := range strings.Split(*keys, ",") {
		if k = strings.TrimSpace(k); k != "" {
			o.keys = append(o.keys, k)
		}
	}
	if _, err := fmt.Sscanf(*size, "%dx%d", &o.width, &o.height); err != nil || o.width < 4 || o.height < 2 {
		fatal("invalid -size %q", *size)
	}
	for _, tool := range []string{"tmux", "magick", "ffmpeg"} {
		if _, err := exec.LookPath(tool); err != nil {
			fatal("%s is required (https://github.com/gizak/termui/blob/master/CONTRIBUTING.md)", tool)
		}
	}
	if err := run(o); err != nil {
		fatal("%v", err)
	}
}

func fatal(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, "beforeafter: "+format+"\n", args...)
	os.Exit(1)
}

func defaultFont() string {
	for _, f := range []string{"/System/Library/Fonts/Menlo.ttc", "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"} {
		if _, err := os.Stat(f); err == nil {
			return f
		}
	}
	return ""
}

// defaultWideFont returns a font covering double-width (CJK) characters.
func defaultWideFont() string {
	candidates := []string{"/Library/Fonts/Arial Unicode.ttf"}
	for _, glob := range []string{
		"/usr/share/fonts/**/NotoSansCJK*.ttc", "/usr/share/fonts/**/wqy-microhei.ttc",
		"/usr/share/fonts/**/DroidSansFallback*.ttf", "/usr/share/fonts/**/unifont*.ttf",
	} {
		if m, _ := filepath.Glob(glob); len(m) > 0 {
			candidates = append(candidates, m[0])
		}
	}
	for _, f := range candidates {
		if _, err := os.Stat(f); err == nil {
			return f
		}
	}
	return defaultFont()
}

func defaultBrailleFont() string {
	for _, f := range []string{"/System/Library/Fonts/Apple Symbols.ttf", "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"} {
		if _, err := os.Stat(f); err == nil {
			return f
		}
	}
	return defaultFont()
}

// run records both programs and renders the GIF.
func run(o options) error {
	tmp, err := os.MkdirTemp("", "beforeafter-")
	if err != nil {
		return err
	}
	if !o.keep {
		defer os.RemoveAll(tmp)
	}

	srv := tmux{label: fmt.Sprintf("beforeafter-%d", os.Getpid())}
	if err := srv.start(); err != nil {
		return err
	}
	defer srv.kill()

	// Each pane runs the program, then prints its exit status and idles, so
	// the screen (including a panic trace) stays visible after it exits.
	runner := filepath.Join(tmp, "run.sh")
	if err := os.WriteFile(runner, []byte("#!/bin/sh\n$BA_CMD\necho \"[exited: $?]\"\nexec sleep 86400\n"), 0o755); err != nil {
		return err
	}
	b, err := srv.session("before", o, runner, o.before)
	if err != nil {
		return err
	}
	a, err := srv.session("after", o, runner, o.after)
	if err != nil {
		return err
	}
	b.waitAltScreen(10 * time.Second)
	a.waitAltScreen(10 * time.Second)

	m, err := loadMetrics(o)
	if err != nil {
		return err
	}
	frames := filepath.Join(tmp, "frames")
	if err := os.MkdirAll(frames, 0o755); err != nil {
		return err
	}

	n := 0
	record := func(d time.Duration) error {
		period := time.Second / time.Duration(o.fps)
		for end := time.Now().Add(d); time.Now().Before(end); {
			bs, err := b.capture()
			if err != nil {
				return err
			}
			as, err := a.capture()
			if err != nil {
				return err
			}
			n++
			base, wide := compose(o, parse(bs, o.width, o.height), parse(as, o.width, o.height)).writeLayers(m)
			if err := os.WriteFile(filepath.Join(frames, fmt.Sprintf("f_%04d.mvg", n)), []byte(base), 0o644); err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(frames, fmt.Sprintf("f_%04d.wide.mvg", n)), []byte(wide), 0o644); err != nil {
				return err
			}
			if o.keep {
				os.WriteFile(filepath.Join(frames, fmt.Sprintf("f_%04d.before.txt", n)), []byte(bs), 0o644)
				os.WriteFile(filepath.Join(frames, fmt.Sprintf("f_%04d.after.txt", n)), []byte(as), 0o644)
			}
			time.Sleep(period)
		}
		return nil
	}
	if err := record(o.lead); err != nil {
		return err
	}
	for _, k := range o.keys {
		if err := srv.send(b.name, k); err != nil {
			return err
		}
		if err := srv.send(a.name, k); err != nil {
			return err
		}
		if err := record(o.hold); err != nil {
			return err
		}
	}

	files, err := filepath.Glob(filepath.Join(frames, "f_[0-9][0-9][0-9][0-9].mvg"))
	if err != nil {
		return err
	}
	for _, f := range files {
		png := strings.TrimSuffix(f, ".mvg") + ".png"
		if err := exec.Command("magick", "mvg:"+f, png).Run(); err != nil {
			return fmt.Errorf("rendering %s: %v", f, err)
		}
		overlay := strings.TrimSuffix(f, ".mvg") + ".wide.mvg"
		if _, err := os.Stat(overlay); err == nil {
			overlayPNG := strings.TrimSuffix(overlay, ".mvg") + ".png"
			if err := exec.Command("magick", "-background", "none", "mvg:"+overlay, overlayPNG).Run(); err != nil {
				return fmt.Errorf("rendering %s: %v", overlay, err)
			}
			composited := png + ".tmp"
			if out, err := exec.Command("magick", png, overlayPNG, "-composite", composited).CombinedOutput(); err != nil {
				return fmt.Errorf("compositing %s: %v\n%s", overlay, err, out)
			}
			if err := os.Rename(composited, png); err != nil {
				return err
			}
		}
	}
	if err := os.MkdirAll(filepath.Dir(o.out), 0o755); err != nil {
		return err
	}
	palette := "split[a][b];[a]palettegen=stats_mode=diff[p];[b][p]paletteuse=dither=bayer:bayer_scale=5"
	ff := exec.Command("ffmpeg", "-y", "-loglevel", "error", "-framerate", strconv.Itoa(o.fps),
		"-i", filepath.Join(frames, "f_%04d.png"), "-vf", palette, "-loop", "0", o.out)
	if out, err := ff.CombinedOutput(); err != nil {
		return fmt.Errorf("ffmpeg: %v\n%s", err, out)
	}
	fmt.Printf("%s: %d frames\n", o.out, len(files))
	if o.keep {
		fmt.Println("frames kept in", frames)
	}
	return nil
}

// tmux is a dedicated tmux server, so the developer's own sessions are never touched.
type tmux struct{ label string }

func (t tmux) run(args ...string) (string, error) {
	cmd := exec.Command("tmux", append([]string{"-L", t.label}, args...)...)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	err := cmd.Run()
	return out.String(), err
}

func (t tmux) start() error {
	_, err := t.run("start-server", ";", "set-option", "-g", "exit-empty", "off", ";", "set-option", "-g", "remain-on-exit", "on")
	return err
}

func (t tmux) kill() { _, _ = t.run("kill-server") }

func (t tmux) send(session, key string) error {
	_, err := t.run("send-keys", "-t", session, key)
	return err
}

type pane struct {
	srv  tmux
	name string
	w, h int
}

func (t tmux) session(name string, o options, runner, command string) (pane, error) {
	p := pane{srv: t, name: name, w: o.width, h: o.height}
	_, err := t.run("new-session", "-d", "-s", name, "-x", strconv.Itoa(o.width), "-y", strconv.Itoa(o.height),
		"-c", cwd(), "-e", "BA_CMD="+command, "sh", runner)
	return p, err
}

func cwd() string {
	d, _ := os.Getwd()
	return d
}

// waitAltScreen blocks until the program switches to the alternate screen, which every
// termui program does on Init, or until the program exits.
func (p pane) waitAltScreen(max time.Duration) {
	for end := time.Now().Add(max); time.Now().Before(end); {
		out, _ := p.srv.run("display-message", "-p", "-t", p.name, "#{alternate_on} #{pane_dead}")
		if strings.HasPrefix(out, "1") || strings.HasSuffix(strings.TrimSpace(out), "1") {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func (p pane) capture() (string, error) {
	return p.srv.run("capture-pane", "-e", "-p", "-t", p.name)
}

// parse turns tmux's capture-pane -e output (text with SGR escape sequences) into a grid.
func parse(s string, w, h int) screen {
	sc := screen{w: w, h: h, rows: make([][]cell, h)}
	for y := range sc.rows {
		sc.rows[y] = make([]cell, w)
		for x := range sc.rows[y] {
			sc.rows[y][x] = cell{r: ' ', w: 1}
		}
	}
	fg, bg := -1, -1
	bold, rev := false, false
	x, y := 0, 0
	newline := func() { y++; x = 0 }
	for i := 0; i < len(s) && y < h; {
		if s[i] == 0x1b {
			if i+1 < len(s) && s[i+1] == '[' {
				j := i + 2
				for j < len(s) && !(s[j] >= 0x40 && s[j] <= 0x7e) {
					j++
				}
				if j >= len(s) {
					break
				}
				if s[j] == 'm' {
					applySGR(s[i+2:j], &fg, &bg, &bold, &rev)
				}
				i = j + 1
				continue
			}
			i++
			continue
		}
		switch s[i] {
		case '\n':
			newline()
			i++
			continue
		case '\r':
			i++
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		i += size
		wd := rw.RuneWidth(r)
		if wd <= 0 {
			continue
		}
		if x+wd > w {
			newline()
			if y >= h {
				break
			}
		}
		sc.rows[y][x] = cell{r: r, w: wd, fg: fg, bg: bg, bold: bold, rev: rev}
		for k := 1; k < wd && x+k < w; k++ {
			sc.rows[y][x+k] = cell{w: 0}
		}
		x += wd
	}
	return sc
}

func applySGR(p string, fg, bg *int, bold, rev *bool) {
	if p == "" {
		*fg, *bg, *bold, *rev = -1, -1, false, false
		return
	}
	f := strings.Split(p, ";")
	for i := 0; i < len(f); i++ {
		n, _ := strconv.Atoi(f[i])
		switch n {
		case 0:
			*fg, *bg, *bold, *rev = -1, -1, false, false
		case 1:
			*bold = true
		case 7:
			*rev = true
		case 22:
			*bold = false
		case 27:
			*rev = false
		case 39:
			*fg = -1
		case 49:
			*bg = -1
		case 38, 48:
			dst := fg
			if n == 48 {
				dst = bg
			}
			if i+2 < len(f) && f[i+1] == "5" {
				c, _ := strconv.Atoi(f[i+2])
				*dst = c
				i += 2
			} else if i+4 < len(f) && f[i+1] == "2" {
				r, _ := strconv.Atoi(f[i+2])
				g, _ := strconv.Atoi(f[i+3])
				b, _ := strconv.Atoi(f[i+4])
				*dst = rgbTo256(r, g, b)
				i += 4
			}
		default:
			switch {
			case n >= 30 && n <= 37:
				*fg = n - 30
			case n >= 40 && n <= 47:
				*bg = n - 40
			case n >= 90 && n <= 97:
				*fg = n - 90 + 8
			case n >= 100 && n <= 107:
				*bg = n - 100 + 8
			}
		}
	}
}

var cube = [6]int{0, 95, 135, 175, 215, 255}

func rgbTo256(r, g, b int) int {
	best, bestD := 0, 1<<30
	for i := 16; i < 256; i++ {
		cr, cg, cb := color256(i)
		d := (cr-r)*(cr-r) + (cg-g)*(cg-g) + (cb-b)*(cb-b)
		if d < bestD {
			best, bestD = i, d
		}
	}
	return best
}

func color256(i int) (int, int, int) {
	base := [16][3]int{{0, 0, 0}, {128, 0, 0}, {0, 128, 0}, {128, 128, 0}, {0, 0, 128}, {128, 0, 128}, {0, 128, 128}, {192, 192, 192},
		{128, 128, 128}, {255, 0, 0}, {0, 255, 0}, {255, 255, 0}, {0, 0, 255}, {255, 0, 255}, {0, 255, 255}, {255, 255, 255}}
	switch {
	case i < 16:
		return base[i][0], base[i][1], base[i][2]
	case i < 232:
		i -= 16
		return cube[i/36], cube[(i/6)%6], cube[i%6]
	default:
		v := 8 + (i-232)*10
		return v, v, v
	}
}

func hexColor(i int) string {
	r, g, b := color256(i)
	return fmt.Sprintf("#%02x%02x%02x", r, g, b)
}

// compose lays BEFORE and AFTER side by side under a title, as one screen.
func compose(o options, before, after screen) screen {
	const sep = 3
	w := o.width*2 + sep + 2
	sc := screen{w: w, h: o.height + 3, rows: make([][]cell, o.height+3)}
	for y := range sc.rows {
		sc.rows[y] = make([]cell, w)
		for x := range sc.rows[y] {
			sc.rows[y][x] = cell{r: ' ', w: 1}
		}
	}
	put := func(row int, x int, s string, fg int) {
		for _, r := range s {
			if x < w {
				sc.rows[row][x] = cell{r: r, w: rw.RuneWidth(r), fg: fg}
				x += rw.RuneWidth(r)
			}
		}
	}
	put(0, 1, o.title, 7)
	put(1, 1, o.labelBefore, 9)
	put(1, 2+o.width+sep, o.labelAfter, 10)
	for y := 0; y < o.height; y++ {
		copy(sc.rows[y+3][1:1+o.width], before.rows[y])
		copy(sc.rows[y+3][2+o.width+sep:2+o.width+sep+o.width], after.rows[y])
		sc.rows[y+3][1+o.width+1] = cell{r: '│', w: 1, fg: 8}
	}
	return sc
}

// metrics is the cell geometry of the mono font plus the fonts to draw with.
type metrics struct {
	cw, lh, ascent      int
	font, braille, wide string
	pointsize           int
}

func loadMetrics(o options) (metrics, error) {
	m := metrics{}
	for _, q := range []struct {
		format string
		dst    *int
	}{{"%w", &m.cw}, {"%h", &m.lh}} {
		out, err := exec.Command("magick", "-font", o.font, "-pointsize", strconv.Itoa(o.pointsize), "label:M", "-format", q.format, "info:").Output()
		if err != nil {
			return m, fmt.Errorf("font %s: %v", o.font, err)
		}
		*q.dst, _ = strconv.Atoi(strings.TrimSpace(string(out)))
	}
	cmd := exec.Command("magick", "-font", o.font, "-pointsize", strconv.Itoa(o.pointsize), "-debug", "annotate", "label:M", "null:")
	var dbg bytes.Buffer
	cmd.Stderr = &dbg
	_ = cmd.Run()
	m.ascent = m.lh - m.lh/4
	for _, line := range strings.Split(dbg.String(), "\n") {
		if i := strings.Index(line, "ascent:"); i >= 0 {
			if v, err := strconv.Atoi(strings.TrimSpace(line[i+7:])); err == nil {
				m.ascent = v
			}
		}
	}
	if m.cw == 0 || m.lh == 0 {
		return m, fmt.Errorf("could not measure font %s", o.font)
	}
	m.font, m.braille, m.wide, m.pointsize = o.font, o.braille, o.wide, o.pointsize
	return m, nil
}

// writeLayers returns two MVG documents: the base frame (backgrounds, shapes,
// mono and braille glyphs) and a transparent overlay with double-width glyphs.
// They are rendered separately and composited, because ImageMagick clips a
// taller font's glyph when it shares a drawing pass with another font.
func (s screen) writeLayers(m metrics) (base, wide string) {
	pad := 8
	W, H := s.w*m.cw+2*pad, s.h*m.lh+2*pad
	var b, w strings.Builder
	fmt.Fprintf(&b, "push graphic-context\nviewbox 0 0 %d %d\nfill '%s'\nrectangle 0,0 %d %d\n", W, H, bgColor, W, H)
	fmt.Fprintf(&w, "push graphic-context\nviewbox 0 0 %d %d\nfont \"%s\"\nfont-size %d\n", W, H, m.wide, m.pointsize)
	fonts := map[string]string{"mono": m.font, "braille": m.braille, "wide": m.wide}
	cur := ""
	setFont := func(k string) {
		if cur != k {
			fmt.Fprintf(&b, "font \"%s\"\nfont-size %d\n", fonts[k], m.pointsize)
			cur = k
		}
	}
	lastFill := ""
	setFill := func(c string) {
		if c != lastFill {
			fmt.Fprintf(&b, "fill '%s'\n", c)
			lastFill = c
		}
	}
	// Backgrounds first, as horizontal runs.
	for y, row := range s.rows {
		for x := 0; x < s.w; {
			c := row[x]
			if c.bg < 0 || c.w == 0 {
				x++
				continue
			}
			bg := c.bg
			if c.rev {
				bg = c.fg
			}
			x0 := x
			for x < s.w && row[x].w != 0 && row[x].bg == c.bg && row[x].rev == c.rev {
				x++
			}
			setFill(hexColor(bg))
			fmt.Fprintf(&b, "rectangle %d,%d %d,%d\n", pad+x0*m.cw, pad+y*m.lh, pad+x*m.cw-1, pad+(y+1)*m.lh-1)
		}
	}
	// Then glyphs, one per cell so the grid stays exact whatever the font's advances.
	for y, row := range s.rows {
		for x, c := range row {
			if c.w == 0 || c.r == ' ' {
				continue
			}
			fg := c.fg
			if c.rev {
				fg = c.bg
			}
			var col string
			switch {
			case fg < 0:
				col = defaultFG
			default:
				if c.bold && fg < 8 {
					fg += 8
				}
				col = hexColor(fg)
			}
			setFill(col)
			x0, y0 := pad+x*m.cw, pad+y*m.lh
			if rs, ok := shapes(c.r, m.cw, m.lh); ok {
				for _, rc := range rs {
					if rc.op < 1 {
						fmt.Fprintf(&b, "fill-opacity %.2f\n", rc.op)
					}
					fmt.Fprintf(&b, "rectangle %d,%d %d,%d\n", x0+rc.min.X, y0+rc.min.Y, x0+rc.max.X-1, y0+rc.max.Y-1)
					if rc.op < 1 {
						b.WriteString("fill-opacity 1\n")
					}
				}
				continue
			}
			if c.w == 2 && m.wide != m.font {
				fmt.Fprintf(&w, "fill '%s'\ntext %d,%d \"%s\"\n", col, x0, y0+m.ascent, escape(string(c.r)))
				continue
			}
			if c.r >= 0x2800 && c.r <= 0x28ff && m.braille != m.font {
				setFont("braille")
			} else {
				setFont("mono")
			}
			fmt.Fprintf(&b, "text %d,%d \"%s\"\n", x0, y0+m.ascent, escape(string(c.r)))
		}
	}
	b.WriteString("pop graphic-context\n")
	w.WriteString("pop graphic-context\n")
	return b.String(), w.String()
}

func escape(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	return strings.ReplaceAll(s, "\"", "\\\"")
}
