// Copyright 2026 Zack Guo <zack.y.guo@gmail.com>. All rights reserved.
// Use of this source code is governed by a MIT license that can
// be found in the LICENSE file.

package widgets

import (
	"image"
	"testing"

	ui "github.com/gizak/termui/v3"
)

// A row's inline style tags must survive being the selected row: the
// selected style is the base the tags are parsed on, not a replacement.
// See issue #248.
func TestListSelectedRowKeepsInlineStyles(t *testing.T) {
	l := NewList()
	l.Rows = []string{
		"plain [tagged](fg:blue,bg:red) tail",
		"other [tagged](fg:red) row",
	}
	l.SelectedRow = 0
	l.TextStyle = ui.NewStyle(ui.ColorYellow)
	l.SelectedRowStyle = ui.NewStyle(ui.ColorWhite, ui.ColorGreen)
	l.SetRect(0, 0, 40, 4)

	buf := ui.NewBuffer(l.GetRect())
	l.Draw(buf)

	check := func(x, y int, wantFg, wantBg ui.Color, what string) {
		t.Helper()
		got := buf.GetCell(image.Pt(x, y))
		if got.Style.Fg != wantFg || got.Style.Bg != wantBg {
			t.Errorf("%s at (%d,%d): got fg=%v bg=%v, want fg=%v bg=%v", what, x, y, got.Style.Fg, got.Style.Bg, wantFg, wantBg)
		}
	}

	// Row 0 is selected: its plain text takes the selected style, and the
	// tagged text keeps the tag's colours. The border leaves one column, so
	// the row text starts at x=1.
	check(1, 1, ui.ColorWhite, ui.ColorGreen, "selected row, plain text")
	check(7, 1, ui.ColorBlue, ui.ColorRed, "selected row, tagged text")
	check(15, 1, ui.ColorWhite, ui.ColorGreen, "selected row, text after the tag")

	// Row 1 is not selected and is unaffected.
	check(1, 2, ui.ColorYellow, ui.ColorClear, "unselected row, plain text")
	check(7, 2, ui.ColorRed, ui.ColorClear, "unselected row, tagged text")
}

// Scrolling an empty list must never leave SelectedRow negative, which
// callers then use to index Rows. See issue #326.
func TestListScrollingNeverGoesNegative(t *testing.T) {
	l := NewList()
	l.ScrollDown()
	l.ScrollBottom()
	l.ScrollAmount(5)
	if l.SelectedRow != 0 {
		t.Fatalf("empty list: SelectedRow = %d, want 0", l.SelectedRow)
	}

	l.Rows = []string{"a", "b", "c"}
	l.ScrollAmount(10)
	if l.SelectedRow != 2 {
		t.Fatalf("ScrollAmount(10): SelectedRow = %d, want 2", l.SelectedRow)
	}
	l.ScrollAmount(-10)
	if l.SelectedRow != 0 {
		t.Fatalf("ScrollAmount(-10): SelectedRow = %d, want 0", l.SelectedRow)
	}
	l.Rows = nil
	l.ScrollBottom()
	if l.SelectedRow != 0 {
		t.Fatalf("ScrollBottom on emptied list: SelectedRow = %d, want 0", l.SelectedRow)
	}
}

// With WrapText on, the window must be computed in lines rather than rows:
// two rows that wrap to two lines each push a third, selected row off
// screen unless topRow advances past them. See issue #296.
func TestListWindowCountsWrappedLines(t *testing.T) {
	l := NewList()
	l.WrapText = true
	// Inner width is 10: the first two rows wrap to two lines each.
	l.Rows = []string{"aaaaaaaaaa b", "cccccccccc d", "e"}
	l.SelectedRow = 2
	l.SelectedRowStyle = ui.NewStyle(ui.ColorWhite, ui.ColorBlue)
	l.SetRect(0, 0, 12, 4) // inner height 2

	buf := ui.NewBuffer(l.GetRect())
	l.Draw(buf)

	if got := buf.GetCell(l.Inner.Min).Rune; got != 'e' {
		t.Errorf("top inner cell is %q, want the selected row 'e'", got)
	}
	if l.topRow != 2 {
		t.Errorf("topRow = %d, want 2", l.topRow)
	}
}
