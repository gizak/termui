//go:build ignore

// Two quarter-width blocks should line up with the half-width block above.
// Press j to alternate between two widths with fractional quarters.
//
// Record (see CONTRIBUTING.md):
//
//	go build -o /tmp/before _repro/317/main.go   # on master
//	go build -o /tmp/after  _repro/317/main.go   # on the fix
//	go run ./internal/cmd/beforeafter -title "#317 Align quarter and half columns" \
//	    -before /tmp/before -after /tmp/after -keys j,j,q -size 46x10 \
//	    -out docs/fixes/317/before_after.gif
package main

import (
	"log"

	ui "github.com/gizak/termui/v3"
)

func main() {
	if err := ui.Init(); err != nil {
		log.Fatal(err)
	}
	defer ui.Close()

	block := func(title string) *ui.Block {
		b := ui.NewBlock()
		b.Title = title
		return b
	}
	grid := ui.NewGrid()
	grid.Set(
		ui.NewRow(0.5, ui.NewCol(0.5, block("1/2")), ui.NewCol(0.5, block("1/2"))),
		ui.NewRow(0.5, ui.NewCol(0.25, block("1/4")), ui.NewCol(0.25, block("1/4")), ui.NewCol(0.5, block("1/2"))),
	)
	width := 46
	grid.SetRect(0, 0, width, 10)
	ui.Render(grid)
	for e := range ui.PollEvents() {
		switch e.ID {
		case "q", "<C-c>":
			return
		case "j":
			if width == 46 {
				width = 42
			} else {
				width = 46
			}
			ui.Clear()
			grid.SetRect(0, 0, width, 10)
			ui.Render(grid)
		}
	}
}
