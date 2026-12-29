//go:build ignore

// Demonstration for #34/#129/#316: termui gains input widgets. The BEFORE
// pane shows what master offers (a static paragraph; nothing is editable);
// the AFTER pane shows the new Form driven by keys: Enter focuses, typing
// fills the fields, Down switches, Enter submits and Echo unfocuses. The
// example keeps q for quitting (an unfocused form never consumes it).
//
// Record (see CONTRIBUTING.md):
//
//	go build -o /tmp/after _examples/form.go          # on the fix
//	go build -o /tmp/before _repro/34/before.go       # on master: static mock
//	go run ./internal/cmd/beforeafter -title "#34 Input widgets" \
//	    -label-before "BEFORE  master" -label-after "AFTER  Form" \
//	    -before /tmp/before -after /tmp/after \
//	    -keys Enter,a,l,i,Down,g,i,z,a,k,Enter,q -fps 4 -size 54x10 \
//	    -out docs/fixes/34/before_after.gif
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
	p.Title = "master: no input widgets"
	p.Text = "name:  \nemail: "
	p.SetRect(4, 4, 50, 9)

	ui.Render(p)

	for e := range ui.PollEvents() {
		if e.Type == ui.KeyboardEvent && (e.ID == "q" || e.ID == "<C-c>") {
			return
		}
	}
}
