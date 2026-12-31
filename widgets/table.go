// Copyright 2017 Zack Guo <zack.y.guo@gmail.com>. All rights reserved.
// Use of this source code is governed by a MIT license that can
// be found in the LICENSE file.

package widgets

import (
	"image"

	. "github.com/gizak/termui/v3"
)

/*
Table is like:
┌ Awesome Table ───────────────────────────────────────────────┐
│  Col0          | Col1 | Col2 | Col3  | Col4  | Col5  | Col6  |
│──────────────────────────────────────────────────────────────│
│  Some Item #1  | AAA  | 123  | CCCCC | EEEEE | GGGGG | IIIII |
│──────────────────────────────────────────────────────────────│
│  Some Item #2  | BBB  | 456  | DDDDD | FFFFF | HHHHH | JJJJJ |
└──────────────────────────────────────────────────────────────┘
*/
type Table struct {
	Block
	Rows [][]string

	// ColumnWidths is the width of each column in terminal cells, not counting
	// the one-cell gap that follows each column. Set one width per column. To
	// fill the table exactly, n widths should add up to Inner.Dx() - (n - 1).
	// If it is empty, all columns share the width equally.
	ColumnWidths []int

	TextStyle       Style
	TextWrap        bool
	RowSeparator    bool
	ColumnSeparator bool
	TextAlignment   Alignment
	RowStyles       map[int]Style
	FillRow         bool

	// ColumnResizer is called at the start of each Draw. Set ColumnWidths in it
	// to size columns from the table's current width, Inner.Dx(). Columns with
	// fixed widths do not need it.
	ColumnResizer func()
}

func NewTable() *Table {
	return &Table{
		Block:           *NewBlock(),
		TextStyle:       Theme.Table.Text,
		RowSeparator:    true,
		ColumnSeparator: true,
		RowStyles:       make(map[int]Style),
		ColumnResizer:   func() {},
	}
}

func (self *Table) Draw(buf *Buffer) {
	self.Block.Draw(buf)

	self.ColumnResizer()

	columnWidths := self.ColumnWidths
	if len(columnWidths) == 0 {
		columnCount := len(self.Rows[0])
		columnWidth := self.Inner.Dx() / columnCount
		for i := 0; i < columnCount; i++ {
			columnWidths = append(columnWidths, columnWidth)
		}
	}

	yCoordinate := self.Inner.Min.Y

	// draw rows
	for i := 0; i < len(self.Rows) && yCoordinate < self.Inner.Max.Y; i++ {
		row := self.Rows[i]

		rowStyle := self.TextStyle
		// get the row style if one exists
		if style, ok := self.RowStyles[i]; ok {
			rowStyle = style
		}

		// Parse and optionally wrap every cell up front: the row occupies
		// as many text lines as its tallest wrapped cell. Rows are never
		// modified; wrapping is a draw-time decision.
		rowCells := make([][]Cell, len(row))
		rowHeight := 1
		for j, cellText := range row {
			cells := ParseStyles(cellText, rowStyle)
			if self.TextWrap {
				cells = WrapCells(cells, uint(columnWidths[j]))
			}
			rowCells[j] = cells
			if n := countWrappedLines(cells); n > rowHeight {
				rowHeight = n
			}
		}

		if self.FillRow {
			blankCell := NewCell(' ', rowStyle)
			buf.Fill(blankCell, image.Rect(self.Inner.Min.X, yCoordinate, self.Inner.Max.X, yCoordinate+rowHeight))
		}

		separatorStyle := self.Block.BorderStyle

		// draw the row's text lines
		for line := 0; line < rowHeight && yCoordinate < self.Inner.Max.Y; line++ {
			colXCoordinate := self.Inner.Min.X

			// draw row cells
			for j := 0; j < len(rowCells); j++ {
				col := wrappedLine(rowCells[j], line)
				// draw row cell
				if len(col) > columnWidths[j] || self.TextAlignment == AlignLeft {
					for _, cx := range BuildCellWithXArray(col) {
						k, cell := cx.X, cx.Cell
						if k == columnWidths[j] || colXCoordinate+k == self.Inner.Max.X {
							cell.Rune = ELLIPSES
							buf.SetCell(cell, image.Pt(colXCoordinate+k-1, yCoordinate))
							break
						} else {
							buf.SetCell(cell, image.Pt(colXCoordinate+k, yCoordinate))
						}
					}
				} else if self.TextAlignment == AlignCenter {
					xCoordinateOffset := (columnWidths[j] - len(col)) / 2
					stringXCoordinate := xCoordinateOffset + colXCoordinate
					for _, cx := range BuildCellWithXArray(col) {
						k, cell := cx.X, cx.Cell
						buf.SetCell(cell, image.Pt(stringXCoordinate+k, yCoordinate))
					}
				} else if self.TextAlignment == AlignRight {
					stringXCoordinate := MinInt(colXCoordinate+columnWidths[j], self.Inner.Max.X) - len(col)
					for _, cx := range BuildCellWithXArray(col) {
						k, cell := cx.X, cx.Cell
						buf.SetCell(cell, image.Pt(stringXCoordinate+k, yCoordinate))
					}
				}
				colXCoordinate += columnWidths[j] + 1
			}

			// draw vertical separators on every line of the row. Hiding them
			// leaves the separator cell blank — column positions are
			// unchanged, so ColumnWidths keep their meaning.
			if self.ColumnSeparator {
				separatorXCoordinate := self.Inner.Min.X
				verticalCell := NewCell(VERTICAL_LINE, separatorStyle)
				for i, width := range columnWidths {
					if self.FillRow && i < len(columnWidths)-1 {
						verticalCell.Style.Bg = rowStyle.Bg
					} else {
						verticalCell.Style.Bg = self.Block.BorderStyle.Bg
					}

					separatorXCoordinate += width
					buf.SetCell(verticalCell, image.Pt(separatorXCoordinate, yCoordinate))
					separatorXCoordinate++
				}
			}

			yCoordinate++
		}

		// draw horizontal separator
		horizontalCell := NewCell(HORIZONTAL_LINE, separatorStyle)
		if self.RowSeparator && yCoordinate < self.Inner.Max.Y && i != len(self.Rows)-1 {
			buf.Fill(horizontalCell, image.Rect(self.Inner.Min.X, yCoordinate, self.Inner.Max.X, yCoordinate+1))
			yCoordinate++
		}
	}
}

// countWrappedLines reports how many text lines the cells occupy; a '\n'
// cell (inserted by WrapCells) starts a new one.
func countWrappedLines(cells []Cell) int {
	lines := 1
	for _, c := range cells {
		if c.Rune == '\n' {
			lines++
		}
	}
	return lines
}

// wrappedLine returns the cells of the line-th text line of cells, or nil
// when cells has no such line (a shorter column next to a taller one).
func wrappedLine(cells []Cell, line int) []Cell {
	start := 0
	for i := 0; i < line && start < len(cells); i++ {
		for ; start < len(cells) && cells[start].Rune != '\n'; start++ {
		}
		if start < len(cells) {
			start++ // skip the '\n'
		}
	}
	if start > len(cells) {
		return nil
	}
	end := start
	for ; end < len(cells) && cells[end].Rune != '\n'; end++ {
	}
	return cells[start:end]
}
