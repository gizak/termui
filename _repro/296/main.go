//go:build ignore

// Reproduction for issues #296 and #301: with WrapText on, List computed
// its window in rows, so wrapped rows pushed the selected row off screen,
// and WrapCells re-attached styles by index, so breaks inside a word
// shifted every later cell's colour. Press j twice: before the fix the
// highlighted third row never appears; after it, it scrolls into view.
//
// Record (see CONTRIBUTING.md):
//
//	go build -o /tmp/before _repro/296/main.go   # on master
//	go build -o /tmp/after  _repro/296/main.go   # on the fix
//	go run ./internal/cmd/beforeafter -title "#296 List: wrapped rows hide the selected row" \
//	    -label-before "BEFORE  master" -label-after "AFTER  fix" \
//	    -before /tmp/before -after /tmp/after -keys j,j -lead 900ms -hold 700ms -fps 4 -size 30x8 \
//	    -out docs/fixes/296/before_after.gif
package main

import (
	ui "github.com/gizak/termui/v3"
	"github.com/gizak/termui/v3/widgets"
)

func main() {
	if err := ui.Init(); err != nil {
		return
	}
	defer ui.Close()

	l := widgets.NewList()
	l.Title = "WrapText"
	l.WrapText = true
	l.Rows = []string{
		"row one is long enough to wrap",
		"row two is long enough to wrap",
		"row three",
		"row four",
	}
	l.SelectedRowStyle = ui.NewStyle(ui.ColorWhite, ui.ColorBlue)
	l.SetRect(0, 0, 28, 6) // inner height 4: the two wrapped rows fill it

	ui.Render(l)
	for e := range ui.PollEvents() {
		switch e.ID {
		case "j":
			l.ScrollDown()
			ui.Render(l)
		case "q", "<C-c>":
			return
		}
	}
}
