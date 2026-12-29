package termui

import (
	"image"
	"testing"
)

// Two quarters should end exactly where a half ends, even when each
// quarter is a fractional number of terminal cells. See #317.
func TestGridSharedBoundaries(t *testing.T) {
	grid := NewGrid()
	grid.SetRect(2, 1, 16, 15)
	grid.Set(
		NewRow(0.5, NewCol(0.5, NewBlock()), NewCol(0.5, NewBlock())),
		NewRow(0.25, NewCol(0.25, NewBlock()), NewCol(0.25, NewBlock()), NewCol(0.5, NewBlock())),
		NewRow(0.25, NewBlock()),
	)

	got := NewBuffer(grid.GetRect())
	grid.Draw(got)

	want := NewBuffer(grid.GetRect())
	for _, r := range []image.Rectangle{
		image.Rect(2, 1, 9, 8), image.Rect(9, 1, 16, 8),
		image.Rect(2, 8, 6, 12), image.Rect(6, 8, 9, 12), image.Rect(9, 8, 16, 12),
		image.Rect(2, 12, 16, 15),
	} {
		block := NewBlock()
		block.SetRect(r.Min.X, r.Min.Y, r.Max.X, r.Max.Y)
		block.Draw(want)
	}
	for p, cell := range want.CellMap {
		if actual := got.GetCell(p); actual != cell {
			t.Errorf("at %v: got %q, want %q", p, actual.Rune, cell.Rune)
		}
	}
}
