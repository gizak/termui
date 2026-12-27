// Copyright 2026 Zack Guo <zack.y.guo@gmail.com>. All rights reserved.
// Use of this source code is governed by a MIT license that can
// be found in the LICENSE file.

package main

import "image"

// Box-drawing, block-element and braille glyphs are drawn as rectangles
// instead of font glyphs: fonts do not stretch them to the cell like a
// terminal does, which would leave dashed borders and misaligned bars.

// rect is a filled rectangle in cell-relative pixel coordinates.
type rect struct {
	min, max image.Point
	op       float64 // fill opacity, 1 for solid
}

// shapes returns the rectangles for a box-drawing or block-element rune within
// a cell of size cw x lh, and whether the rune is one of those.
func shapes(r rune, cw, lh int) ([]rect, bool) {
	switch {
	case r >= 0x2500 && r <= 0x257F:
		return boxLines(r, cw, lh), true
	case r >= 0x2580 && r <= 0x259F:
		return blocks(r, cw, lh), true
	case r >= 0x2800 && r <= 0x28FF:
		return braille(r, cw, lh), true
	}
	return nil, false
}

// boxLines draws the single-width box-drawing set. Double and rounded
// variants are drawn as their single-line equivalents.
func boxLines(r rune, cw, lh int) []rect {
	t := lh / 10
	if t < 1 {
		t = 1
	}
	mx, my := cw/2, lh/2
	top, left := my-t/2, mx-t/2
	R := func(x0, y0, x1, y1 int) rect { return rect{image.Pt(x0, y0), image.Pt(x1, y1), 1} }
	h := R(0, top, cw, top+t)   // ─
	hr := R(mx, top, cw, top+t) // ─ right half
	hl := R(0, top, mx, top+t)  // ─ left half
	v := R(left, 0, left+t, lh) // │
	vd := R(left, my, left+t, lh)
	vu := R(left, 0, left+t, my)
	switch r {
	case 0x250C, 0x250D, 0x250F, 0x256D: // ┌
		return []rect{hr, vd}
	case 0x2510, 0x2511, 0x2513, 0x256E: // ┐
		return []rect{hl, vd}
	case 0x2514, 0x2515, 0x2517, 0x2570: // └
		return []rect{hr, vu}
	case 0x2518, 0x2519, 0x251B, 0x256F: // ┘
		return []rect{hl, vu}
	case 0x251C, 0x251D, 0x2523: // ├
		return []rect{hr, v}
	case 0x2524, 0x2525, 0x252B: // ┤
		return []rect{hl, v}
	case 0x252C, 0x252F, 0x2537: // ┬
		return []rect{h, vd}
	case 0x2533, 0x253B, 0x2539: // ┴
		return []rect{h, vu}
	case 0x2502, 0x2506, 0x250A, 0x2503, 0x2551: // │
		return []rect{v}
	}
	return []rect{h} // ─ and the other horizontal variants
}

// blocks maps the block elements by the fraction of the cell they cover.
func blocks(r rune, cw, lh int) []rect {
	full := rect{image.Pt(0, 0), image.Pt(cw, lh), 1}
	solid := func(x0, y0, x1, y1 int) rect { return rect{image.Pt(x0, y0), image.Pt(x1, y1), 1} }
	switch r {
	case 0x2588: // █
		return []rect{full}
	case 0x2591, 0x2592, 0x2593: // ░ ▒ ▓
		op := []float64{0.25, 0.5, 0.75}[r-0x2591]
		return []rect{{full.min, full.max, op}}
	case 0x2580: // ▀ upper half
		return []rect{solid(0, 0, cw, lh/2)}
	case 0x2584: // ▄ lower half
		return []rect{solid(0, lh/2, cw, lh)}
	case 0x258C: // ▌ left half
		return []rect{solid(0, 0, cw/2, lh)}
	case 0x2590: // ▐ right half
		return []rect{solid(cw/2, 0, cw, lh)}
	case 0x2594: // ▔ upper one eighth
		return []rect{solid(0, 0, cw, lh/8)}
	}
	// ▁ ▂ ▃ ▄ ▅ ▆ ▇ : lower k/8 of the cell
	if r >= 0x2581 && r <= 0x2587 {
		k := int(r - 0x2580)
		return []rect{solid(0, lh-lh*k/8, cw, lh)}
	}
	// ▏ ▎ ▍ ▌ ▋ ▊ ▉ : left k/8 of the cell
	if r >= 0x2589 && r <= 0x258F {
		k := 0x2590 - int(r)
		return []rect{solid(0, 0, cw*k/8, lh)}
	}
	// quadrant combinations
	quads := map[rune]int{0x2596: 4, 0x2597: 8, 0x2598: 1, 0x259D: 2, 0x2599: 13, 0x259A: 9, 0x259B: 7, 0x259C: 11, 0x259E: 6, 0x259F: 14}
	if m, ok := quads[r]; ok {
		var out []rect
		if m&1 != 0 {
			out = append(out, solid(0, 0, cw/2, lh/2))
		}
		if m&2 != 0 {
			out = append(out, solid(cw/2, 0, cw, lh/2))
		}
		if m&4 != 0 {
			out = append(out, solid(0, lh/2, cw/2, lh))
		}
		if m&8 != 0 {
			out = append(out, solid(cw/2, lh/2, cw, lh))
		}
		return out
	}
	return []rect{full}
}

// braille draws the set dots of a braille pattern: a 2x4 grid of dots.
func braille(r rune, cw, lh int) []rect {
	d := int(r - 0x2800)
	rr := lh / 7
	if rr < 1 {
		rr = 1
	}
	cols := [2]int{cw / 4, cw * 3 / 4}
	rows := [4]int{lh / 8, lh * 3 / 8, lh * 5 / 8, lh * 7 / 8}
	pos := [8][2]int{{0, 0}, {0, 1}, {0, 2}, {1, 0}, {1, 1}, {1, 2}, {0, 3}, {1, 3}}
	var out []rect
	for bit, p := range pos {
		if d&(1<<bit) != 0 {
			cx, cy := cols[p[0]], rows[p[1]]
			out = append(out, rect{image.Pt(cx-rr, cy-rr), image.Pt(cx+rr, cy+rr), 1})
		}
	}
	return out
}
