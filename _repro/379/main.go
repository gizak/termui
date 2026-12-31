//go:build ignore

// Repro for #379: Form / TextBox drop space (<Space>) and non-ASCII runes,
// parse typed text as style markup ([red](fg:red) becomes red), and overlap
// double-width CJK runes.
//
// Record (from repository root, with this file copied into each worktree):
//
//	go build -o /tmp/before379 _repro/379/main.go   # on master
//	go build -o /tmp/after379  _repro/379/main.go   # on the fix
//	go run ./internal/cmd/beforeafter -title "#379 Form drops space and parses tags" \
//	    -label-before "BEFORE  master" -label-after "AFTER  fix" \
//	    -before /tmp/before379 -after /tmp/after379 \
//	    -keys n,Enter,a,space,b,Enter,q -fps 4 -size 70x11 -lead 1500ms -hold 1000ms \
//	    -out docs/fixes/379/before_after.gif
package main

import (
	"fmt"
	"log"

	ui "github.com/gizak/termui/v3"
	"github.com/gizak/termui/v3/widgets"
)

func main() {
	if err := ui.Init(); err != nil {
		log.Fatalf("failed to initialize termui: %v", err)
	}
	defer ui.Close()

	form := widgets.NewForm("tag", "path")
	form.Title = "Form: press n, then Enter, type a space b, Enter"
	form.SetRect(0, 0, 68, 11)
	form.OnSubmit = func(fields []*widgets.FormField) {
		form.Title = fmt.Sprintf("Submitted: %q", form.Values())
	}

	ui.Render(form)

	for e := range ui.PollEvents() {
		if e.Type != ui.KeyboardEvent {
			continue
		}
		if form.HandleKey(e) {
			ui.Render(form)
			continue
		}
		if e.ID == "q" || e.ID == "<C-c>" {
			return
		}
		if e.ID == "n" {
			form.Fields[0].TextBox.SetText("[red](fg:red) 你好")
		}
		ui.Render(form)
	}
}
