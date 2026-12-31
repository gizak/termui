//go:build ignore

// Repro for #381: termui's Modifier constants are passed raw into termbox's
// attribute bits, so ModifierReverse (1<<11) is termbox's AttrHidden (text
// vanishes) and ModifierUnderline (1<<10) is termbox's AttrBlink.
//
// Record (from repository root, with this file copied into each worktree):
//
//      go build -o /tmp/before381 _repro/381/main.go   # on master
//      go build -o /tmp/after381  _repro/381/main.go   # on the fix
//      go run ./internal/cmd/beforeafter -title "#381 ModifierReverse hides text" \
//          -label-before "BEFORE  master" -label-after "AFTER  fix" \
//          -before /tmp/before381 -after /tmp/after381 \
//          -keys q -fps 4 -size 64x12 -lead 3000ms -hold 1000ms \
//          -out docs/fixes/381/before_after.gif
package main

import (
	"log"

	ui "github.com/gizak/termui/v3"
	"github.com/gizak/termui/v3/widgets"
)

func main() {
	if err := ui.Init(); err != nil {
		log.Fatalf("failed to initialize termui: %v", err)
	}
	defer ui.Close()

	p := widgets.NewParagraph()
	p.Title = "Modifiers"
	p.Text = "plain:     [THE QUICK BROWN FOX](fg:white,bg:blue)\n" +
		"reverse:   [THE QUICK BROWN FOX](fg:white,bg:blue,mod:reverse)  <- should be reversed video\n" +
		"underline: [UNDERLINE ME](fg:white,mod:underline)  <- blinks on master\n" +
		"bold:     [BOLD TEXT](mod:bold)\n\n" +
		"(Press q to quit)"
	p.SetRect(0, 0, 62, 10)

	ui.Render(p)

	for e := range ui.PollEvents() {
		if e.Type == ui.KeyboardEvent && (e.ID == "q" || e.ID == "<C-c>") {
			return
		}
	}
}
