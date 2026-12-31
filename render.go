// Copyright 2017 Zack Guo <zack.y.guo@gmail.com>. All rights reserved.
// Use of this source code is governed by a MIT license that can
// be found in the LICENSE file.

package termui

import (
	"image"
	"sync"

	tb "github.com/nsf/termbox-go"
)

type Drawable interface {
	GetRect() image.Rectangle
	SetRect(int, int, int, int)
	Draw(*Buffer)
	sync.Locker
}

// termAttrs translates termui's modifier bits to termbox's attribute bits.
// They are not the same: termbox's AttrBlink is 1<<10 and AttrHidden is 1<<11,
// whereas underline is 1<<13 and reverse video is 1<<15 (#381).
func termAttrs(s Style) (fg, bg tb.Attribute) {
	fg = tb.Attribute(s.Fg + 1)
	if s.Modifier&ModifierBold != 0 {
		fg |= tb.AttrBold
	}
	if s.Modifier&ModifierUnderline != 0 {
		fg |= tb.AttrUnderline
	}
	if s.Modifier&ModifierReverse != 0 {
		fg |= tb.AttrReverse
	}
	return fg, tb.Attribute(s.Bg + 1)
}

func Render(items ...Drawable) {
	for _, item := range items {
		buf := NewBuffer(item.GetRect())
		item.Lock()
		item.Draw(buf)
		item.Unlock()
		for point, cell := range buf.CellMap {
			if point.In(buf.Rectangle) {
				fg, bg := termAttrs(cell.Style)
				tb.SetCell(point.X, point.Y, cell.Rune, fg, bg)
			}
		}
	}
	tb.Flush()
}
