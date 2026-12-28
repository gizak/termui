// Copyright 2017 Zack Guo <zack.y.guo@gmail.com>. All rights reserved.
// Use of this source code is governed by a MIT license that can
// be found in the LICENSE file.

package widgets

import (
	"fmt"
	"image"

	. "github.com/gizak/termui/v3"
)

// Plot has two modes: line(default) and scatter.
// Plot also has two marker types: braille(default) and dot.
// A single braille character is a 2x4 grid of dots, so using braille
// gives 2x X resolution and 4x Y resolution over dot mode.
type Plot struct {
	Block

	Data       [][]float64
	DataLabels []string
	MaxVal     float64

	// MinVal is the value at the bottom of the Y axis. Zero means automatic:
	// the axis starts at min(0, smallest value in Data), so non-negative data
	// keeps its zero baseline and negative values become visible (#305).
	// Set MinVal to zoom in on a range.
	MinVal float64

	LineColors Colors
	AxesColor  Color // TODO
	ShowAxes   bool

	Marker          PlotMarker
	DotMarkerRune   rune
	PlotType        PlotType
	HorizontalScale int
	DrawDirection   DrawDirection
}

const (
	xAxisLabelsHeight = 1
	yAxisLabelsWidth  = 4
	xAxisLabelsGap    = 2
	yAxisLabelsGap    = 1
)

type PlotType uint

const (
	LineChart PlotType = iota
	ScatterPlot
)

type PlotMarker uint

const (
	MarkerBraille PlotMarker = iota
	MarkerDot
)

type DrawDirection uint

const (
	// DrawLeft anchors the newest sample at the right edge and shows the tail of each series.
	DrawLeft DrawDirection = iota
	DrawRight
)

func NewPlot() *Plot {
	return &Plot{
		Block:           *NewBlock(),
		LineColors:      Theme.Plot.Lines.Clone(),
		AxesColor:       Theme.Plot.Axes,
		Marker:          MarkerBraille,
		DotMarkerRune:   DOT,
		Data:            [][]float64{},
		HorizontalScale: 1,
		DrawDirection:   DrawRight,
		ShowAxes:        true,
		PlotType:        LineChart,
	}
}

func (self *Plot) visibleLine(line []float64, area image.Rectangle) ([]float64, int) {
	if self.DrawDirection != DrawLeft || len(line) == 0 {
		return line, area.Min.X
	}
	if area.Dx() <= 0 || self.HorizontalScale <= 0 {
		return nil, area.Min.X
	}
	// Include the rightmost sample even when the width is not a multiple of the scale.
	count := 1 + (area.Dx()-1)/self.HorizontalScale
	if len(line) > count {
		line = line[len(line)-count:]
	}
	return line, area.Max.X - 1 - (len(line)-1)*self.HorizontalScale
}

// yRange resolves the axis bounds. Either bound set to zero means automatic:
// max comes from the data (never negative, like GetMaxFloat64From2dSlice) and
// min comes from min(0, smallest value), so non-negative data keeps its zero
// baseline (#305). Clamping here keeps the scale finite for empty, all-zero,
// single-valued, or inverted ranges (#282); renderers trust their arguments.
func (self *Plot) yRange() (minVal, maxVal float64) {
	minVal = self.MinVal
	maxVal = self.MaxVal
	if maxVal == 0 {
		maxVal, _ = GetMaxFloat64From2dSlice(self.Data)
	}
	if minVal == 0 {
		minVal, _ = GetMinFloat64From2dSlice(self.Data)
	}
	if maxVal <= minVal {
		maxVal = minVal + 1
	}
	return minVal, maxVal
}

func (self *Plot) renderBraille(buf *Buffer, drawArea image.Rectangle, minVal, maxVal float64) {
	canvas := NewCanvas()
	canvas.Rectangle = drawArea
	h := maxVal - minVal

	switch self.PlotType {
	case ScatterPlot:
		for i, data := range self.Data {
			line, startX := self.visibleLine(data, drawArea)
			for j, val := range line {
				height := int(((val - minVal) / h) * float64(drawArea.Dy()-1))
				canvas.SetPoint(
					image.Pt(
						(startX+(j*self.HorizontalScale))*2,
						(drawArea.Max.Y-height-1)*4,
					),
					SelectColor(self.LineColors, i),
				)
			}
		}
	case LineChart:
		for i, data := range self.Data {
			line, startX := self.visibleLine(data, drawArea)
			color := SelectColor(self.LineColors, i)
			var previous image.Point
			for j, val := range line {
				height := int(((val - minVal) / h) * float64(drawArea.Dy()-1))
				point := image.Pt((startX+j*self.HorizontalScale)*2, (drawArea.Max.Y-height-1)*4)
				if j > 0 {
					canvas.SetLine(previous, point, color)
				}
				previous = point
			}
			// SetLine excludes the right endpoint. Include the newest sample,
			// even if this is the only point that fits.
			if len(line) > 0 {
				canvas.SetPoint(previous, color)
			}
		}
	}

	canvas.Draw(buf)
}

