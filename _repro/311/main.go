//go:build ignore

// Reproduction for issue #311: the style parser treated "[" as the start
// of a style block even when no "](style)" followed, and dropped the ]
// from plain text like "array[0]". After the fix, brackets without style
// intent render verbatim.
//
// Record (see CONTRIBUTING.md):
//
//	go build -o /tmp/before _repro/311/main.go   # on master
//	go build -o /tmp/after  _repro/311/main.go   # on the fix
//	go run ./internal/cmd/beforeafter -title "#311 [ and ] in text without style" \
//	    -label-before "BEFORE  master" -label-after "AFTER  fix" \
//	    -before /tmp/before -after /tmp/after -keys "" -lead 1500ms -fps 4 -size 44x8 \
//	    -out docs/fixes/311/before_after.gif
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
	p.Title = "cell text"
	p.Text = "count = array[0]"
	p.SetRect(0, 0, 44, 6)

	ui.Render(p)

	for e := range ui.PollEvents() {
		if e.Type == ui.KeyboardEvent && (e.ID == "q" || e.ID == "<C-c>") {
			return
		}
	}
}
