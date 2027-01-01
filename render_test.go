package termui

import (
	"testing"

	tb "github.com/nsf/termbox-go"
)

// Modifier bits are termui's own values, not termbox's attribute bits: in
// termbox AttrBlink is 1<<10 and AttrHidden is 1<<11, whereas underline and
// reverse are 1<<13 and 1<<15. See #381 and #306.
func TestTermAttrsMapsModifiers(t *testing.T) {
	cases := []struct {
		name     string
		mod      Modifier
		wantAttr tb.Attribute
	}{
		{"none", ModifierClear, 0},
		{"bold", ModifierBold, tb.AttrBold},
		{"underline", ModifierUnderline, tb.AttrUnderline},
		{"reverse", ModifierReverse, tb.AttrReverse},
		{"bold+underline+reverse", ModifierBold | ModifierUnderline | ModifierReverse, tb.AttrBold | tb.AttrUnderline | tb.AttrReverse},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fg, bg := termAttrs(NewStyle(ColorRed, ColorBlue, tc.mod))
			if fg&^tb.Attribute(0x1FF) != tc.wantAttr {
				t.Errorf("attribute bits = %#x, want %#x", fg&^tb.Attribute(0x1FF), tc.wantAttr)
			}
			if fg&0x1FF != tb.Attribute(ColorRed+1) {
				t.Errorf("colour bits = %d, want %d", fg&0x1FF, ColorRed+1)
			}
			if bg != tb.Attribute(ColorBlue+1) {
				t.Errorf("bg = %d, want %d", bg, ColorBlue+1)
			}
		})
	}

	// Underline must never map to blink, and reverse must never map to hidden.
	fg, _ := termAttrs(NewStyle(ColorWhite, ColorClear, ModifierReverse))
	if fg&tb.AttrHidden != 0 {
		t.Errorf("ModifierReverse maps to AttrHidden (makes text invisible)")
	}
	fg, _ = termAttrs(NewStyle(ColorWhite, ColorClear, ModifierUnderline))
	if fg&tb.AttrBlink != 0 {
		t.Errorf("ModifierUnderline maps to AttrBlink")
	}
}