func (self *Plot) renderDot(buf *Buffer, drawArea image.Rectangle, minVal, maxVal float64) {
	h := maxVal - minVal
	switch self.PlotType {
	case ScatterPlot:
		for i, data := range self.Data {
			line, startX := self.visibleLine(data, drawArea)
			for j, val := range line {
				height := int(((val - minVal) / h) * float64(drawArea.Dy()-1))
				point := image.Pt(startX+(j*self.HorizontalScale), drawArea.Max.Y-1-height)
				if point.In(drawArea) {
					buf.SetCell(
						NewCell(self.DotMarkerRune, NewStyle(SelectColor(self.LineColors, i))),
						point,
					)
				}
			}
		}
	case LineChart:
		for i, data := range self.Data {
			line, startX := self.visibleLine(data, drawArea)
			for j := 0; j < len(line) && j*self.HorizontalScale < drawArea.Dx(); j++ {
				val := line[j]
				height := int(((val - minVal) / h) * float64(drawArea.Dy()-1))
				buf.SetCell(
					NewCell(self.DotMarkerRune, NewStyle(SelectColor(self.LineColors, i))),
					image.Pt(startX+(j*self.HorizontalScale), drawArea.Max.Y-1-height),
				)
			}
		}
	}
}

func (self *Plot) plotAxes(buf *Buffer, minVal, maxVal float64) {
	// draw origin cell
	buf.SetCell(
		NewCell(BOTTOM_LEFT, NewStyle(ColorWhite)),
		image.Pt(self.Inner.Min.X+yAxisLabelsWidth, self.Inner.Max.Y-xAxisLabelsHeight-1),
	)
	// draw x axis line
	for i := yAxisLabelsWidth + 1; i < self.Inner.Dx(); i++ {
		buf.SetCell(
			NewCell(HORIZONTAL_DASH, NewStyle(ColorWhite)),
			image.Pt(i+self.Inner.Min.X, self.Inner.Max.Y-xAxisLabelsHeight-1),
		)
	}
	// draw y axis line
	for i := 0; i < self.Inner.Dy()-xAxisLabelsHeight-1; i++ {
		buf.SetCell(
			NewCell(VERTICAL_DASH, NewStyle(ColorWhite)),
			image.Pt(self.Inner.Min.X+yAxisLabelsWidth, i+self.Inner.Min.Y),
		)
	}
	// draw x axis labels
	// draw 0
	buf.SetString(
		"0",
		NewStyle(ColorWhite),
		image.Pt(self.Inner.Min.X+yAxisLabelsWidth, self.Inner.Max.Y-1),
	)
	// draw rest
	for x := self.Inner.Min.X + yAxisLabelsWidth + (xAxisLabelsGap)*self.HorizontalScale + 1; x < self.Inner.Max.X-1; {
		label := fmt.Sprintf(
			"%d",
			(x-(self.Inner.Min.X+yAxisLabelsWidth)-1)/(self.HorizontalScale)+1,
		)
		buf.SetString(
			label,
			NewStyle(ColorWhite),
			image.Pt(x, self.Inner.Max.Y-1),
		)
		x += (len(label) + xAxisLabelsGap) * self.HorizontalScale
	}
	// draw y axis labels
	if rows := self.Inner.Dy() - xAxisLabelsHeight - 1; rows > 0 {
		verticalScale := (maxVal - minVal) / float64(rows)
		for i := 0; i*(yAxisLabelsGap+1) < self.Inner.Dy()-1; i++ {
			label := fmt.Sprintf("%.2f", minVal+float64(i)*verticalScale*(yAxisLabelsGap+1))
			if len(label) > yAxisLabelsWidth {
				label = label[:yAxisLabelsWidth]
			}
			buf.SetString(
				label,
				NewStyle(ColorWhite),
				image.Pt(self.Inner.Min.X, self.Inner.Max.Y-(i*(yAxisLabelsGap+1))-2),
			)
		}
	}
}

func (self *Plot) Draw(buf *Buffer) {
	self.Block.Draw(buf)

	minVal, maxVal := self.yRange()

	if self.ShowAxes {
		self.plotAxes(buf, minVal, maxVal)
	}

	drawArea := self.Inner
	if self.ShowAxes {
		drawArea = image.Rect(
			self.Inner.Min.X+yAxisLabelsWidth+1, self.Inner.Min.Y,
			self.Inner.Max.X, self.Inner.Max.Y-xAxisLabelsHeight-1,
		)
	}

	switch self.Marker {
	case MarkerBraille:
		self.renderBraille(buf, drawArea, minVal, maxVal)
	case MarkerDot:
		self.renderDot(buf, drawArea, minVal, maxVal)
	}
}
