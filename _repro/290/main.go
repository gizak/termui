//go:build ignore

// Demonstration for issue #290: a horizontal stacked bar chart. Master only
// had the vertical orientation, so the BEFORE pane shows the same data on
// the vertical StackedBarChart and the AFTER pane shows the new
// HorizontalStackedBar (segments stack left to right, rows stack down).
//
// Record (see CONTRIBUTING.md):
//
//	go build -o /tmp/after _repro/290/main.go          # on the fix
//	go build -o /tmp/before _repro/290/before.go       # on master: same
//	    data rendered with the vertical StackedBarChart
//	go run ./internal/cmd/beforeafter -title "#290 Horizontal stacked bar chart" \
//	    -label-before "BEFORE  vertical" -label-after "AFTER  horizontal" \
//	    -before /tmp/before -after /tmp/after -keys "" -lead 1500ms -fps 4 -size 44x12 \
//	    -out docs/fixes/290/before_after.gif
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

	b := widgets.NewHorizontalStackedBar()
	b.Title = "Horizontal Stacked Bar"
	b.Labels = []string{"row0", "row1"}
	b.Data = [][]float64{
		{1, 3},
		{2, 2},
	}
	b.SetRect(0, 0, 44, 12)

	ui.Render(b)

	for e := range ui.PollEvents() {
		if e.Type == ui.KeyboardEvent && (e.ID == "q" || e.ID == "<C-c>") {
			return
		}
	}
}
