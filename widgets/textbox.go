// Copyright 2026 Zack Guo <zack.y.guo@gmail.com>. All rights reserved.
// Use of this source code is governed by a MIT license that can
// be found in the LICENSE file.

package widgets

import (
	"image"
	"strings"

	rw "github.com/mattn/go-runewidth"

	. "github.com/gizak/termui/v3"
)

// TextBox is a single-line editable text field. Text is stored as cells, so
// the cursor moves over characters (never bytes) and multi-byte runes stay
// intact. The cursor is drawn as the cell under it with reverse video, so it
// needs no terminal-level cursor support. See #34, #129, #316.
type TextBox struct {
	Block
	TextStyle   Style
	CursorStyle Modifier // applied to the cell under the cursor (default: reverse video)

	cells  []Cell
	cursor int
}

func NewTextBox() *TextBox {
	return &TextBox{
		Block:       *NewBlock(),
		TextStyle:   Theme.Paragraph.Text,
		CursorStyle: ModifierReverse,
	}
}

// SetText replaces the content and puts the cursor at the end.
func (self *TextBox) SetText(s string) {
	self.cells = self.plainCells(s)
	self.cursor = len(self.cells)
}

// plainCells converts s to cells verbatim: typed text is never parsed as
// style markup.
func (self *TextBox) plainCells(s string) []Cell {
	cells := make([]Cell, 0, len(s))
	for _, r := range s {
		cells = append(cells, NewCell(r, self.TextStyle))
	}
	return cells
}

// Text returns the visible characters of the current content.
func (self *TextBox) Text() string {
	out := strings.Builder{}
	for _, c := range self.cells {
		out.WriteRune(c.Rune)
	}
	return out.String()
}

// InsertText inserts s at the cursor and moves the cursor past it.
func (self *TextBox) InsertText(s string) {
	inserted := self.plainCells(s)
	cells := make([]Cell, 0, len(self.cells)+len(inserted))
	cells = append(cells, self.cells[:self.cursor]...)
	cells = append(cells, inserted...)
	cells = append(cells, self.cells[self.cursor:]...)
	self.cells = cells
	self.cursor += len(inserted)
}

// Backspace deletes the character before the cursor; Delete deletes the one
// under it. Both are no-ops at the boundaries.
func (self *TextBox) Backspace() {
	if self.cursor == 0 {
		return
	}
	self.cells = append(self.cells[:self.cursor-1], self.cells[self.cursor:]...)
	self.cursor--
}

func (self *TextBox) Delete() {
	if self.cursor >= len(self.cells) {
		return
	}
	self.cells = append(self.cells[:self.cursor], self.cells[self.cursor+1:]...)
}

func (self *TextBox) MoveCursorLeft() {
	if self.cursor > 0 {
		self.cursor--
	}
}

func (self *TextBox) MoveCursorRight() {
	if self.cursor < len(self.cells) {
		self.cursor++
	}
}

func (self *TextBox) MoveCursorHome() { self.cursor = 0 }

func (self *TextBox) MoveCursorEnd() { self.cursor = len(self.cells) }

func (self *TextBox) Draw(buf *Buffer) {
	self.Block.Draw(buf)

	xCoordinate := self.Inner.Min.X
	for i, cell := range self.cells {
		if xCoordinate >= self.Inner.Max.X {
			break
		}
		if i == self.cursor {
			cell.Style.Modifier |= self.CursorStyle
		}
		buf.SetCell(cell, image.Pt(xCoordinate, self.Inner.Min.Y))
		xCoordinate += rw.RuneWidth(cell.Rune)
	}
	if self.cursor >= len(self.cells) && xCoordinate < self.Inner.Max.X {
		// Cursor past the end: draw a reverse-video space.
		buf.SetCell(NewCell(' ', NewStyle(self.TextStyle.Fg, self.TextStyle.Bg, self.CursorStyle)),
			image.Pt(xCoordinate, self.Inner.Min.Y))
	}
}
