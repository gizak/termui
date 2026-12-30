// Copyright 2026 Zack Guo <zack.y.guo@gmail.com>. All rights reserved.
// Use of this source code is governed by a MIT license that can
// be found in the LICENSE file.

package widgets

import (
	"image"

	"testing"

	ui "github.com/gizak/termui/v3"
)

// Editing moves over characters, never bytes: multi-byte runes stay intact
// through insert, backspace and cursor moves (#129's byte-offset cursor
// corrupted them).
func TestTextBoxEditing(t *testing.T) {
	tb := NewTextBox()
	tb.SetText("你好")
	if got := tb.Text(); got != "你好" {
		t.Fatalf("SetText/Text round-trip = %q", got)
	}

	tb.MoveCursorHome()
	tb.InsertText("x")
	if got := tb.Text(); got != "x你好" {
		t.Fatalf("insert at home = %q, want %q", got, "x你好")
	}

	tb.MoveCursorEnd()
	tb.Backspace()
	if got := tb.Text(); got != "x你" {
		t.Fatalf("backspace at end = %q, want %q", got, "x你")
	}

	// Boundary no-ops.
	tb.MoveCursorHome()
	tb.Backspace()
	if got := tb.Text(); got != "x你" {
		t.Fatalf("backspace at home must be a no-op, got %q", got)
	}
	tb.Delete()
	if got := tb.Text(); got != "你" {
		t.Fatalf("delete at home = %q, want %q", got, "你")
	}
	tb.MoveCursorEnd()
	tb.Delete()
	if got := tb.Text(); got != "你" {
		t.Fatalf("delete at end must be a no-op, got %q", got)
	}
}

// The cursor is visible: the cell under it carries reverse video.
func TestTextBoxDrawsCursor(t *testing.T) {
	tb := NewTextBox()
	tb.SetText("ab")
	tb.MoveCursorHome()
	tb.SetRect(0, 0, 10, 3)

	buf := ui.NewBuffer(tb.GetRect())
	tb.Draw(buf)

	cursorCell := buf.GetCell(image.Pt(tb.Inner.Min.X, tb.Inner.Min.Y))
	if cursorCell.Rune != 'a' || cursorCell.Style.Modifier&ui.ModifierReverse == 0 {
		t.Fatalf("cursor cell = %q modifier %v, want 'a' with reverse video", cursorCell.Rune, cursorCell.Style.Modifier)
	}

	// Cursor past the end draws a reverse-video space.
	tb.MoveCursorEnd()
	buf = ui.NewBuffer(tb.GetRect())
	tb.Draw(buf)
	endCell := buf.GetCell(image.Pt(tb.Inner.Min.X+2, tb.Inner.Min.Y))
	if endCell.Rune != ' ' || endCell.Style.Modifier&ui.ModifierReverse == 0 {
		t.Fatalf("end cursor cell = %q modifier %v, want a reverse-video space", endCell.Rune, endCell.Style.Modifier)
	}
}

