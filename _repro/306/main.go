//go:build ignore

// Reproduction for issues #306 and #315: the gauge label turned
// transparent or invisible where it crossed the bar, because it relied on
// reverse video. Before the fix the label over a white bar is unreadable;
// after it, it is drawn in a colour that contrasts with the bar.
//
// Record (see CONTRIBUTING.md):
//
//	go build -o /tmp/before _repro/306/main.go   # on master
//	go build -o /tmp/after  _repro/306/main.go   # on the fix
//	go run ./internal/cmd/beforeafter -title "#306/#315 Gauge label over the bar" \
//	    -label-before "BEFORE  master" -label-after "AFTER  fix" \
//	    -before /tmp/before -after /tmp/after -keys "" -lead 1500ms -fps 2 -size 44x11 \
//	    -out docs/fixes/306/before_after.gif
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

	white := widgets.NewGauge()
	white.Percent = 60
	white.BarColor = ui.ColorWhite
	white.SetRect(0, 0, 40, 5)

	blue := widgets.NewGauge()
	blue.Percent = 60
	blue.BarColor = ui.ColorBlue
	blue.SetRect(0, 5, 40, 9)

	ui.Render(white, blue)
	for e := range ui.PollEvents() {
		if e.Type == ui.KeyboardEvent {
			break
		}
	}
}
