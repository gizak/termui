// Copyright 2026 Zack Guo <zack.y.guo@gmail.com>. All rights reserved.
// Use of this source code is governed by a MIT license that can
// be found in the LICENSE file.

package widgets

import (
	"image"
	"testing"

	ui "github.com/gizak/termui/v3"
)

// The number label is centred inside its bar, not anchored at the bar's
// centre. See issue #285.
func TestBarChartNumberCenteredInBar(t *testing.T) {
	bc := NewBarChart()
	bc.Data = []float64{10}
	bc.MaxVal = 10
	bc.BarWidth = 5
	bc.BarGap = 1
	bc.SetRect(0, 0, 10, 10) // Inner (1,1)-(9,9); bar x=1..5, value row y=7

	buf := ui.NewBuffer(bc.GetRect())
	bc.Draw(buf)

	if got := buf.GetCell(image.Pt(2, 7)).Rune; got != '1' {
		t.Fatalf("number label starts at x=2 with %q, want '1' (centred in BarWidth=5)", got)
	}
	if got := buf.GetCell(image.Pt(3, 7)).Rune; got != '0' {
		t.Fatalf("second label cell is %q, want '0'", got)
	}
	if got := buf.GetCell(image.Pt(4, 7)).Rune; got != ' ' {
		t.Fatalf("cell right of label is %q, want blank", got)
	}
}

// A long formatted value (for example a currency string) must not bleed into
// the next bar. See issue #285.
func TestBarChartLongNumberStaysInBar(t *testing.T) {
	bc := NewBarChart()
	bc.Data = []float64{10, 20}
	bc.MaxVal = 20
	bc.BarWidth = 3
	bc.BarGap = 1
	bc.BarColors = []ui.Color{ui.ColorRed, ui.ColorGreen}
	bc.NumFormatter = func(float64) string { return "$12.50" }
	bc.SetRect(0, 0, 12, 8) // bars at x=1..3 and x=5..7, value row y=5

	buf := ui.NewBuffer(bc.GetRect())
	bc.Draw(buf)

	for x, want := range map[int]rune{1: '$', 2: '1', 3: ui.ELLIPSES, 4: ' '} {
		if got := buf.GetCell(image.Pt(x, 5)).Rune; got != want {
			t.Errorf("first bar label at x=%d: got %q, want %q", x, got, want)
		}
	}
	// The second bar's first cell keeps its bar background, and its label
	// starts inside the bar instead of being overwritten from the left.
	if got := buf.GetCell(image.Pt(5, 5)).Style.Bg; got != ui.ColorGreen {
		t.Errorf("second bar starts with bg %v, want %v", got, ui.ColorGreen)
	}
	if got, want := buf.GetCell(image.Pt(5, 5)).Rune, '$'; got != want {
		t.Errorf("second bar label starts with %q, want %q", got, want)
	}
}

// Small positive values used to compute a height of 0 cells and disappear.
// They must render at least one row, and tall bars must not overwrite the
// border. See issue #285.
func TestBarChartSmallPositiveValueIsVisible(t *testing.T) {
	bc := NewBarChart()
	bc.Data = []float64{100, 1}
	bc.MaxVal = 100
	bc.BarWidth = 3
	bc.BarGap = 1
	bc.BarColors = []ui.Color{ui.ColorRed, ui.ColorGreen}
	bc.SetRect(0, 0, 12, 12) // Inner (1,1)-(11,11); value row y=9

	buf := ui.NewBuffer(bc.GetRect())
	bc.Draw(buf)

	// 1% of 9 rows = 0.09 -> clamped to one row at y=9.
	if got := buf.GetCell(image.Pt(5, 9)).Style.Bg; got != ui.ColorGreen {
		t.Errorf("small-value bar at y=9 has bg %v, want %v", got, ui.ColorGreen)
	}
	if got := buf.GetCell(image.Pt(5, 8)).Style.Bg; got == ui.ColorGreen {
		t.Errorf("small-value bar is taller than one row (y=8 already bar colour)")
	}
	// Full-height bar reaches the top inner row (y=1), not the border (y=0).
	if got := buf.GetCell(image.Pt(1, 1)).Style.Bg; got != ui.ColorRed {
		t.Errorf("full bar at top inner row has bg %v, want %v", got, ui.ColorRed)
	}
	if got := buf.GetCell(image.Pt(1, 0)).Rune; got == ' ' || got == 0 {
		t.Errorf("top border cell was overwritten by the bar: %q", got)
	}
}
