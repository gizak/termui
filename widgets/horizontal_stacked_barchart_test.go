// Copyright 2026 Zack Guo <zack.y.guo@gmail.com>. All rights reserved.
// Use of this source code is governed by a MIT license that can
// be found in the LICENSE file.

package widgets

import (
	"image"
	"testing"

	ui "github.com/gizak/termui/v3"
)

// Segments stack left to right in proportion to their share of the row
// total, each drawn in its own colour, with the row label at the left.
func TestHorizontalStackedBarSegments(t *testing.T) {
	b := NewHorizontalStackedBar()
	b.Labels = []string{"row0"}
	b.Data = [][]float64{{1, 3}} // 25% / 75% of the row total
	b.MaxVal = 4
	b.BarColors = []ui.Color{ui.ColorRed, ui.ColorBlue}
	b.SetRect(0, 0, 22, 7) // Inner (1,1)-(21,6); bars start after the 10-cell label column

	buf := ui.NewBuffer(b.GetRect())
	b.Draw(buf)

	// Bar row 0 occupies y=2..4 (Min.Y+1 .. +BarHeight); mid-row y=3.
	// Segment 0 spans x=12..13 (25% of 10 cells), segment 1 x=14..20.
	cases := []struct {
		x    int
		want ui.Color
	}{
		{11, ui.ColorRed},
		{12, ui.ColorRed},
		{13, ui.ColorBlue},
		{18, ui.ColorBlue},
	}
	for _, tc := range cases {
		cell := buf.GetCell(image.Pt(tc.x, 3))
		if cell.Style.Bg != tc.want {
			t.Fatalf("segment cell at x=%d: bg %v, want %v", tc.x, cell.Style.Bg, tc.want)
		}
	}
	if got := buf.GetCell(image.Pt(2, 3)).Rune; got != 'r' {
		t.Fatalf("row label rendered as %q at its start, want 'r'", got)
	}
}

// Degenerate data (empty, all zero) must not panic or wrap around.
func TestHorizontalStackedBarDegenerate(t *testing.T) {
	for _, tc := range [][][]float64{nil, {{}}, {{0, 0}}} {
		b := NewHorizontalStackedBar()
		b.Data = tc
		b.SetRect(0, 0, 20, 6)
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("Draw panicked: %v", r)
				}
			}()
			b.Draw(ui.NewBuffer(b.GetRect()))
		}()
	}
}
