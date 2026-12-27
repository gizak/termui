// Copyright 2017 Zack Guo <zack.y.guo@gmail.com>. All rights reserved.
// Use of this source code is governed by a MIT license that can
// be found in the LICENSE file.

package widgets

import (
	"image"

	rw "github.com/mattn/go-runewidth"

	. "github.com/gizak/termui/v3"
)

type List struct {
	Block
	Rows             []string
	WrapText         bool
	TextStyle        Style
	SelectedRow      int
	topRow           int
	SelectedRowStyle Style
}

func NewList() *List {
	return &List{
		Block:            *NewBlock(),
		TextStyle:        Theme.List.Text,
		SelectedRowStyle: Theme.List.Text,
	}
}

func (self *List) Draw(buf *Buffer) {
	self.Block.Draw(buf)

	// Parse and wrap every row once, so the window logic below and the
	// drawing agree on how many lines each row takes (#296).
	rows := make([][]Cell, len(self.Rows))
	heights := make([]int, len(self.Rows))
	for i, row := range self.Rows {
		// Inline style tags are parsed on top of the row's style, so the
		// selected row keeps its tagged colours instead of being flattened
		// to SelectedRowStyle.
		style := self.TextStyle
		if i == self.SelectedRow {
			style = self.SelectedRowStyle
		}
		rows[i] = ExpandTabs(ParseStyles(row, style), 0)
		if self.WrapText {
			rows[i] = WrapCells(rows[i], uint(self.Inner.Dx()))
		}
		heights[i] = 1
		for _, c := range rows[i] {
			if c.Rune == '\n' {
				heights[i]++
			}
		}
	}
	linesThrough := func(from, to int) int {
		n := 0
		for i := from; i < to && i < len(rows); i++ {
			n += heights[i]
		}
		return n
	}

	// Adjust the view so the selected row is on screen, counting lines
	// rather than rows because wrapped rows span several lines.
	if self.topRow >= len(rows) {
		self.topRow = MaxInt(0, len(rows)-1)
	}
	if self.SelectedRow < self.topRow {
		self.topRow = self.SelectedRow
	}
	for self.topRow < self.SelectedRow && linesThrough(self.topRow, self.SelectedRow+1) > self.Inner.Dy() {
		self.topRow++
	}

	// draw rows
	point := self.Inner.Min
	for row := self.topRow; row < len(rows) && point.Y < self.Inner.Max.Y; row++ {
		cells := rows[row]
		for j := 0; j < len(cells) && point.Y < self.Inner.Max.Y; j++ {
			style := cells[j].Style
			if cells[j].Rune == '\n' {
				point = image.Pt(self.Inner.Min.X, point.Y+1)
			} else {
				if point.X+1 == self.Inner.Max.X+1 && len(cells) > self.Inner.Dx() {
					buf.SetCell(NewCell(ELLIPSES, style), point.Add(image.Pt(-1, 0)))
					break
				} else {
					buf.SetCell(NewCell(cells[j].Rune, style), point)
					point = point.Add(image.Pt(rw.RuneWidth(cells[j].Rune), 0))
				}
			}
		}
		point = image.Pt(self.Inner.Min.X, point.Y+1)
	}

	// draw UP_ARROW if needed
	if self.topRow > 0 {
		buf.SetCell(
			NewCell(UP_ARROW, NewStyle(ColorWhite)),
			image.Pt(self.Inner.Max.X-1, self.Inner.Min.Y),
		)
	}

	// draw DOWN_ARROW if more lines remain below than fit
	if linesThrough(self.topRow, len(rows)) > self.Inner.Dy() {
		buf.SetCell(
			NewCell(DOWN_ARROW, NewStyle(ColorWhite)),
			image.Pt(self.Inner.Max.X-1, self.Inner.Max.Y-1),
		)
	}
}

// ScrollAmount scrolls by amount given. If amount is < 0, then scroll up.
// There is no need to set self.topRow, as this will be set automatically when drawn,
// since if the selected item is off screen then the topRow variable will change accordingly.
func (self *List) ScrollAmount(amount int) {
	if len(self.Rows) == 0 {
		self.SelectedRow = 0
		return
	}
	if len(self.Rows)-int(self.SelectedRow) <= amount {
		self.SelectedRow = len(self.Rows) - 1
	} else if int(self.SelectedRow)+amount < 0 {
		self.SelectedRow = 0
	} else {
		self.SelectedRow += amount
	}
}

func (self *List) ScrollUp() {
	self.ScrollAmount(-1)
}

func (self *List) ScrollDown() {
	self.ScrollAmount(1)
}

func (self *List) ScrollPageUp() {
	// If an item is selected below top row, then go to the top row.
	if self.SelectedRow > self.topRow {
		self.SelectedRow = self.topRow
	} else {
		self.ScrollAmount(-self.Inner.Dy())
	}
}

func (self *List) ScrollPageDown() {
	self.ScrollAmount(self.Inner.Dy())
}

func (self *List) ScrollHalfPageUp() {
	self.ScrollAmount(-int(FloorFloat64(float64(self.Inner.Dy()) / 2)))
}

func (self *List) ScrollHalfPageDown() {
	self.ScrollAmount(int(FloorFloat64(float64(self.Inner.Dy()) / 2)))
}

func (self *List) ScrollTop() {
	self.SelectedRow = 0
}

func (self *List) ScrollBottom() {
	self.SelectedRow = MaxInt(0, len(self.Rows)-1)
}
