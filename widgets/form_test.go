// Copyright 2026 Zack Guo <zack.y.guo@gmail.com>. All rights reserved.
// Use of this source code is governed by a MIT license that can
// be found in the LICENSE file.

package widgets

import (
	"image"
	"testing"

	rw "github.com/mattn/go-runewidth"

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

// Typed input is literal: spaces (<Space>) and non-ASCII characters are
// inserted, and style markup typed by the user stays verbatim. See #379.
func TestFormInsertsSpacesUnicodeAndBrackets(t *testing.T) {
	form := NewForm("name")
	form.SetRect(0, 0, 44, 4)
	if !form.HandleKey(ui.Event{Type: ui.KeyboardEvent, ID: "<Enter>"}) {
		t.Fatal("Enter must focus the form")
	}

	typed := []string{"h", "i", "<Space>", "你", "é", "[", "r", "e", "d", "]", "(", "f", "g", ":", "r", "e", "d", ")"}
	for _, id := range typed {
		form.HandleKey(ui.Event{Type: ui.KeyboardEvent, ID: id})
	}

	wantText := "hi 你é[red](fg:red)"
	if got := form.Values()[0]; got != wantText {
		t.Fatalf("typed text = %q, want %q", got, wantText)
	}

	// Named keys and control sequences are still not inserted.
	for _, id := range []string{"<Tab>", "<C-x>", "<F1>", "<Up>", "<C-c>"} {
		form.HandleKey(ui.Event{Type: ui.KeyboardEvent, ID: id})
	}
	if got := form.Values()[0]; got != wantText {
		t.Fatalf("named key inserted text: got %q, want %q", got, wantText)
	}

	// Golden-buffer comparison of the focused label row: label starts at x=1
	// and text follows immediately, with the cursor as reverse video.
	got := ui.NewBuffer(form.GetRect())
	form.Draw(got)
	want := ui.NewBuffer(form.GetRect())
	labelStyle := ui.NewStyle(ui.Theme.Plot.Axes, ui.ColorClear, ui.ModifierBold)
	want.SetString("name:", labelStyle, image.Pt(1, 1))
	x := 1 + len("name:") + 1
	for _, r := range []rune(wantText) {
		want.SetCell(ui.NewCell(r, ui.Theme.Paragraph.Text), image.Pt(x, 1))
		x += rw.RuneWidth(r)
	}
	want.SetCell(ui.Cell{Rune: ' ', Style: ui.NewStyle(ui.Theme.Paragraph.Text.Fg, ui.Theme.Paragraph.Text.Bg, ui.ModifierReverse)}, image.Pt(x, 1))
	for px := form.Inner.Min.X; px < form.Inner.Max.X; px++ {
		pt := image.Pt(px, 1)
		if g, w := got.GetCell(pt), want.GetCell(pt); g != w {
			t.Errorf("row 1 at %v: got %+v, want %+v", pt, g, w)
		}
	}
}

// TextBox.Draw advances by rune width, so double-width CJK runes take two
// columns instead of overlapping the next rune. See #379.
func TestTextBoxDrawsWideRunesAtTwoColumns(t *testing.T) {
	tb := NewTextBox()
	tb.Border = false
	tb.SetText("你a")
	tb.SetRect(0, 0, 12, 2)

	buf := ui.NewBuffer(tb.GetRect())
	tb.Draw(buf)

	// Inner starts at (1,1) because Block insets Inner by 1.
	x0 := tb.Inner.Min.X
	if c := buf.GetCell(image.Pt(x0, 1)); c.Rune != '你' {
		t.Errorf("x=%d: got %q, want '你'", x0, c.Rune)
	}
	if c := buf.GetCell(image.Pt(x0+2, 1)); c.Rune != 'a' {
		t.Errorf("x=%d: got %q, want 'a' two columns after '你'", x0+2, c.Rune)
	}
	// Cursor after '你a' sits two columns further right.
	if c := buf.GetCell(image.Pt(x0+3, 1)); c.Rune != ' ' || c.Style.Modifier&ui.ModifierReverse == 0 {
		t.Errorf("cursor at x=%d: got %q modifier %v, want reverse-video space", x0+3, c.Rune, c.Style.Modifier)
	}

	// InsertText on a TextBox keeps style-looking input literal.
	tb.InsertText(" [red](fg:red)")
	if got := tb.Text(); got != "你a [red](fg:red)" {
		t.Errorf("literal insert = %q, want %q", got, "你a [red](fg:red)")
	}
}
