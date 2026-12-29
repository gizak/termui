// Copyright 2026 Zack Guo <zack.y.guo@gmail.com>. All rights reserved.
// Use of this source code is governed by a MIT license that can
// be found in the LICENSE file.

package widgets

import (
	"fmt"
	"image"

	"testing"

	ui "github.com/gizak/termui/v3"
)

// A single slice's label is centred on the pie's centre: master anchored
// it at center.X, so longer labels leaned right. See PR #340.
func TestPieChartSingleSliceLabelCentered(t *testing.T) {
	p := NewPieChart()
	p.Data = []float64{1}
	p.LabelFormatter = func(i int, v float64) string { return "ABCD" }
	p.SetRect(0, 0, 31, 9)
	center := p.Inner.Min.Add(p.Inner.Size().Div(2))

	buf := ui.NewBuffer(p.GetRect())
	p.Draw(buf)

	if got := buf.GetCell(image.Pt(center.X-2, center.Y)).Rune; got != 'A' {
		t.Fatalf("label starts at %q, want 'A' two cells left of centre", got)
	}
	if got := buf.GetCell(image.Pt(center.X+1, center.Y)).Rune; got != 'D' {
		t.Fatalf("label ends at %q, want 'D'", got)
	}
}

// Every slice's label renders inside the widget.
func TestPieChartLabelsRender(t *testing.T) {
	p := NewPieChart()
	p.Data = []float64{1, 1, 1, 1}
	p.LabelFormatter = func(i int, v float64) string { return fmt.Sprint(i) }
	p.SetRect(0, 0, 31, 9)

	buf := ui.NewBuffer(p.GetRect())
	p.Draw(buf)

	seen := map[rune]bool{}
	for y := p.Inner.Min.Y; y < p.Inner.Max.Y; y++ {
		for x := p.Inner.Min.X; x < p.Inner.Max.X; x++ {
			seen[buf.GetCell(image.Pt(x, y)).Rune] = true
		}
	}
	for _, want := range []string{"0", "1", "2", "3"} {
		if !seen[rune(want[0])] {
			t.Fatalf("label %q not rendered inside the pie", want)
		}
	}
}
