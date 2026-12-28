//go:build ignore

// Demonstration for PR #319 (supersedes #246, closes #252/#278): Table
// gains ColumnSeparator. Default tables draw │ between columns; setting
// ColumnSeparator=false hides them while every column keeps its position
// (the separator cell goes blank, it is not reclaimed). The field is set
// through reflection so this program builds both on master (no field,
// separators always on) and on the fix.
//
// Record (see CONTRIBUTING.md):
//
//	go build -o /tmp/before _repro/319/main.go   # on master
//	go build -o /tmp/after  _repro/319/main.go   # on the fix
//	go run ./internal/cmd/beforeafter -title "#319 Table column separators" \
//	    -label-before "BEFORE  master" -label-after "AFTER  ColumnSeparator=false" \
//	    -before /tmp/before -after /tmp/after -keys "" -lead 1500ms -fps 4 -size 40x8 \
//	    -out docs/fixes/319/before_after.gif
package main

import (
	"log"
	"reflect"

	ui "github.com/gizak/termui/v3"
	"github.com/gizak/termui/v3/widgets"
)

func main() {
	if err := ui.Init(); err != nil {
		log.Fatalf("failed to initialize termui: %v", err)
	}
	defer ui.Close()

	tbl := widgets.NewTable()
	tbl.Rows = [][]string{
		{"col0", "col1"},
		{"some data", "other data"},
		{"more", "rows"},
	}
	tbl.ColumnWidths = []int{10, 12}
	tbl.RowSeparator = false
	tbl.FillRow = true
	if f := reflect.ValueOf(tbl).Elem().FieldByName("ColumnSeparator"); f.IsValid() {
		f.SetBool(false)
	}
	tbl.SetRect(0, 0, 40, 8)

	ui.Render(tbl)

	for e := range ui.PollEvents() {
		if e.Type == ui.KeyboardEvent && (e.ID == "q" || e.ID == "<C-c>") {
			return
		}
	}
}
