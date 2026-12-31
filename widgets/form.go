// Copyright 2026 Zack Guo <zack.y.guo@gmail.com>. All rights reserved.
// Use of this source code is governed by a MIT license that can
// be found in the LICENSE file.

package widgets

import (
	"image"
	"strings"
	"unicode"

	rw "github.com/mattn/go-runewidth"

	ui "github.com/gizak/termui/v3"
)

// FormField is one named row of a Form, backed by a TextBox.
type FormField struct {
	Name    string
	TextBox *TextBox
}

// Form renders named fields and routes keys to the active one. It starts
// unfocused: HandleKey consumes nothing until Enter focuses the active
// field, and Escape unfocuses, so an app can keep "q" for quitting.
// Enter on a focused form submits. See #34, #316.
type Form struct {
	ui.Block
	Fields      []*FormField
	ActiveField int
	Focused     bool
	OnSubmit    func(fields []*FormField)
}

func NewForm(names ...string) *Form {
	f := &Form{Block: *ui.NewBlock()}
	for _, name := range names {
		tb := NewTextBox()
		f.Fields = append(f.Fields, &FormField{Name: name, TextBox: tb})
	}
	return f
}

// Values returns each field's current text, in field order.
func (self *Form) Values() []string {
	out := make([]string, len(self.Fields))
	for i, field := range self.Fields {
		out[i] = field.TextBox.Text()
	}
	return out
}

// HandleKey routes one event. It reports whether the event was consumed:
// an unfocused form consumes only Enter (to focus), so the app keeps its
// own quit keys.
func (self *Form) HandleKey(e ui.Event) bool {
	if len(self.Fields) == 0 {
		return false
	}
	if !self.Focused {
		if e.ID == "<Enter>" {
			self.Focused = true
			return true
		}
		return false
	}

	active := self.Fields[self.ActiveField].TextBox
	switch e.ID {
	case "<Escape>":
		self.Focused = false
		return true
	case "<Enter>":
		self.Focused = false
		if self.OnSubmit != nil {
			self.OnSubmit(self.Fields)
		}
		return true
	case "<Up>":
		if self.ActiveField > 0 {
			self.ActiveField--
		}
		return true
	case "<Down>":
		if self.ActiveField < len(self.Fields)-1 {
			self.ActiveField++
		}
		return true
	case "<Left>":
		active.MoveCursorLeft()
		return true
	case "<Right>":
		active.MoveCursorRight()
		return true
	case "<Home>":
		active.MoveCursorHome()
		return true
	case "<End>":
		active.MoveCursorEnd()
		return true
	case "<Backspace>", "<C-h>":
		active.Backspace()
		return true
	case "<Delete>", "<C-d>":
		active.Delete()
		return true
	}
	// Printable characters — including space and non-ASCII runes — are typed
	// into the active field; named keys (<F1>, <Tab>, <C-x>, ...) and other
	// control characters are never inserted.
	if e.Type == ui.KeyboardEvent {
		if e.ID == "<Space>" {
			active.InsertText(" ")
			return true
		}
		if r := []rune(e.ID); len(r) == 1 && unicode.IsPrint(r[0]) {
			active.InsertText(e.ID)
			return true
		}
	}
	return false
}

func (self *Form) Draw(buf *ui.Buffer) {
	self.Block.Draw(buf)

	yCoordinate := self.Inner.Min.Y
	for i, field := range self.Fields {
		if yCoordinate >= self.Inner.Max.Y {
			break
		}
		label := field.Name + ":"
		labelStyle := ui.Theme.Paragraph.Text
		if self.Focused && i == self.ActiveField {
			labelStyle = ui.NewStyle(ui.Theme.Plot.Axes, ui.ColorClear, ui.ModifierBold)
		}
		buf.SetString(label, labelStyle, image.Pt(self.Inner.Min.X, yCoordinate))

		field.TextBox.TextStyle = ui.Theme.Paragraph.Text
		field.TextBox.Border = false
		labelWidth := rw.StringWidth(label)
		field.TextBox.SetRect(self.Inner.Min.X+labelWidth-1, yCoordinate, self.Inner.Max.X, yCoordinate+1)
		field.TextBox.Draw(buf)

		yCoordinate++
	}

	if self.Focused && yCoordinate < self.Inner.Max.Y {
		hint := "Enter: submit  Esc: unfocus"
		buf.SetString(strings.TrimRight(hint, " "), ui.NewStyle(ui.Theme.Plot.Axes), image.Pt(self.Inner.Min.X, yCoordinate))
	}
}
