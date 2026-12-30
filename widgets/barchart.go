// Copyright 2017 Zack Guo <zack.y.guo@gmail.com>. All rights reserved.
// Use of this source code is governed by a MIT license that can
// be found in the LICENSE file.

package widgets

import (
	"fmt"
	"image"

	rw "github.com/mattn/go-runewidth"

	. "github.com/gizak/termui/v3"
)

type BarChart struct {
	Block
	BarColors    Colors
	LabelStyles  Styles
	NumStyles    Styles // only Fg and Modifier are used
	NumFormatter func(float64) string
	Data         []float64
	Labels       []string
	BarWidth     int
	BarGap       int
	MaxVal       float64
}

func NewBarChart() *BarChart {
	return &BarChart{
		Block:        *NewBlock(),
		BarColors:    Theme.BarChart.Bars.Clone(),
		NumStyles:    Theme.BarChart.Nums.Clone(),
		LabelStyles:  Theme.BarChart.Labels.Clone(),
		NumFormatter: func(n float64) string { return fmt.Sprint(n) },
		BarGap:       1,
		BarWidth:     3,
	}
}

func (self *BarChart) Draw(buf *Buffer) {
	self.Block.Draw(buf)

	maxVal := self.MaxVal
	if maxVal == 0 {
		maxVal, _ = GetMaxFloat64FromSlice(self.Data)
	}

	barXCoordinate := self.Inner.Min.X

	for i, data := range self.Data {
		if data > 0 {
			// draw bar
			maxHeight := self.Inner.Dy() - 1
			height := int((data / maxVal) * float64(maxHeight))
			if maxHeight <= 0 {
				height = 0
			} else if height < 1 {
				// A positive value must stay visible even when it is < 1 cell.
				height = 1
			} else if height > maxHeight {
				height = maxHeight
			}
			for x := barXCoordinate; x < MinInt(barXCoordinate+self.BarWidth, self.Inner.Max.X); x++ {
				for y := self.Inner.Max.Y - 2; y > (self.Inner.Max.Y-2)-height; y-- {
					c := NewCell(' ', NewStyle(ColorClear, SelectColor(self.BarColors, i)))
					buf.SetCell(c, image.Pt(x, y))
				}
			}
		}
		// draw label
		if i < len(self.Labels) {
			labelXCoordinate := barXCoordinate +
				int((float64(self.BarWidth) / 2)) -
				int((float64(rw.StringWidth(self.Labels[i])) / 2))
			buf.SetString(
				self.Labels[i],
				SelectStyle(self.LabelStyles, i),
				image.Pt(labelXCoordinate, self.Inner.Max.Y-1),
			)
		}

		// draw number: centre it inside the bar and trim it to BarWidth so
		// long formatted values cannot bleed into the next bar.
		numberText := self.NumFormatter(data)
		if self.BarWidth > 0 {
			numberText = TrimString(numberText, self.BarWidth)
		}
		numberXCoordinate := barXCoordinate + (self.BarWidth-rw.StringWidth(numberText))/2
		if numberXCoordinate < barXCoordinate {
			numberXCoordinate = barXCoordinate
		}
		if numberXCoordinate < self.Inner.Max.X && numberText != "" {
			buf.SetString(
				numberText,
				NewStyle(
					SelectStyle(self.NumStyles, i+1).Fg,
					SelectColor(self.BarColors, i),
					SelectStyle(self.NumStyles, i+1).Modifier,
				),
				image.Pt(numberXCoordinate, self.Inner.Max.Y-2),
			)
		}

		barXCoordinate += (self.BarWidth + self.BarGap)
	}
}
