// Copyright 2026 Zack Guo <zack.y.guo@gmail.com>. All rights reserved.
// Use of this source code is governed by a MIT license that can
// be found in the LICENSE file.

package widgets

import (
	"image"
	"testing"

	ui "github.com/gizak/termui/v3"
)

// Plot must tolerate empty and single-point series in both marker modes,
// and data that is entirely zero. See issue #282.
func TestPlotDrawsShortAndEmptySeries(t *testing.T) {
	for _, tc := range []struct {
		name   string
		marker PlotMarker
		data   [][]float64
	}{
		{"empty", MarkerBraille, nil},
		{"empty series", MarkerBraille, [][]float64{{}}},
		{"single point", MarkerBraille, [][]float64{{3}}},
		{"mixed", MarkerBraille, [][]float64{{}, {3}, {1, 2, 3}}},
		{"all zero", MarkerBraille, [][]float64{{0, 0, 0}}},
		{"dots: single point", MarkerDot, [][]float64{{3}}},
		{"dots: all zero", MarkerDot, [][]float64{{0, 0, 0}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := NewPlot()
			p.Marker = tc.marker
			p.Data = tc.data
			p.SetRect(0, 0, 40, 10)
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("Draw panicked: %v", r)
				}
			}()
			p.Draw(ui.NewBuffer(p.GetRect()))
		})
	}
}

// A single-point line series is drawn as a point, so something must land
// in the drawing area.
func TestPlotSinglePointSeriesRendersSomething(t *testing.T) {
	p := NewPlot()
	p.Data = [][]float64{{3}}
	p.SetRect(0, 0, 40, 10)
	buf := ui.NewBuffer(p.GetRect())
	p.Draw(buf)

	// The drawing area excludes the 4-wide y axis and 1-tall x axis.
	drawn := 0
	for x := 5; x < 40; x++ {
		for y := 0; y < 9; y++ {
			if c := buf.GetCell(image.Pt(x, y)); c.Rune != ' ' {
				drawn++
			}
		}
	}
	if drawn == 0 {
		t.Fatal("single-point series drew nothing in the plot area")
	}
}

// Tests for DrawLeft, from #350.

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
