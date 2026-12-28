// Copyright 2017 Zack Guo <zack.y.guo@gmail.com>. All rights reserved.
// Use of this source code is governed by a MIT license that can
// be found in the LICENSE file.

package termui

import (
	"fmt"
	"math"
	"reflect"

	rw "github.com/mattn/go-runewidth"
)

// InterfaceSlice takes an []interface{} represented as an interface{} and converts it
// https://stackoverflow.com/questions/12753805/type-converting-slices-of-interfaces-in-go
func InterfaceSlice(slice interface{}) []interface{} {
	s := reflect.ValueOf(slice)
	if s.Kind() != reflect.Slice {
		panic("InterfaceSlice() given a non-slice type")
	}

	ret := make([]interface{}, s.Len())

	for i := 0; i < s.Len(); i++ {
		ret[i] = s.Index(i).Interface()
	}

	return ret
}

// TrimString trims a string to a max length and adds '…' to the end if it was trimmed.
func TrimString(s string, w int) string {
	if w <= 0 {
		return ""
	}
	if rw.StringWidth(s) > w {
		return rw.Truncate(s, w, string(ELLIPSES))
	}
	return s
}

func SelectColor(colors Colors, index int) Color {
	return colors[index%len(colors)]
}

func SelectStyle(styles Styles, index int) Style {
	return styles[index%len(styles)]
}

// Math ------------------------------------------------------------------------

func SumIntSlice(slice []int) int {
	sum := 0
	for _, val := range slice {
		sum += val
	}
	return sum
}

func SumFloat64Slice(data []float64) float64 {
	sum := 0.0
	for _, v := range data {
		sum += v
	}
	return sum
}

func GetMaxIntFromSlice(slice []int) (int, error) {
	if len(slice) == 0 {
		return 0, fmt.Errorf("cannot get max value from empty slice")
	}
	var max int
	for _, val := range slice {
		if val > max {
			max = val
		}
	}
	return max, nil
}

func GetMaxFloat64FromSlice(slice []float64) (float64, error) {
	if len(slice) == 0 {
		return 0, fmt.Errorf("cannot get max value from empty slice")
	}
	var max float64
	for _, val := range slice {
		if val > max {
			max = val
		}
	}
	return max, nil
}

func GetMaxFloat64From2dSlice(slices [][]float64) (float64, error) {
	if len(slices) == 0 {
		return 0, fmt.Errorf("cannot get max value from empty slice")
	}
	var max float64
	for _, slice := range slices {
		for _, val := range slice {
			if val > max {
				max = val
			}
		}
	}
	return max, nil
}

func GetMinFloat64From2dSlice(slices [][]float64) (float64, error) {
	if len(slices) == 0 {
		return 0, fmt.Errorf("cannot get min value from empty slice")
	}
	var min float64
	for _, slice := range slices {
		for _, val := range slice {
			if val < min {
				min = val
			}
		}
	}
	return min, nil
}

func RoundFloat64(x float64) float64 {
	return math.Floor(x + 0.5)
}

func FloorFloat64(x float64) float64 {
	return math.Floor(x)
}

func AbsInt(x int) int {
	if x >= 0 {
		return x
	}
	return -x
}

func MinFloat64(x, y float64) float64 {
	if x < y {
		return x
	}
	return y
}

func MaxFloat64(x, y float64) float64 {
	if x > y {
		return x
	}
	return y
}

func MaxInt(x, y int) int {
	if x > y {
		return x
	}
	return y
}

func MinInt(x, y int) int {
	if x < y {
		return x
	}
	return y
}

// []Cell ----------------------------------------------------------------------

// WrapCells takes []Cell and inserts Cells containing '\n' wherever a linebreak should go.
// DefaultTabWidth is the column width of a tab stop when a widget's
// TabWidth is left at zero.
const DefaultTabWidth = 8

