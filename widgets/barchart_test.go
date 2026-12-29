package widgets

import (
	"fmt"
	"image"
	"testing"

	ui "github.com/gizak/termui/v3"
)

func TestBarChartFormattedValues(t *testing.T) {
	b := NewBarChart()
	b.BarWidth = 7
	b.Data = []float64{100, 1, 0}
	b.BarColors = []ui.Color{ui.ColorBlue, ui.ColorGreen, ui.ColorRed}
	b.NumFormatter = func(n float64) string { return fmt.Sprintf("%.0f%%", n) }
	b.SetRect(0, 0, 25, 8)
	buf := ui.NewBuffer(b.GetRect())
	b.Draw(buf)

	// Three seven-cell bars, separated by one column each.
	const want = " 100%   " + "  1%    " + "  0%   "
	for i, r := range want {
		if got := buf.GetCell(image.Pt(i+1, 5)).Rune; got != r {
			t.Errorf("column %d: got %q, want %q", i+1, got, r)
		}
	}
	// 1% rounds down to zero rows. It still needs a full-width base,
	// but zero must not acquire one.
	for x := 9; x <= 15; x++ {
		if got := buf.GetCell(image.Pt(x, 5)).Style.Bg; got != ui.ColorGreen {
			t.Errorf("1%% bar at x=%d: got background %v, want green", x, got)
		}
	}
	for _, p := range []image.Point{{9, 4}, {16, 5}, {17, 5}, {23, 5}} {
		if got := buf.GetCell(p); got != ui.CellClear {
			t.Errorf("cell %v: got %+v, want a clear cell", p, got)
		}
	}
}

func TestBarChartNumberWidth(t *testing.T) {
	b := NewBarChart()
	b.Data = []float64{1}
	b.SetRect(0, 0, 7, 6)
	for _, tc := range []struct {
		width  int
		number string
		want   string
	}{
		{5, "1", "  1  "},
		{5, "２", " ２   "}, // The full-width digit occupies two columns.
		{5, "123456", "1234…"},
		{8, "100%", "100% "}, // Only five columns of the bar fit in the chart.
	} {
		b.BarWidth = tc.width
		b.NumFormatter = func(float64) string { return tc.number }
		buf := ui.NewBuffer(b.GetRect())
		b.Draw(buf)
		for i, r := range []rune(tc.want) {
			if got := buf.GetCell(image.Pt(i+1, 3)).Rune; got != r {
				t.Errorf("%q at column %d: got %q, want %q", tc.number, i+1, got, r)
			}
		}
	}
}
