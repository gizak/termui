// Copyright 2017 Zack Guo <zack.y.guo@gmail.com>. All rights reserved.
// Use of this source code is governed by a MIT license that can
// be found in the LICENSE file.

package widgets

import (
	"fmt"
	"image"

	. "github.com/gizak/termui/v3"
)

type Gauge struct {
	Block
	Percent    int
	BarColor   Color
	Label      string
	LabelStyle Style
}

func NewGauge() *Gauge {
	return &Gauge{
		Block:      *NewBlock(),
		BarColor:   Theme.Gauge.Bar,
		LabelStyle: Theme.Gauge.Label,
	}
}

func (self *Gauge) Draw(buf *Buffer) {
	self.Block.Draw(buf)

	label := self.Label
	if label == "" {
		label = fmt.Sprintf("%d%%", self.Percent)
	}

	// plot bar
	barWidth := int((float64(self.Percent) / 100) * float64(self.Inner.Dx()))
	buf.Fill(
		NewCell(' ', NewStyle(ColorClear, self.BarColor)),
		image.Rect(self.Inner.Min.X, self.Inner.Min.Y, self.Inner.Min.X+barWidth, self.Inner.Max.Y),
	)

	// plot label
	labelXCoordinate := self.Inner.Min.X + (self.Inner.Dx() / 2) - int(float64(len(label))/2)
	labelYCoordinate := self.Inner.Min.Y + ((self.Inner.Dy() - 1) / 2)
	if labelYCoordinate < self.Inner.Max.Y {
		for i, char := range label {
			style := self.LabelStyle
			if labelXCoordinate+i+1 <= self.Inner.Min.X+barWidth {
				// Over the bar, use an explicit contrasting colour. Relying on
				// ModifierReverse made the label disappear with termbox-go
				// 1.1.1 and rendered it nearly invisible on light bars (#306, #315).
				style = NewStyle(contrastingText(self.BarColor), self.BarColor, self.LabelStyle.Modifier)
			}
			buf.SetCell(NewCell(char, style), image.Pt(labelXCoordinate+i, labelYCoordinate))
		}
	}
}

// contrastingText returns black or white, whichever reads better on c.
func contrastingText(c Color) Color {
	r, g, b := colorRGB(c)
	if (299*r+587*g+114*b)/1000 > 128 {
		return ColorBlack
	}
	return ColorWhite
}

// colorRGB approximates c with the xterm 256-colour palette the backend emits.
func colorRGB(c Color) (int, int, int) {
	basic := [16][3]int{
		{0, 0, 0}, {128, 0, 0}, {0, 128, 0}, {128, 128, 0}, {0, 0, 128}, {128, 0, 128}, {0, 128, 128}, {192, 192, 192},
		{128, 128, 128}, {255, 0, 0}, {0, 255, 0}, {255, 255, 0}, {0, 0, 255}, {255, 0, 255}, {0, 255, 255}, {255, 255, 255},
	}
	switch {
	case c < 0:
		return 0, 0, 0
	case c < 16:
		return basic[c][0], basic[c][1], basic[c][2]
	case c < 232:
		levels := [6]int{0, 95, 135, 175, 215, 255}
		i := int(c) - 16
		return levels[i/36], levels[(i/6)%6], levels[i%6]
	default:
		v := 8 + (int(c)-232)*10
		return v, v, v
	}
}