func TestFormKeyRouting(t *testing.T) {
	form := NewForm("name", "email")
	form.SetRect(0, 0, 30, 5)

	// Unfocused: printable keys are not consumed (the app keeps "q").
	if form.HandleKey(ui.Event{Type: ui.KeyboardEvent, ID: "q"}) {
		t.Fatal("unfocused form consumed a printable key")
	}
	if got := form.Values()[0]; got != "" {
		t.Fatalf("unfocused form inserted text: %q", got)
	}

	// Enter focuses; printable keys then land in the active field.
	if !form.HandleKey(ui.Event{Type: ui.KeyboardEvent, ID: "<Enter>"}) {
		t.Fatal("Enter must focus the form")
	}
	if !form.Focused {
		t.Fatal("form not focused after Enter")
	}
	form.HandleKey(ui.Event{Type: ui.KeyboardEvent, ID: "a"})
	form.HandleKey(ui.Event{Type: ui.KeyboardEvent, ID: "l"})
	form.HandleKey(ui.Event{Type: ui.KeyboardEvent, ID: "i"})
	if got := form.Values()[0]; got != "ali" {
		t.Fatalf("typed into field 0 = %q, want %q", got, "ali")
	}

	// Down switches fields; typing goes to the new active field.
	form.HandleKey(ui.Event{Type: ui.KeyboardEvent, ID: "<Down>"})
	form.HandleKey(ui.Event{Type: ui.KeyboardEvent, ID: "@"})
	if got := form.Values()[1]; got != "@" {
		t.Fatalf("typed into field 1 = %q, want %q", got, "@")
	}

	// Named keys are never inserted as text.
	form.HandleKey(ui.Event{Type: ui.KeyboardEvent, ID: "<F1>"})
	if got := form.Values()[1]; got != "@" {
		t.Fatalf("<F1> inserted as text: %q", got)
	}

	// Backspace edits the active field.
	form.HandleKey(ui.Event{Type: ui.KeyboardEvent, ID: "<Backspace>"})
	if got := form.Values()[1]; got != "" {
		t.Fatalf("backspace left %q, want empty", got)
	}

	// Enter submits and unfocuses.
	submitted := false
	form.OnSubmit = func(fields []*FormField) {
		submitted = true
		if fields[0].TextBox.Text() != "ali" {
			t.Errorf("submit saw %q, want ali", fields[0].TextBox.Text())
		}
	}
	if !form.HandleKey(ui.Event{Type: ui.KeyboardEvent, ID: "<Enter>"}) {
		t.Fatal("Enter must submit")
	}
	if !submitted || form.Focused {
		t.Fatalf("submitted=%v focused=%v, want true/false", submitted, form.Focused)
	}

	// Escape unfocuses a focused form.
	form.HandleKey(ui.Event{Type: ui.KeyboardEvent, ID: "<Enter>"})
	form.HandleKey(ui.Event{Type: ui.KeyboardEvent, ID: "<Escape>"})
	if form.Focused {
		t.Fatal("Escape did not unfocus")
	}
}

// Typed characters land verbatim: space, multi-byte runes and style-markup
// brackets are all text, never skipped or parsed.
func TestFormTypesSpaceUnicodeAndBrackets(t *testing.T) {
	f := NewForm("a")
	f.Focused = true
	keys := []string{"h", "i", "<Space>", "你", "é", "[", "r", "e", "d", "]", "(", "f", "g", ":", "r", "e", "d", ")"}
	for _, k := range keys {
		f.HandleKey(ui.Event{Type: ui.KeyboardEvent, ID: k})
	}
	if got, want := f.Values()[0], "hi 你é[red](fg:red)"; got != want {
		t.Fatalf("Text() = %q, want %q", got, want)
	}

	tb := NewTextBox()
	tb.InsertText("[red](fg:red)")
	if got := tb.Text(); got != "[red](fg:red)" {
		t.Fatalf("InsertText parsed markup: %q", got)
	}
	tb.SetText("[x](fg:red)")
	if got := tb.Text(); got != "[x](fg:red)" {
		t.Fatalf("SetText parsed markup: %q", got)
	}
}

// Wide runes take two columns in TextBox, and Form offsets fields by the
// label's display width.
func TestTextBoxDrawsWideRunes(t *testing.T) {
	tb := NewTextBox()
	tb.Border = false
	tb.SetRect(0, 0, 10, 1)
	tb.SetText("你好")
	buf := ui.NewBuffer(tb.GetRect())
	tb.Draw(buf)
	if got := buf.GetCell(image.Pt(tb.Inner.Min.X+2, 0)).Rune; got != '好' {
		t.Fatalf("cell two columns after the first rune = %q, want 好", got)
	}

	f := NewForm("名")
	f.Border = false
	f.SetRect(0, 0, 20, 4)
	f.Fields[0].TextBox.SetText("x")
	buf = ui.NewBuffer(f.GetRect())
	f.Draw(buf)
	// label "名:" is 3 columns wide; the field starts after one gap column
	// and the text box's own 1-cell inset.
	if got := buf.GetCell(image.Pt(f.Inner.Min.X+5, f.Inner.Min.Y)).Rune; got != 'x' {
		t.Fatalf("field cell = %q, want x", got)
	}
}
