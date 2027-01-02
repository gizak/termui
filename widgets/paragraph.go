// Copyright 2017 Zack Guo <zack.y.guo@gmail.com>. All rights reserved.
// Use of this source code is governed by a MIT license that can
// be found in the LICENSE file.

package widgets

import (
	"image"

	. "github.com/gizak/termui/v3"
)

type Paragraph struct {
	Block
	Text      string
	TextStyle Style
	WrapText  bool

	// TabWidth is the column width of a tab stop in Text. 0 means
	// DefaultTabWidth.
	TabWidth int

	// AutoScroll shows the last lines of Text when it overflows the
	// widget's height, so appended lines stay visible.
	AutoScroll bool
}

func NewParagraph() *Paragraph {
	return &Paragraph{
		Block:     *NewBlock(),
		TextStyle: Theme.Paragraph.Text,
		WrapText:  true,
	}
}

func (self *Paragraph) Draw(buf *Buffer) {
	self.Block.Draw(buf)

	cells := ExpandTabs(ParseStyles(self.Text, self.TextStyle), self.TabWidth)
	if self.WrapText {
		cells = WrapCells(cells, uint(self.Inner.Dx()))
	}

	rows := SplitCells(cells, '\n')

	start := 0
	if self.AutoScroll && self.Inner.Dy() > 0 && len(rows) > self.Inner.Dy() {
		start = len(rows) - self.Inner.Dy()
	}

	for y, row := range rows[start:] {
		if y+self.Inner.Min.Y >= self.Inner.Max.Y {
			break
		}
		row = TrimCells(row, self.Inner.Dx())
		for _, cx := range BuildCellWithXArray(row) {
			x, cell := cx.X, cx.Cell
			buf.SetCell(cell, image.Pt(x, y).Add(self.Inner.Min))
		}
	}
}
