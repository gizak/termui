//go:build ignore

// Reproduction for issue #250: tabs in a Paragraph were dropped, so code
// lost its indentation. Before the fix every line starts in column 0;
// after it, tabs advance to the next stop of 8.
//
// Record (see CONTRIBUTING.md):
//
//	go build -o /tmp/before _repro/250/main.go   # on master
//	go build -o /tmp/after  _repro/250/main.go   # on the fix
//	go run ./internal/cmd/beforeafter -title "#250 Paragraph drops tabs" \
//	    -label-before "BEFORE  master" -label-after "AFTER  fix" \
//	    -before /tmp/before -after /tmp/after -keys "" -lead 1500ms -fps 2 -size 48x12 \
//	    -out docs/fixes/250/before_after.gif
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

	p := widgets.NewParagraph()
	p.Title = "Go source with tabs"
	p.WrapText = false
	p.Text = "func main() {\n\tif err := run(); err != nil {\n\t\tlog.Fatal(err)\n\t}\n}"
	p.SetRect(0, 0, 44, 8)

	ui.Render(p)
	for e := range ui.PollEvents() {
		if e.Type == ui.KeyboardEvent {
			break
		}
	}
}
