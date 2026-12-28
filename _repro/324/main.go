//go:build ignore

// Reproduction for PR #324: widgets take their default colour slices from
// Theme by reference, so mutating one widget's colours recolours every
// sibling widget and the theme itself. After the fix, only the widget that
// was changed changes: pressing c sets the first plot's and the first pie
// chart's first colour to cyan; on master both plots and both pie charts
// turn cyan together.
//
// Record (see CONTRIBUTING.md):
//
//	go build -o /tmp/before _repro/324/main.go   # on master
//	go build -o /tmp/after  _repro/324/main.go   # on the fix
//	go run ./internal/cmd/beforeafter -title "#324 Colour slices are shared between widgets" \
//	    -label-before "BEFORE  master" -label-after "AFTER  fix" \
//	    -before /tmp/before -after /tmp/after -keys c,q -fps 4 -size 60x16 \
//	    -out docs/fixes/324/before_after.gif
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

	p0 := widgets.NewPlot()
	p0.Title = "plot 0"
	p0.Data = [][]float64{{1, 2, 3, 4, 3, 2, 1}}
	p0.SetRect(0, 0, 30, 8)

	p1 := widgets.NewPlot()
	p1.Title = "plot 1"
	p1.Data = [][]float64{{1, 2, 3, 4, 3, 2, 1}}
	p1.SetRect(30, 0, 60, 8)

	c0 := widgets.NewPieChart()
	c0.Data = []float64{5, 3, 2}
	c0.SetRect(0, 8, 30, 16)

	c1 := widgets.NewPieChart()
	c1.Data = []float64{5, 3, 2}
	c1.SetRect(30, 8, 60, 16)

	render := func() {
		ui.Render(p0, p1, c0, c1)
	}
	render()

	for e := range ui.PollEvents() {
		if e.Type != ui.KeyboardEvent {
			continue
		}
		switch e.ID {
		case "c":
			// Mutate one element of each widget's own slice. Cyan is chosen
			// because no default colour is cyan: the change must be visible.
			p0.LineColors[0] = ui.ColorCyan
			c0.Colors[0] = ui.ColorCyan
			render()
		case "q", "<C-c>":
			return
		}
	}
}
