//go:build ignore

// Reproduction for issue #282: Plot panicked when a series had fewer than
// two points. Before the fix the empty series panics in renderBraille;
// after it, the lone point is drawn and the empty series is skipped.
//
// Record (see CONTRIBUTING.md):
//
//	go build -o /tmp/before _repro/282/main.go   # on master
//	go build -o /tmp/after  _repro/282/main.go   # on the fix
//	go run ./internal/cmd/beforeafter -title "#282 Plot panics on a series with fewer than two points" \
//	    -before /tmp/before -after /tmp/after -keys "" -lead 1500ms -fps 2 -size 64x24 \
//	    -out docs/fixes/282/before_after.gif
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

	p := widgets.NewPlot()
	p.Title = "Data: {}, {3}, {1,2,3}"
	p.Data = [][]float64{{}, {3}, {1, 2, 3}}
	p.SetRect(0, 0, 60, 12)

	ui.Render(p)
	for e := range ui.PollEvents() {
		if e.Type == ui.KeyboardEvent {
			break
		}
	}
}
