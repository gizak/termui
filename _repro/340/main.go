//go:build ignore

// Demonstration for PR #340: pie chart labels used to sit at radius/2 with
// their text anchored at the left edge, so they floated inside the pie and
// leaned right. After the fix they sit at 0.6 radius and are centred on
// their anchor point. The example's per-tick colour rotation is unchanged.
//
// Record (see CONTRIBUTING.md):
//
//	go build -o /tmp/before _repro/340/main.go   # on master
//	go build -o /tmp/after  _repro/340/main.go   # on the fix
//	go run ./internal/cmd/beforeafter -title "#340 Pie chart label placement" \
//	    -label-before "BEFORE  master" -label-after "AFTER  fix" \
//	    -before /tmp/before -after /tmp/after -keys "" -lead 1500ms -fps 4 -size 62x22 \
//	    -out docs/fixes/340/before_after.gif
package main

import (
	"fmt"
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

	pc := widgets.NewPieChart()
	pc.Title = "Pie Chart"
	pc.Data = []float64{67.67, 11.45, 19.19, 81.00}
	pc.AngleOffset = -.5 * math.Pi
	pc.LabelFormatter = func(i int, v float64) string {
		return fmt.Sprintf("%.1f", v)
	}
	pc.SetRect(0, 0, 62, 22)

	ui.Render(pc)

	for e := range ui.PollEvents() {
		if e.Type == ui.KeyboardEvent && (e.ID == "q" || e.ID == "<C-c>") {
			return
		}
	}
}