// ExpandTabs replaces tab cells with spaces up to the next tab stop of the
// given width, measured from the start of the line, so text keeps its
// indentation. A width of 0 means DefaultTabWidth. See issue #250.
func ExpandTabs(cells []Cell, width int) []Cell {
	if width <= 0 {
		width = DefaultTabWidth
	}
	out := make([]Cell, 0, len(cells))
	x := 0
	for _, c := range cells {
		switch c.Rune {
		case '\n':
			x = 0
			out = append(out, c)
		case '\t':
			for n := width - x%width; n > 0; n-- {
				out = append(out, Cell{' ', c.Style})
			}
			x += width - x%width
		default:
			out = append(out, c)
			x += rw.RuneWidth(c.Rune)
		}
	}
	return out
}

// WrapCells inserts line breaks so that no line is wider than width cells,
// breaking at spaces and keeping every cell's own style. A word longer than
// a line is broken at the line end. See issues #296 and #301.
func WrapCells(cells []Cell, width uint) []Cell {
	if width == 0 {
		return cells
	}
	limit := int(width)
	out := make([]Cell, 0, len(cells))
	line := 0 // cells used on the current line, not counting the pending word
	var word, spaces []Cell
	for _, c := range cells {
		switch c.Rune {
		case '\n':
			out = append(out, spaces...)
			out = append(out, word...)
			out = append(out, c)
			line, word, spaces = 0, nil, nil
		case ' ':
			out = append(out, word...)
			line += CellsWidth(word)
			word = nil
			spaces = append(spaces, c)
		default:
			if line+CellsWidth(spaces)+CellsWidth(word)+rw.RuneWidth(c.Rune) > limit {
				if line+CellsWidth(spaces) > 0 {
					// The line has content: break before the word and drop
					// the spaces that preceded it.
					out = append(out, Cell{'\n', StyleClear})
					line, spaces = 0, nil
				} else {
					// The word alone overflows the line: break inside it.
					out = append(out, word...)
					out = append(out, Cell{'\n', StyleClear})
					word = nil
				}
			}
			if len(word) == 0 {
				// A word begins: the spaces before it belong to this line.
				out = append(out, spaces...)
				line += CellsWidth(spaces)
				spaces = nil
			}
			word = append(word, c)
		}
	}
	out = append(out, spaces...)
	out = append(out, word...)
	return out
}

// CellsWidth returns the display width of cells in terminal columns.
func CellsWidth(cells []Cell) int {
	w := 0
	for _, c := range cells {
		w += rw.RuneWidth(c.Rune)
	}
	return w
}

func RunesToStyledCells(runes []rune, style Style) []Cell {
	cells := []Cell{}
	for _, _rune := range runes {
		cells = append(cells, Cell{_rune, style})
	}
	return cells
}

func CellsToString(cells []Cell) string {
	runes := make([]rune, len(cells))
	for i, cell := range cells {
		runes[i] = cell.Rune
	}
	return string(runes)
}

func TrimCells(cells []Cell, w int) []Cell {
	s := CellsToString(cells)
	s = TrimString(s, w)
	runes := []rune(s)
	newCells := []Cell{}
	for i, r := range runes {
		newCells = append(newCells, Cell{r, cells[i].Style})
	}
	return newCells
}

func SplitCells(cells []Cell, r rune) [][]Cell {
	splitCells := [][]Cell{}
	temp := []Cell{}
	for _, cell := range cells {
		if cell.Rune == r {
			splitCells = append(splitCells, temp)
			temp = []Cell{}
		} else {
			temp = append(temp, cell)
		}
	}
	if len(temp) > 0 {
		splitCells = append(splitCells, temp)
	}
	return splitCells
}

type CellWithX struct {
	X    int
	Cell Cell
}

func BuildCellWithXArray(cells []Cell) []CellWithX {
	cellWithXArray := make([]CellWithX, len(cells))
	index := 0
	for i, cell := range cells {
		cellWithXArray[i] = CellWithX{X: index, Cell: cell}
		index += rw.RuneWidth(cell.Rune)
	}
	return cellWithXArray
}
