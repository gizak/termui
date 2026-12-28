// Copyright 2026 Zack Guo <zack.y.guo@gmail.com>. All rights reserved.
// Use of this source code is governed by a MIT license that can
// be found in the LICENSE file.

package widgets

import (
	"image"
	"strings"
	"testing"

	ui "github.com/gizak/termui/v3"
)

func renderTabRow(t *testing.T, tabs *TabPane) string {
	t.Helper()
	buf := ui.NewBuffer(tabs.GetRect())
	tabs.Draw(buf)
	row := ""
	for x := tabs.Inner.Min.X; x < tabs.Inner.Max.X; x++ {
		row += string(buf.GetCell(image.Pt(x, tabs.Inner.Min.Y)).Rune)
	}
	return row
}

// With more tabs than fit, the strip must scroll so the active tab stays
// visible: tabs that no longer fit before the active one are dropped. See
// issue #229, PR #334.
func TestTabPaneScrollsToActiveTab(t *testing.T) {
	tabs := NewTabPane("pierwszy", "drugi", "trzeci", "żółw", "four", "five", "glozzom", "equilstirax", "refellibal", "inkinda")
	tabs.ActiveTabIndex = 9
	tabs.SetRect(0, 0, 24, 4)

	row := renderTabRow(t, tabs)
	if !strings.Contains(row, "inkinda") {
		t.Fatalf("active tab scrolled out of view: %q", row)
	}
	if strings.Contains(row, "pierwszy") {
		t.Fatalf("dropped tabs still rendered: %q", row)
	}
}

// Tabs that fit all render, separated by the dashed vertical character.
func TestTabPaneRendersAllTabsWhenTheyFit(t *testing.T) {
	tabs := NewTabPane("one", "two", "three")
	tabs.SetRect(0, 0, 30, 4)

	row := renderTabRow(t, tabs)
	for _, want := range []string{"one", "two", "three"} {
		if !strings.Contains(row, want) {
			t.Fatalf("missing tab %q in %q", want, row)
		}
	}
	if !strings.Contains(row, string(ui.VERTICAL_DASH)) {
		t.Fatalf("no dashed separator between tabs: %q", row)
	}
}

// Wide (multibyte) names advance by their cell width, not their byte
// length: master used len(name), leaving gaps after names like żółw.
func TestTabPaneAdvancesByCellWidth(t *testing.T) {
	tabs := NewTabPane("żółw", "next")
	tabs.SetRect(0, 0, 30, 4)

	buf := ui.NewBuffer(tabs.GetRect())
	tabs.Draw(buf)

	// "żółw" is 4 cells wide; its row is " żółw ┆ next" starting at x=1,
	// so the second name must begin at x = 1 + 1 + 4 + 1 + 1 = 8.
	at := func(x int) string {
		s := ""
		for i := 0; i < 4; i++ {
			s += string(buf.GetCell(image.Pt(x+i, 1)).Rune)
		}
		return s
	}
	if got := at(8); got != "next" {
		t.Fatalf("second tab starts at x=8 with %q, want %q", got, "next")
	}
}
