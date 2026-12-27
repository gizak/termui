// Copyright 2026 Zack Guo <zack.y.guo@gmail.com>. All rights reserved.
// Use of this source code is governed by a MIT license that can
// be found in the LICENSE file.

package widgets

import (
	"image"
	"testing"

	ui "github.com/gizak/termui/v3"
)

// Tabs advance to the next tab stop instead of being dropped. See issue #250.
func TestParagraphExpandsTabs(t *testing.T) {
	for _, tc := range []struct {
		name  string
		width int
		tabAt int
	}{
		{"default width", 0, 8},
		{"width 4", 4, 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := NewParagraph()
			p.Text = "a\tb\n\tc"
			p.WrapText = false
			p.TabWidth = tc.width
			p.SetRect(0, 0, 20, 4)

			buf := ui.NewBuffer(p.GetRect())
			p.Draw(buf)

			// The border leaves one column; row 0 starts at the inner top.
			origin := p.Inner.Min
			if got := buf.GetCell(origin.Add(image.Pt(tc.tabAt, 0))).Rune; got != 'b' {
				t.Errorf("row 0, column %d: got %q, want 'b'", tc.tabAt, got)
			}
			if got := buf.GetCell(origin.Add(image.Pt(1, 0))).Rune; got != ' ' {
				t.Errorf("row 0, column 1: got %q, want a space (tab expanded)", got)
			}
			if got := buf.GetCell(origin.Add(image.Pt(tc.tabAt, 1))).Rune; got != 'c' {
				t.Errorf("row 1, column %d: got %q, want 'c' (tab stop measured from line start)", tc.tabAt, got)
			}
		})
	}
}

// List rows expand tabs the same way.
func TestListExpandsTabs(t *testing.T) {
	l := NewList()
	l.Rows = []string{"x\ty"}
	l.SetRect(0, 0, 20, 3)
	buf := ui.NewBuffer(l.GetRect())
	l.Draw(buf)
	if got := buf.GetCell(l.Inner.Min.Add(image.Pt(8, 0))).Rune; got != 'y' {
		t.Errorf("column 8: got %q, want 'y'", got)
	}
}
