//go:build ignore

// Reproduction for issue #229 (and PR #334): with more tab names than fit
// the pane, pressing right past the visible tabs left the active tab
// invisible — the strip stayed anchored at the first tab. After the fix
// the strip scrolls and the active tab is always visible. Drive it with
// the right-arrow key.
//
// Record (see CONTRIBUTING.md):
//
//	go build -o /tmp/before _repro/229/main.go   # on master
//	go build -o /tmp/after  _repro/229/main.go   # on the fix
//	go run ./internal/cmd/beforeafter -title "#229 Active tab scrolls out of view" \
//	    -label-before "BEFORE  master" -label-after "AFTER  fix" \
//	    -before /tmp/before -after /tmp/after -keys Right,Right,Right,Right,Right,Right,Right,q -fps 4 -size 44x6 \
//	    -out docs/fixes/229/before_after.gif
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

	tabs := widgets.NewTabPane("pierwszy", "drugi", "trzeci", "żółw", "four", "five", "glozzom", "equilstirax", "refellibal", "inkinda", "sitiallure", "mattomer")
	tabs.SetRect(0, 1, 44, 4)
	tabs.Border = true

	render := func() {
		ui.Render(tabs)
	}
	render()

	for e := range ui.PollEvents() {
		if e.Type != ui.KeyboardEvent {
			continue
		}
		switch e.ID {
		case "<Right>":
			tabs.FocusRight()
			render()
		case "<Left>":
			tabs.FocusLeft()
			render()
		case "q", "<C-c>":
			return
		}
	}
}
