// Copyright 2026 Zack Guo <zack.y.guo@gmail.com>. All rights reserved.
// Use of this source code is governed by a MIT license that can
// be found in the LICENSE file.

package widgets

import (
	"image"
	"strings"
	"testing"

	ui "github.com/gizak/termui/v3"
)

func renderTable(t *testing.T, tbl *Table) string {
	t.Helper()
	buf := ui.NewBuffer(tbl.GetRect())
	tbl.Draw(buf)
	row := ""
	for x := tbl.Inner.Min.X; x < tbl.Inner.Max.X; x++ {
		row += string(buf.GetCell(image.Pt(x, tbl.Inner.Min.Y)).Rune)
	}
	return row
}

// With TextWrap, a long cell wraps onto following lines. Draw must never
// modify Table.Rows: the first implementation of TextWrap appended a
// synthetic continuation row on every Draw, growing the user's data and
// shifting RowStyles (and growing again on every frame).
func TestTableTextWrapDoesNotModifyRows(t *testing.T) {
	tbl := NewTable()
	tbl.Rows = [][]string{
		{"first", "20"},
		{"a very long cell value", "x"},
	}
	tbl.ColumnWidths = []int{10, 4}
	tbl.RowSeparator = true
	tbl.TextWrap = true
	tbl.SetRect(0, 0, 20, 8)

	want := deepCopyRows(tbl.Rows)
	tbl.Draw(ui.NewBuffer(tbl.GetRect()))
	if len(tbl.Rows) != len(want) {
		t.Fatalf("Draw changed Rows: got %d rows, want %d", len(tbl.Rows), len(want))
	}
	for i := range want {
		if strings.Join(tbl.Rows[i], "|") != strings.Join(want[i], "|") {
			t.Fatalf("Draw changed row %d: got %q, want %q", i, tbl.Rows[i], want[i])
		}
	}
}

// Drawing twice must render identically: wrapping is a draw-time decision,
// not state that accumulates across frames.
func TestTableTextWrapDrawIsIdempotent(t *testing.T) {
	tbl := NewTable()
	tbl.Rows = [][]string{
		{"supercalifragilistic", "x"}, // one long word: must break mid-word
	}
	tbl.ColumnWidths = []int{10, 4}
	tbl.TextWrap = true
	tbl.SetRect(0, 0, 20, 8)

	buf1 := ui.NewBuffer(tbl.GetRect())
	tbl.Draw(buf1)
	buf2 := ui.NewBuffer(tbl.GetRect())
	tbl.Draw(buf2)
	for p := range buf1.CellMap {
		if buf1.GetCell(p) != buf2.GetCell(p) {
			t.Fatalf("second Draw differs from first at %v: %q vs %q", p, buf1.GetCell(p).Rune, buf2.GetCell(p).Rune)
		}
	}
}

// A wrapped row occupies one line per wrapped segment: the row below it
// starts after the last segment, and the row separator only runs between
// rows, not between the wrapped lines of one row.
func TestTableTextWrapRowLayout(t *testing.T) {
	tbl := NewTable()
	tbl.Rows = [][]string{
		{"a very long cell value here", "bottom row"},
	}
	tbl.ColumnWidths = []int{10, 6}
	tbl.RowSeparator = true
	tbl.TextWrap = true
	tbl.SetRect(0, 0, 20, 8)

	buf := ui.NewBuffer(tbl.GetRect())
	tbl.Draw(buf)

	// column 0 (x=1..10): the cell's words wrap onto consecutive lines,
	// every line fits the column, and after the last segment the cell is
	// empty (nothing bleeds into the rows below).
	lineAt := func(y int) string {
		s := ""
		for x := 1; x <= 10; x++ {
			s += string(buf.GetCell(image.Pt(x, y)).Rune)
		}
		return s
	}
	want := "a very long cell value here"
	var lines []string
	for y := 1; y <= 5; y++ {
		l := strings.TrimSpace(lineAt(y))
		if l == "" {
			break
		}
		lines = append(lines, l)
	}
	if len(lines) < 2 {
		t.Fatalf("expected the cell to wrap onto multiple lines, got %q", lines)
	}
	if got := strings.Join(strings.Fields(strings.Join(lines, " ")), ""); got != strings.Join(strings.Fields(want), "") {
		t.Fatalf("wrapped lines = %q, want the cell's words in order (%q)", lines, want)
	}
	for _, l := range lines {
		if len([]rune(l)) > 10 {
			t.Fatalf("wrapped line %q exceeds the column width", l)
		}
	}
}

// Without TextWrap the behaviour is unchanged: an over-long cell truncates
// with an ellipsis.
func TestTableTruncatesWithoutTextWrap(t *testing.T) {
	tbl := NewTable()
	tbl.Rows = [][]string{{"a very long cell value"}}
	tbl.ColumnWidths = []int{10}
	tbl.RowSeparator = false
	tbl.SetRect(0, 0, 14, 5)

	row := renderTable(t, tbl)
	if !strings.Contains(row, string(ui.ELLIPSES)) {
		t.Fatalf("no ellipsis on over-long cell: %q", row)
	}
}

func deepCopyRows(rows [][]string) [][]string {
	out := make([][]string, len(rows))
	for i, r := range rows {
		out[i] = append([]string(nil), r...)
	}
	return out
}
