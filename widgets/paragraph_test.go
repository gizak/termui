// Copyright 2026 Zack Guo <zack.y.guo@gmail.com>. All rights reserved.
// Use of this source code is governed by a MIT license that can
// be found in the LICENSE file.

package widgets

import (
	"image"
	"reflect"
	"testing"

	ui "github.com/gizak/termui/v3"
)

// Tabs advance to the next tab stop instead of being dropped. See issue #250.
func TestParagraphExpandsTabs(t *testing.T) {
	for _, tc := range []struct {
		name  string
		width int
		tabAt int
	}{
		{"default width", 0, 8},
		{"width 4", 4, 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := NewParagraph()
			p.Text = "a\tb\n\tc"
			p.WrapText = false
			p.TabWidth = tc.width
			p.SetRect(0, 0, 20, 4)

			buf := ui.NewBuffer(p.GetRect())
			p.Draw(buf)

			// The border leaves one column; row 0 starts at the inner top.
			origin := p.Inner.Min
			if got := buf.GetCell(origin.Add(image.Pt(tc.tabAt, 0))).Rune; got != 'b' {
				t.Errorf("row 0, column %d: got %q, want 'b'", tc.tabAt, got)
			}
			if got := buf.GetCell(origin.Add(image.Pt(1, 0))).Rune; got != ' ' {
				t.Errorf("row 0, column 1: got %q, want a space (tab expanded)", got)
			}
			if got := buf.GetCell(origin.Add(image.Pt(tc.tabAt, 1))).Rune; got != 'c' {
				t.Errorf("row 1, column %d: got %q, want 'c' (tab stop measured from line start)", tc.tabAt, got)
			}
		})
	}
}

// List rows expand tabs the same way.
func TestListExpandsTabs(t *testing.T) {
	l := NewList()
	l.Rows = []string{"x\ty"}
	l.SetRect(0, 0, 20, 3)
	buf := ui.NewBuffer(l.GetRect())
	l.Draw(buf)
	if got := buf.GetCell(l.Inner.Min.Add(image.Pt(8, 0))).Rune; got != 'y' {
		t.Errorf("column 8: got %q, want 'y'", got)
	}
}

func drawParagraph(p *Paragraph) *ui.Buffer {
	buf := ui.NewBuffer(p.GetRect())
	p.Draw(buf)
	return buf
}

// expectedParagraphBuffer returns the buffer a borderless Paragraph with the
// given lines should draw, as a golden comparison for AutoScroll tests.
func expectedParagraphBuffer(p *Paragraph, lines []string) *ui.Buffer {
	want := ui.NewBuffer(p.GetRect())
	for y, line := range lines {
		want.SetString(line, p.TextStyle, p.Inner.Min.Add(image.Pt(0, y)))
	}
	return want
}

// AutoScroll keeps the tail of a Paragraph visible when its text overflows
// the widget height. See issue #125.
func TestParagraphAutoScrollShowsTail(t *testing.T) {
	p := NewParagraph()
	p.Border = false
	p.WrapText = false
	p.AutoScroll = true
	p.Text = "line 0\nline 1\nline 2\nline 3\nline 4"
	p.SetRect(0, 0, 12, 5) // inner height 3

	got := drawParagraph(p)
	want := expectedParagraphBuffer(p, []string{"line 2", "line 3", "line 4"})
	if !reflect.DeepEqual(got.CellMap, want.CellMap) {
		t.Fatalf("AutoScroll buffer mismatch:\ngot  %v\nwant %v", got.CellMap, want.CellMap)
	}
}

// Appending lines with AutoScroll on follows the new tail on the next draw.
func TestParagraphAutoScrollFollowsAppendedText(t *testing.T) {
	p := NewParagraph()
	p.Border = false
	p.WrapText = false
	p.AutoScroll = true
	p.Text = "a\nb"
	p.SetRect(0, 0, 10, 4) // inner height 2

	got := drawParagraph(p)
	want := expectedParagraphBuffer(p, []string{"a", "b"})
	if !reflect.DeepEqual(got.CellMap, want.CellMap) {
		t.Fatalf("initial buffer mismatch:\ngot  %v\nwant %v", got.CellMap, want.CellMap)
	}

	p.Text += "\nc\nd"
	got = drawParagraph(p)
	want = expectedParagraphBuffer(p, []string{"c", "d"})
	if !reflect.DeepEqual(got.CellMap, want.CellMap) {
		t.Fatalf("appended buffer mismatch:\ngot  %v\nwant %v", got.CellMap, want.CellMap)
	}
}

// AutoScroll counts wrapped lines, not source lines, when finding the tail.
func TestParagraphAutoScrollCountsWrappedLines(t *testing.T) {
	p := NewParagraph()
	p.Border = false
	p.WrapText = true
	p.AutoScroll = true
	p.Text = "abcdefghijklmnopqrst" // 4 wrapped lines of width 5
	p.SetRect(0, 0, 7, 4)           // inner width 5, inner height 2

	got := drawParagraph(p)
	want := expectedParagraphBuffer(p, []string{"klmno", "pqrst"})
	if !reflect.DeepEqual(got.CellMap, want.CellMap) {
		t.Fatalf("wrapped AutoScroll buffer mismatch:\ngot  %v\nwant %v", got.CellMap, want.CellMap)
	}
}

// Text shorter than the widget stays top-aligned with AutoScroll on.
func TestParagraphAutoScrollShortTextStaysTopAligned(t *testing.T) {
	p := NewParagraph()
	p.Border = false
	p.WrapText = false
	p.AutoScroll = true
	p.Text = "one\ntwo"
	p.SetRect(0, 0, 10, 6) // inner height 4

	got := drawParagraph(p)
	want := expectedParagraphBuffer(p, []string{"one", "two"})
	if !reflect.DeepEqual(got.CellMap, want.CellMap) {
		t.Fatalf("short text buffer mismatch:\ngot  %v\nwant %v", got.CellMap, want.CellMap)
	}
}

// AutoScroll defaults to off, preserving the top-aligned rendering.
func TestParagraphAutoScrollDefaultsOff(t *testing.T) {
	p := NewParagraph()
	if p.AutoScroll {
		t.Fatal("NewParagraph().AutoScroll = true, want false")
	}
	p.Border = false
	p.WrapText = false
	p.Text = "line 0\nline 1\nline 2\nline 3"
	p.SetRect(0, 0, 10, 4) // inner height 2

	got := drawParagraph(p)
	want := expectedParagraphBuffer(p, []string{"line 0", "line 1"})
	if !reflect.DeepEqual(got.CellMap, want.CellMap) {
		t.Fatalf("default buffer mismatch:\ngot  %v\nwant %v", got.CellMap, want.CellMap)
	}
}

// A Paragraph with no inner height must not panic with AutoScroll on.
func TestParagraphAutoScrollZeroHeightDoesNotPanic(t *testing.T) {
	p := NewParagraph()
	p.AutoScroll = true
	p.Text = "a\nb"
	p.SetRect(0, 0, 2, 2) // inner height 0
	drawParagraph(p)
}
