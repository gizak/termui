//go:build ignore

// Reproduction for issue #76: ui.TerminalDimensions() called tb.Sync(), which
// cleared the terminal on every refresh. This program runs a refresh loop that
// clears the back buffer, asks for the terminal size, waits while the new
// values are "loaded", and then renders. On master the screen goes blank during
// the wait on every refresh; with the fix it keeps showing the last frame.
//
// Record (see CONTRIBUTING.md):
//
//	go build -o /tmp/before _repro/76/main.go   # on master
//	go build -o /tmp/after  _repro/76/main.go   # on the fix
//	go run ./internal/cmd/beforeafter -title "#76 Screen blinks on each refresh" \
//	    -label-before "BEFORE  master" -label-after "AFTER  fix" \
//	    -before /tmp/before -after /tmp/after -keys "" -lead 3000ms -fps 4 -size 60x14 \
//	    -out docs/fixes/76/before_after.gif
package main

import (
	"fmt"
	"log"
	"time"

	ui "github.com/gizak/termui/v3"
	"github.com/gizak/termui/v3/widgets"
)

func main() {
	if err := ui.Init(); err != nil {
		log.Fatalf("failed to initialize termui: %v", err)
	}
	defer ui.Close()

	w, h := ui.TerminalDimensions()
	p := widgets.NewParagraph()
	p.Title = "Live dashboard"
	p.SetRect(0, 0, w, h)

	refresh := 0
	render := func() {
		p.Text = fmt.Sprintf(
			"Refresh #%d\n\nTerminalDimensions() is called on every refresh.\nThe last frame must stay on screen while new data loads.",
			refresh,
		)
		ui.Render(p)
	}

	render()
	for {
		time.Sleep(500 * time.Millisecond) // a refresh finishes and is shown

		refresh++
		ui.Clear()
		w, h = ui.TerminalDimensions()
		p.SetRect(0, 0, w, h)

		// Loading the new values takes time. With the bug the terminal is
		// already blank here because TerminalDimensions() cleared it.
		time.Sleep(500 * time.Millisecond)

		render()
	}
}
