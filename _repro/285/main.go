//go:build ignore

// Issue #285: formatted percentages spill out of their bars, while small
// positive values leave only the number on a patch of background colour.
//
// Record from the repository root:
//
//	go build -o /tmp/before _repro/285/main.go   # with master widgets
//	go build -o /tmp/after _repro/285/main.go    # with the fix
//	go run ./internal/cmd/beforeafter -title "#285  BarChart percentages and small values" \
//	    -before /tmp/before -after /tmp/after -keys n -size 44x14 \
//	    -lead 1500ms -hold 1500ms -fps 2 -out docs/fixes/285/before_after.gif
package main

import (
	"fmt"
	"log"

	ui "github.com/gizak/termui/v3"
	"github.com/gizak/termui/v3/widgets"
)

func main() {
	if err := ui.Init(); err != nil {
		log.Fatal(err)
	}
	defer ui.Close()

	b := widgets.NewBarChart()
	b.SetRect(0, 0, 44, 14)
	b.BarWidth, b.BarGap = 9, 2
	b.MaxVal = 100
	b.Data = []float64{100, 1, 55, 0.5}
	b.Labels = []string{"A", "B", "C", "D"}
	b.NumFormatter = func(n float64) string { return fmt.Sprintf("%.1f%%", n) }
	b.BarColors = []ui.Color{ui.ColorCyan, ui.ColorGreen}
	b.NumStyles = []ui.Style{ui.NewStyle(ui.ColorBlack)}
	ui.Render(b)
	for e := range ui.PollEvents() {
		switch e.ID {
		case "n":
			b.Data = []float64{1.5, 75, 0.1, 100}
			ui.Render(b)
		case "q", "<C-c>":
			return
		}
	}
}
