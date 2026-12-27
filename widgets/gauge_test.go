// Copyright 2026 Zack Guo <zack.y.guo@gmail.com>. All rights reserved.
// Use of this source code is governed by a MIT license that can
// be found in the LICENSE file.

package widgets

import (
	"image"
	"testing"

	ui "github.com/gizak/termui/v3"
)

// The part of the label that sits over the bar must be drawn in a colour
// that contrasts with the bar, without relying on reverse video. See #306 and #315.
func TestGaugeLabelContrastsWithBar(t *testing.T) {
	for _, tc := range []struct {
		bar  ui.Color
		want ui.Color
	}{
		{ui.ColorWhite, ui.ColorBlack}, // 192,192,192: light
		{ui.Color(11), ui.ColorBlack},  // bright green 0,255,0: light
		{ui.ColorGreen, ui.ColorWhite}, // 0,128,0: dark
		{ui.ColorBlue, ui.ColorWhite},  // 0,0,128: dark
		{ui.ColorBlack, ui.ColorWhite}, // 0,0,0: dark
	} {
		g := NewGauge()
		g.Percent = 60
		g.BarColor = tc.bar
		g.Label = "60%"
		g.SetRect(0, 0, 20, 4)

		buf := ui.NewBuffer(g.GetRect())
		g.Draw(buf)

		// The label is centred; its first character is over the bar.
		x := g.Inner.Min.X + g.Inner.Dx()/2 - 1
		y := g.Inner.Min.Y + (g.Inner.Dy()-1)/2
		got := buf.GetCell(image.Pt(x, y))
		if got.Rune != '6' {
			t.Fatalf("bar %v: expected the label at (%d,%d), found %q", tc.bar, x, y, got.Rune)
		}
		if got.Style.Fg != tc.want || got.Style.Bg != tc.bar {
			t.Errorf("bar %v: label over bar has fg=%v bg=%v, want fg=%v bg=%v", tc.bar, got.Style.Fg, got.Style.Bg, tc.want, tc.bar)
		}
		if got.Style.Modifier&ui.ModifierReverse != 0 {
			t.Errorf("bar %v: label over bar still uses ModifierReverse", tc.bar)
		}
	}
}
