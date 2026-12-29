//go:build ignore

// Reproduction for issue #305: plots clipped everything below zero, so a
// series spanning negative values showed only its upper half. After the
// fix (PR re-land of #335) the axis automatically grows down to the data
// minimum (min(0, dataMin)), so the whole wave is visible.
//
// Record (see CONTRIBUTING.md):
//
//	go build -o /tmp/before _repro/305/main.go   # on master
//	go build -o /tmp/after  _repro/305/main.go   # on the fix
//	go run ./internal/cmd/beforeafter -title "#305 Negative values are clipped" \
//	    -label-before "BEFORE  master" -label-after "AFTER  MinVal" \
//	    -before /tmp/before -after /tmp/after -keys "" -lead 1500ms -fps 4 -size 60x14 \
//	    -out docs/fixes/305/before_after.gif
package main

import (
	"log"
	"math"

	ui "github.com/gizak/termui/v3"
	"github.com/gizak/termui/v3/widgets"
)

func main() {
	if err := ui.Init(); err != nil {
		log.Fatalf("failed to initialize termui: %v", err)
	}
	defer ui.Close()

	sinData := []float64{}
	for i := 0; i < 60; i++ {
		sinData = append(sinData, math.Sin(float64(i)/2.5))
	}

	p := widgets.NewPlot()
	p.Title = "sin(x), values in [-1, 1]"
	p.Data = [][]float64{sinData}
	p.SetRect(0, 0, 60, 14)

	ui.Render(p)

	for e := range ui.PollEvents() {
		if e.Type == ui.KeyboardEvent && (e.ID == "q" || e.ID == "<C-c>") {
			return
		}
	}
}
