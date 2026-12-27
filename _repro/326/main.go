//go:build ignore

// Reproduction for issue #326: scrolling an empty List left SelectedRow at
// -1, which callers then used to index Rows. Before the fix the row reads
// "SelectedRow = -1"; after it, 0.
//
// Record (see CONTRIBUTING.md):
//
//	go build -o /tmp/before _repro/326/main.go   # on master
//	go build -o /tmp/after  _repro/326/main.go   # on the fix
//	go run ./internal/cmd/beforeafter -title "#326 List: scrolling an empty list leaves SelectedRow = -1" \
//	    -before /tmp/before -after /tmp/after -keys "" -lead 1500ms -fps 2 -size 44x18 \
//	    -out docs/fixes/326/before_after.gif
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

	l := widgets.NewList()
	l.Title = "empty list, then ScrollBottom()"
	l.SetRect(0, 0, 40, 5)
	l.ScrollBottom()
	l.Rows = []string{fmt.Sprintf("SelectedRow = %d", l.SelectedRow)}

	ui.Render(l)
	for e := range ui.PollEvents() {
		if e.Type == ui.KeyboardEvent {
			break
		}
	}
}
