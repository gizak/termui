package widgets

import (
	"image"
	"testing"

	ui "github.com/gizak/termui/v3"
)

func TestPlotDrawLeft(t *testing.T) {
	for _, marker := range []PlotMarker{MarkerDot, MarkerBraille} {
		for _, kind := range []PlotType{LineChart, ScatterPlot} {
			p := NewPlot()
			p.Marker, p.PlotType = marker, kind
			p.ShowAxes = false
			p.SetRect(3, 1, 10, 6)
			p.MaxVal = 2
			p.HorizontalScale = 2
			p.DrawDirection = DrawLeft
			p.Data = [][]float64{{2, 0}}
			buf := ui.NewBuffer(p.GetRect())
			p.Draw(buf)
			// Two samples occupy the last three columns of the five-cell plot.
			for _, point := range []image.Point{image.Pt(6, 2), image.Pt(8, 4)} {
				if buf.GetCell(point).Rune == ' ' {
					t.Errorf("marker %d, kind %d: missing point at %v", marker, kind, point)
				}
			}
			if buf.GetCell(image.Pt(4, 2)).Rune != ' ' {
				t.Errorf("marker %d, kind %d: unexpected point at left edge", marker, kind)
			}
		}
	}
}

func TestPlotDrawLeftKeepsLatestSamples(t *testing.T) {
	p := NewPlot()
	p.SetRect(0, 0, 5, 5)
	p.ShowAxes = false
	p.Marker = MarkerDot
	p.DrawDirection = DrawLeft
	p.Data = [][]float64{{0, 0, 1, 2}}
	buf := ui.NewBuffer(p.GetRect())
	p.Draw(buf)
	for x := 1; x <= 3; x++ {
		if buf.GetCell(image.Pt(x, 4-x)).Rune != p.DotMarkerRune {
			t.Errorf("expected sample at x=%d", x)
		}
	}
}

func TestPlotSingleBrailleSample(t *testing.T) {
	p := NewPlot()
	p.ShowAxes = false
	p.SetRect(0, 0, 5, 5)
	p.Data = [][]float64{nil, {1}}
	for direction, x := range map[DrawDirection]int{DrawRight: 1, DrawLeft: 3} {
		p.DrawDirection = direction
		buf := ui.NewBuffer(p.GetRect())
		p.Draw(buf)
		if got := buf.GetCell(image.Pt(x, 1)).Rune; got != '⠁' {
			t.Errorf("direction %d: got %q at x=%d, want a single dot", direction, got, x)
		}
	}
}
