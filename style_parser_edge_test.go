package termui

import (
	"strings"
	"testing"
)

// joinRunes renders what a user would read from the parsed cells.
func joinRunes(cells []Cell) string {
	out := strings.Builder{}
	for _, c := range cells {
		out.WriteRune(c.Rune)
	}
	return out.String()
}

// ParseStyles must never panic and must not eat characters from text that
// contains brackets without style intent (issue #311). Strings that are not
// a complete "[text](style)" block render verbatim.
func TestParseStylesEdgeCases(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want string // empty: only assert it does not panic
	}{
		{"", ""},
		{"plain text", "plain text"},
		{"](", "]("},
		{"])", "])"},
		{"](fg:red)", "](fg:red)"},
		{"[unclosed", "[unclosed"},
		{"[a](fg:red", "[a](fg:red"},
		{"array[0]", "array[0]"},
		{"[1] (note)", "[1] (note)"},
		{"a [b](fg:red) c [d](fg:blue)", "a b c d"},
		{"[a](fg:red) plain ]( text", "a plain ]( text"},
		{"[a](fg:red) and ](x)", "a and ](x)"},
		{"]](( [[))", "]](( [[))"},
		{"日本語 [テキスト](fg:red)", "日本語 テキスト"},
		{"[multi [nested]](fg:red)", ""},
	} {
		t.Run(strings.ReplaceAll(strings.ReplaceAll(tc.in, " ", "_"), "\t", "tab"), func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("ParseStyles(%q) panicked: %v", tc.in, r)
				}
			}()
			cells := ParseStyles(tc.in, StyleClear)
			if tc.want != "" && joinRunes(cells) != tc.want {
				t.Errorf("ParseStyles(%q) = %q, want %q", tc.in, joinRunes(cells), tc.want)
			}
		})
	}
}

// Text in brackets without style intent keeps every character: master used
// to drop the ] from "array[0]" (issue #311).
func TestParseStylesKeepsPlainTextBrackets(t *testing.T) {
	if got := joinRunes(ParseStyles("array[0]", StyleClear)); got != "array[0]" {
		t.Fatalf(`ParseStyles("array[0]") = %q, want "array[0]"`, got)
	}
}

// A real style block still styles its text.
func TestParseStylesStillAppliesStyles(t *testing.T) {
	cells := ParseStyles("a [i](fg:blue) b", StyleClear)
	for _, c := range cells {
		if c.Rune == 'i' {
			if c.Style.Fg != ColorBlue {
				t.Fatalf("styled 'i' has fg %v, want blue", c.Style.Fg)
			}
			return
		}
	}
	t.Fatal("no 'i' in output")
}
