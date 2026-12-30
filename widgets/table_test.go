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

// Over-long cells must be truncated inside their own column for every
// alignment. Wide (CJK) runes count as two display cells, so counting runes
// used to let them spill across separators and into the next column. See #287.
func TestTableWideCellsDoNotOverflowColumns(t *testing.T) {
	for _, alignment := range []ui.Alignment{ui.AlignLeft, ui.AlignCenter, ui.AlignRight} {
		tbl := NewTable()
		tbl.Rows = [][]string{{"你好吗", "12345"}}
		tbl.ColumnWidths = []int{5, 5}
		tbl.TextAlignment = alignment
		tbl.RowSeparator = false
		tbl.SetRect(0, 0, 16, 4) // col0 x=1..5, sep x=6, col1 x=7..11, sep x=12

		buf := ui.NewBuffer(tbl.GetRect())
		tbl.Draw(buf)

		want := []struct {
			x int
			r rune
		}{
			{1, '你'}, {3, '好'}, {5, ui.ELLIPSES},
			{6, ui.VERTICAL_LINE}, {7, '1'}, {8, '2'},
		}
		for _, tc := range want {
			if got := buf.GetCell(image.Pt(tc.x, 1)).Rune; got != tc.r {
				t.Errorf("alignment %v: cell x=%d is %q, want %q", alignment, tc.x, got, tc.r)
			}
		}
	}
}

// Long ASCII cells truncate with an ellipsis and never overwrite the column
// separator, regardless of alignment. See #287.
func TestTableLongASCIIFitsColumn(t *testing.T) {
	for _, alignment := range []ui.Alignment{ui.AlignLeft, ui.AlignCenter, ui.AlignRight} {
		tbl := NewTable()
		tbl.Rows = [][]string{{"abcdefgh", "12345"}}
		tbl.ColumnWidths = []int{5, 5}
		tbl.TextAlignment = alignment
		tbl.RowSeparator = false
		tbl.SetRect(0, 0, 16, 4)

		buf := ui.NewBuffer(tbl.GetRect())
		tbl.Draw(buf)

		want := []struct {
			x int
			r rune
		}{
			{1, 'a'}, {2, 'b'}, {3, 'c'}, {4, 'd'}, {5, ui.ELLIPSES},
			{6, ui.VERTICAL_LINE}, {7, '1'}, {8, '2'},
		}
		for _, tc := range want {
			if got := buf.GetCell(image.Pt(tc.x, 1)).Rune; got != tc.r {
				t.Errorf("alignment %v: cell x=%d is %q, want %q", alignment, tc.x, got, tc.r)
			}
		}
	}
}

// Automatic column widths must leave room for the separator cells; otherwise
// the last column starts too far right and gets clipped. See #287.
func TestTableAutoColumnWidthsReserveSeparators(t *testing.T) {
	tbl := NewTable()
	tbl.Rows = [][]string{{"aaaaa", "bbbbb", "ccccc"}}
	tbl.RowSeparator = false
	tbl.SetRect(0, 0, 20, 4) // Inner width 18: (18-2)/3 = 5 cells per column

	buf := ui.NewBuffer(tbl.GetRect())
	tbl.Draw(buf)

	want := []struct {
		x int
		r rune
	}{
		{1, 'a'}, {5, 'a'}, {6, ui.VERTICAL_LINE},
		{7, 'b'}, {11, 'b'}, {12, ui.VERTICAL_LINE},
		{13, 'c'}, {17, 'c'}, {18, ui.VERTICAL_LINE},
	}
	for _, tc := range want {
		if got := buf.GetCell(image.Pt(tc.x, 1)).Rune; got != tc.r {
			t.Errorf("cell x=%d is %q, want %q", tc.x, got, tc.r)
		}
	}
}

func deepCopyRows(rows [][]string) [][]string {
	out := make([][]string, len(rows))
	for i, r := range rows {
		out[i] = append([]string(nil), r...)
	}
	return out
}

// Separators render by default and disappear with ColumnSeparator=false,
// but the cells of each column stay in place: hiding is not reclaiming
// (ColumnWidths keep their meaning). See #319, #246.
func TestTableColumnSeparator(t *testing.T) {
	newTable := func() *Table {
		tbl := NewTable()
		tbl.Rows = [][]string{{"abcd", "efgh", "ijkl"}}
		tbl.ColumnWidths = []int{4, 4, 4}
		tbl.RowSeparator = false
		tbl.SetRect(0, 0, 16, 4)
		return tbl
	}

	// Default: vertical separators after each 4-wide column at x=5, 10, 15.
	buf := ui.NewBuffer(newTable().GetRect())
	newTable().Draw(buf)
	for _, x := range []int{5, 10} {
		if got := buf.GetCell(image.Pt(x, 1)).Rune; got != ui.VERTICAL_LINE {
			t.Fatalf("default: separator at x=%d is %q, want %q", x, got, ui.VERTICAL_LINE)
		}
	}

	// Hidden: those cells go blank and the columns do not move.
	tbl := newTable()
	tbl.ColumnSeparator = false
	buf = ui.NewBuffer(tbl.GetRect())
	tbl.Draw(buf)
	for _, x := range []int{5, 10} {
		if got := buf.GetCell(image.Pt(x, 1)).Rune; got != ' ' {
			t.Fatalf("hidden: separator cell at x=%d is %q, want blank", x, got)
		}
	}
	for col, want := range map[int]rune{0: 'a', 1: 'e', 2: 'i'} {
		if got := buf.GetCell(image.Pt(col*5+1, 1)).Rune; got != want {
			t.Fatalf("hidden: column %d starts with %q, want %q (positions must not move)", col, got, want)
		}
	}
}

// With FillRow, hidden separator cells still carry the row background so
// the row looks continuous.
func TestTableColumnSeparatorHiddenWithFillRow(t *testing.T) {
	tbl := NewTable()
	tbl.Rows = [][]string{{"abcd", "efgh"}}
	tbl.ColumnWidths = []int{4, 4}
	tbl.RowSeparator = false
	tbl.ColumnSeparator = false
	tbl.FillRow = true
	tbl.TextStyle = ui.NewStyle(ui.ColorWhite, ui.ColorBlue)
	tbl.SetRect(0, 0, 12, 4)

	buf := ui.NewBuffer(tbl.GetRect())
	tbl.Draw(buf)
	cell := buf.GetCell(image.Pt(5, 1))
	if cell.Rune != ' ' || cell.Style.Bg != ui.ColorBlue {
		t.Fatalf("hidden separator with FillRow: got rune %q bg %v, want blank with the row background", cell.Rune, cell.Style.Bg)
	}
}
