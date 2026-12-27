// Copyright 2026 Zack Guo <zack.y.guo@gmail.com>. All rights reserved.
// Use of this source code is governed by a MIT license that can
// be found in the LICENSE file.

package termui

import (
	"strings"
	"testing"

	rw "github.com/mattn/go-runewidth"
)

func cells(s string, styles ...Style) []Cell {
	if len(styles) == 0 {
		styles = []Style{{}}
	}
	out := make([]Cell, 0, len(s))
	for i, r := range s {
		out = append(out, Cell{Rune: r, Style: styles[i%len(styles)]})
	}
	return out
}

func widths(cs []Cell) int {
	w := 0
	for _, c := range cs {
		w += rw.RuneWidth(c.Rune)
	}
	return w
}

func text(cs []Cell) string {
	var b strings.Builder
	for _, c := range cs {
		b.WriteRune(c.Rune)
	}
	return b.String()
}

// WrapCells must keep every cell's own style across breaks, including a
// break inside a long word. See issue #301.
func TestWrapCellsKeepsStyles(t *testing.T) {
	red, blue := NewStyle(ColorRed), NewStyle(ColorBlue)
	// A long word forces a break inside it; styles alternate per letter.
	got := WrapCells(cells("abcdefgh", red, blue), 4)
	if text(got) != "abcd\nefgh" {
		t.Fatalf("wrapped text is %q, want %q", text(got), "abcd\nefgh")
	}
	// Output position 4 is the inserted newline; every other cell is the
	// next input letter, which must still carry its own alternating style.
	letter := 0
	for i, c := range got {
		if i == 4 {
			if c.Rune != '\n' {
				t.Fatalf("cell 4 is %q, want the inserted newline", c.Rune)
			}
			continue
		}
		want := red
		if letter%2 == 1 {
			want = blue
		}
		if c.Style.Fg != want.Fg {
			t.Errorf("cell %d (letter %d, %q): fg = %v, want %v", i, letter, c.Rune, c.Style.Fg, want.Fg)
		}
		letter++
	}
}

func TestWrapCellsBreaks(t *testing.T) {
	for _, tc := range []struct {
		name  string
		in    string
		width uint
		want  string
	}{
		{"at spaces", "aa bb cc", 5, "aa bb\ncc"},
		{"drops the breaking space", "hello world", 6, "hello\nworld"},
		{"keeps spaces that fit", "a b c", 10, "a b c"},
		{"inside a long word", "aaaaaaaa", 4, "aaaa\naaaa"},
		{"keeps explicit newlines", "ab\ncd", 10, "ab\ncd"},
		{"zero width leaves cells alone", "ab cd", 0, "ab cd"},
		{"wide runes count as two", "你好你好", 4, "你好\n你好"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := WrapCells(cells(tc.in), tc.width)
			if text(got) != tc.want {
				t.Errorf("WrapCells(%q, %d) = %q, want %q", tc.in, tc.width, text(got), tc.want)
			}
		})
	}
}

// No line may exceed the requested width.
func TestWrapCellsRespectsWidth(t *testing.T) {
	for _, in := range []string{"the quick brown fox jumps over the lazy dog", "supercalifragilisticexpialidocious", "你好，世界，你好，世界"} {
		// A single rune can never be split, so a line may be as wide as the
		// widest rune in the input even when that exceeds the limit.
		widest := 0
		for _, r := range in {
			if w := rw.RuneWidth(r); w > widest {
				widest = w
			}
		}
		for w := uint(1); w <= 12; w++ {
			limit := int(w)
			if widest > limit {
				limit = widest
			}
			for _, line := range SplitCells(WrapCells(cells(in), w), '\n') {
				if widths(line) > limit {
					t.Errorf("WrapCells(%q, %d): line %q is %d wide", in, w, text(line), widths(line))
				}
			}
		}
	}
}
