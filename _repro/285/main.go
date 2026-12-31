//go:build ignore

// Reproduction for issue #285: on master the BarChart number label starts at
// the bar's centre instead of being centred by its own width, so "100.00%"
// runs over the left border and into the gap after the bar. Positive values
// below 2% also compute a height of 0 cells and draw no bar at all.
//
// Record (see CONTRIBUTING.md):
//
//	go build -o /tmp/before _repro/285/main.go   # on master
//	go build -o /tmp/after  _repro/285/main.go   # on the fix
//	go run ./internal/cmd/beforeafter -title "#285 BarChart labels overflow and tiny bars vanish" \
//	    -label-before "BEFORE  master" -label-after "AFTER  fix" \
//	    -before /tmp/before -after /tmp/after -keys "" -lead 1500ms -fps 4 -size 46x24 \
//	    -out docs/fixes/285/before_after.gif
package main

import (
	"fmt"
	"log"

	ui "github.com/gizak/termui/v3"
	"github.com/gizak/termui/v3/widgets"
)

func main() {
	if err := ui.Init(); err != nil {
		log.Fatalf("failed to initialize termui: %v", err)
	}
	defer ui.Close()

	long := widgets.NewBarChart()
	long.Title = "Long % labels overflow the bar"
	long.Data = []float64{100, 50, 75, 2}
	long.Labels = []string{"S0", "S1", "S2", "S3"}
	long.NumFormatter = func(v float64) string { return fmt.Sprintf("%.2f%%", v) }
	long.BarWidth = 5
	long.BarGap = 1
	long.BarColors = []ui.Color{ui.ColorRed, ui.ColorGreen}
	long.LabelStyles = []ui.Style{ui.NewStyle(ui.ColorBlue)}
	long.NumStyles = []ui.Style{ui.NewStyle(ui.ColorYellow)}
	long.SetRect(0, 0, 46, 12)

	small := widgets.NewBarChart()
	small.Title = "Positive values below 2% vanish"
	small.Data = []float64{100, 1, 50, 2, 75}
	small.Labels = []string{"S0", "S1", "S2", "S3", "S4"}
	small.BarWidth = 7
	small.BarGap = 1
	small.BarColors = []ui.Color{ui.ColorRed, ui.ColorGreen}
	small.LabelStyles = []ui.Style{ui.NewStyle(ui.ColorBlue)}
	small.NumStyles = []ui.Style{ui.NewStyle(ui.ColorYellow)}
	small.SetRect(0, 12, 46, 24)

	ui.Render(long, small)

	for e := range ui.PollEvents() {
		if e.Type == ui.KeyboardEvent && (e.ID == "q" || e.ID == "<C-c>") {
			return
		}
	}
}
