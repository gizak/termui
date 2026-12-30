// Copyright 2017 Zack Guo <zack.y.guo@gmail.com>. All rights reserved.
// Use of this source code is governed by a MIT license that can
// be found in the LICENSE file.

package widgets

import (
	"image"

	rw "github.com/mattn/go-runewidth"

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
	Rows            [][]string
	ColumnWidths    []int
	TextStyle       Style
	TextWrap        bool
	RowSeparator    bool
	ColumnSeparator bool
	TextAlignment   Alignment
	RowStyles       map[int]Style
	FillRow         bool

	// ColumnResizer is called on each Draw. Can be used for custom column sizing.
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
		if len(self.Rows) == 0 {
			return
		}
		columnCount := len(self.Rows[0])
		if columnCount == 0 {
			return
		}
		// Reserve one cell between columns for the separator so the last
		// column does not run past Inner.Max.X and get clipped (#287).
		columnWidth := (self.Inner.Dx() - (columnCount - 1)) / columnCount
		if columnWidth < 1 {
			columnWidth = 1
		}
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

				// Clip to both the column and the widget's inner edge. Widths
				// are measured in display cells, so wide runes cannot spill
				// into the next column or over a separator (#287).
				maxWidth := columnWidths[j]
				if remaining := self.Inner.Max.X - colXCoordinate; remaining < maxWidth {
					maxWidth = remaining
				}
				if maxWidth > 0 && colXCoordinate < self.Inner.Max.X {
					col = fitCells(col, maxWidth)
					colWidth := CellsWidth(col)
					stringXCoordinate := colXCoordinate
					switch self.TextAlignment {
					case AlignCenter:
						stringXCoordinate += (maxWidth - colWidth) / 2
					case AlignRight:
						stringXCoordinate += maxWidth - colWidth
					}
					for _, cx := range BuildCellWithXArray(col) {
						k, cell := cx.X, cx.Cell
						if k >= colWidth {
							break
						}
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

// fitCells truncates cells to width display columns. If anything is cut off,
// the last cell becomes an ellipsis, matching the previous table look.
func fitCells(cells []Cell, width int) []Cell {
	if width <= 0 {
		return nil
	}
	if CellsWidth(cells) <= width {
		return cells
	}
	limit := width - 1
	out := make([]Cell, 0, len(cells))
	used := 0
	for _, c := range cells {
		cw := rw.RuneWidth(c.Rune)
		if used+cw > limit {
			break
		}
		out = append(out, c)
		used += cw
	}
	style := StyleClear
	if len(out) > 0 {
		style = out[len(out)-1].Style
	} else if len(cells) > 0 {
		style = cells[0].Style
	}
	return append(out, NewCell(ELLIPSES, style))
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
