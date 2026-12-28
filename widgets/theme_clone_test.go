// Copyright 2026 Zack Guo <zack.y.guo@gmail.com>. All rights reserved.
// Use of this source code is governed by a MIT license that can
// be found in the LICENSE file.

package widgets

import (
	"testing"

	ui "github.com/gizak/termui/v3"
)

// Widgets take their default colours and styles from the shared Theme.
// The slices handed to each widget must be cloned: they used to alias
// Theme (and through it, every sibling widget), so recolouring one plot
// recoloured all of them. See PR #324.
func TestWidgetColorSlicesAreClonedFromTheme(t *testing.T) {
	mkColors := func() []ui.Color {
		return []ui.Color{ui.ColorRed, ui.ColorGreen, ui.ColorBlue}
	}
	mkStyles := func() []ui.Style {
		return []ui.Style{
			ui.NewStyle(ui.ColorRed),
			ui.NewStyle(ui.ColorGreen),
			ui.NewStyle(ui.ColorBlue),
		}
	}
	resetTheme := func() {
		ui.Theme.BarChart.Bars = mkColors()
		ui.Theme.BarChart.Nums = mkStyles()
		ui.Theme.BarChart.Labels = mkStyles()
		ui.Theme.Plot.Lines = mkColors()
		ui.Theme.PieChart.Slices = mkColors()
		ui.Theme.StackedBarChart.Bars = mkColors()
		ui.Theme.StackedBarChart.Nums = mkStyles()
		ui.Theme.StackedBarChart.Labels = mkStyles()
	}

	// Every case creates two widgets from a fresh theme, mutates the first
	// widget's slice element, and returns what the second widget and Theme
	// show at that element. The default first colour/style is red.
	for _, tc := range []struct {
		name string
		run  func() (sibling, theme ui.Color)
	}{
		{"Plot.LineColors", func() (ui.Color, ui.Color) {
			a, b := NewPlot(), NewPlot()
			a.LineColors[0] = ui.ColorMagenta
			return b.LineColors[0], ui.Theme.Plot.Lines[0]
		}},
		{"BarChart.BarColors", func() (ui.Color, ui.Color) {
			a, b := NewBarChart(), NewBarChart()
			a.BarColors[0] = ui.ColorMagenta
			return b.BarColors[0], ui.Theme.BarChart.Bars[0]
		}},
		{"BarChart.NumStyles", func() (ui.Color, ui.Color) {
			a, b := NewBarChart(), NewBarChart()
			a.NumStyles[0].Fg = ui.ColorMagenta
			return b.NumStyles[0].Fg, ui.Theme.BarChart.Nums[0].Fg
		}},
		{"BarChart.LabelStyles", func() (ui.Color, ui.Color) {
			a, b := NewBarChart(), NewBarChart()
			a.LabelStyles[0].Fg = ui.ColorMagenta
			return b.LabelStyles[0].Fg, ui.Theme.BarChart.Labels[0].Fg
		}},
		{"StackedBarChart.Bars", func() (ui.Color, ui.Color) {
			a, b := NewStackedBarChart(), NewStackedBarChart()
			a.BarColors[0] = ui.ColorMagenta
			return b.BarColors[0], ui.Theme.StackedBarChart.Bars[0]
		}},
		{"StackedBarChart.NumStyles", func() (ui.Color, ui.Color) {
			a, b := NewStackedBarChart(), NewStackedBarChart()
			a.NumStyles[0].Fg = ui.ColorMagenta
			return b.NumStyles[0].Fg, ui.Theme.StackedBarChart.Nums[0].Fg
		}},
		{"StackedBarChart.LabelStyles", func() (ui.Color, ui.Color) {
			a, b := NewStackedBarChart(), NewStackedBarChart()
			a.LabelStyles[0].Fg = ui.ColorMagenta
			return b.LabelStyles[0].Fg, ui.Theme.StackedBarChart.Labels[0].Fg
		}},
		{"PieChart.Colors", func() (ui.Color, ui.Color) {
			a, b := NewPieChart(), NewPieChart()
			a.Colors[0] = ui.ColorMagenta
			return b.Colors[0], ui.Theme.PieChart.Slices[0]
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resetTheme()
			siblingGot, themeGot := tc.run()
			if siblingGot != ui.ColorRed {
				t.Errorf("mutating the first widget recoloured the second: got %v, want red", siblingGot)
			}
			if themeGot != ui.ColorRed {
				t.Errorf("mutating the first widget recoloured the theme: got %v, want red", themeGot)
			}
		})
	}
}
