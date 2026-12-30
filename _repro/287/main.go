//go:build ignore

// Reproduction for issue #287: the table example's columns are sized by rune
// count instead of display width and over-long cells are not clipped by
// display width. On master wide CJK cells and long centred cells spill over
// separators and into neighbouring columns, and automatic widths leave no
// room for the separators. With the fix every cell stays in its column.
//
// Record (see CONTRIBUTING.md):
//
//	go build -o /tmp/before _repro/287/main.go   # on master
//	go build -o /tmp/after  _repro/287/main.go   # on the fix
//	go run ./internal/cmd/beforeafter -title "#287 Table cells overflow into other columns" \
//	    -label-before "BEFORE  master" -label-after "AFTER  fix" \
//	    -before /tmp/before -after /tmp/after -keys "" -lead 1500ms -fps 4 -size 62x15 \
//	    -out docs/fixes/287/before_after.gif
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

	auto := widgets.NewTable()
	auto.Title = "table.go: auto widths, left aligned"
	auto.Rows = [][]string{
		{"header1", "header2", "header3"},
		{"你好吗", "Go-lang is so cool", "Im working on Ruby"},
		{"2016", "10", "11"},
	}
	auto.TextStyle = ui.NewStyle(ui.ColorWhite)
	auto.SetRect(0, 0, 62, 7)

	centered := widgets.NewTable()
	centered.Title = "narrow, centered"
	centered.Rows = [][]string{
		{"header1", "header2", "header3"},
		{"你好吗你", "Foundations", "Go-lang is so cool"},
		{"2016", "11", "11"},
	}
	centered.ColumnWidths = []int{7, 7, 7}
	centered.TextAlignment = ui.AlignCenter
	centered.RowSeparator = false
	centered.TextStyle = ui.NewStyle(ui.ColorWhite)
	centered.SetRect(0, 7, 26, 15)

	ui.Render(auto, centered)

	for e := range ui.PollEvents() {
		if e.Type == ui.KeyboardEvent && (e.ID == "q" || e.ID == "<C-c>") {
			return
		}
	}
}
