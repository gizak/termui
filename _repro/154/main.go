//go:build ignore

// Reproduction for issue #154: long table cells used to truncate with an
// ellipsis. After the fix, Table.TextWrap wraps them onto following lines
// instead (and Draw stays side-effect free). The field is set through
// reflection so this program builds both on master (no TextWrap field) and
// on the fix.
//
// Record (see CONTRIBUTING.md):
//
//	go build -o /tmp/before _repro/154/main.go   # on master
//	go build -o /tmp/after  _repro/154/main.go   # on the fix
//	go run ./internal/cmd/beforeafter -title "#154 Table text wrap" \
//	    -label-before "BEFORE  master" -label-after "AFTER  TextWrap" \
//	    -before /tmp/before -after /tmp/after -keys "" -lead 1500ms -fps 4 -size 60x9 \
//	    -out docs/fixes/154/before_after.gif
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
		{"a very long cell value here", "20"},
	}
	tbl.ColumnWidths = []int{14, 8}
	tbl.RowSeparator = true
	if f := reflect.ValueOf(tbl).Elem().FieldByName("TextWrap"); f.IsValid() {
		f.SetBool(true)
	}
	tbl.SetRect(0, 0, 60, 9)

	ui.Render(tbl)

	for e := range ui.PollEvents() {
		if e.Type == ui.KeyboardEvent && (e.ID == "q" || e.ID == "<C-c>") {
			return
		}
	}
}
