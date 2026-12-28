//go:build ignore

// Demonstration for issue #193: an animated spinner widget. Master had no
// spinner, so the BEFORE pane shows the closest static stand-in (a plain
// "loading..." label) while the AFTER pane shows the animated Spinner with
// custom frames, label placement and format string.
//
// Record (see CONTRIBUTING.md):
//
//	go build -o /tmp/after _repro/193/main.go          # on the fix
//	go build -o /tmp/before _repro/193/before.go       # on master: static label
//	go run ./internal/cmd/beforeafter -title "#193 Spinner" \
//	    -label-before "BEFORE  static" -label-after "AFTER  Spinner" \
//	    -before /tmp/before -after /tmp/after -keys "" -lead 2500ms -fps 8 -size 40x9 \
//	    -out docs/fixes/193/before_after.gif
package main

import (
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

	spinner := widgets.NewSpinner()
	spinner.Label = "loading..."
	spinner.SetRect(2, 2, 24, 5)

	spinnerRight := widgets.NewSpinner()
	spinnerRight.FormatString = "[%s] %s"
	spinnerRight.Label = "processing"
	spinnerRight.LabelOnRight = true
	spinnerRight.SetRect(2, 5, 26, 8)

	render := func() {
		ui.Render(spinner, spinnerRight)
	}
	render()

	ticker := time.NewTicker(120 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			spinner.Advance()
			spinnerRight.Advance()
			render()
		case e := <-ui.PollEvents():
			if e.Type == ui.KeyboardEvent && (e.ID == "q" || e.ID == "<C-c>") {
				return
			}
		}
	}
}
