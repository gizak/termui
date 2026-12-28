// Copyright 2017 Zack Guo <zack.y.guo@gmail.com>. All rights reserved.
// Use of this source code is governed by a MIT license that can
// be found in the LICENSE file.

package termui

import (
	"strings"
)

const (
	tokenFg       = "fg"
	tokenBg       = "bg"
	tokenModifier = "mod"

	tokenItemSeparator  = ","
	tokenValueSeparator = ":"

	tokenBeginStyledText = '['
	tokenEndStyledText   = ']'

	tokenBeginStyle = '('
	tokenEndStyle   = ')'

	tokenStyleKey = "]("
)

type parserState uint

type StyleBlock struct {
	Start int
	End   int
}

const (
	parserStateDefault parserState = iota
	parserStateStyleItems
	parserStateStyledText
)

// StyleParserColorMap can be modified to add custom color parsing to text
var StyleParserColorMap = map[string]Color{
	"red":     ColorRed,
	"blue":    ColorBlue,
	"black":   ColorBlack,
	"cyan":    ColorCyan,
	"yellow":  ColorYellow,
	"white":   ColorWhite,
	"clear":   ColorClear,
	"green":   ColorGreen,
	"magenta": ColorMagenta,
}

var modifierMap = map[string]Modifier{
	"bold":      ModifierBold,
	"underline": ModifierUnderline,
	"reverse":   ModifierReverse,
}

// readStyle translates an []rune like `fg:red,mod:bold,bg:white` to a style
func readStyle(runes []rune, defaultStyle Style) Style {
	style := defaultStyle
	split := strings.Split(string(runes), tokenItemSeparator)
	for _, item := range split {
		pair := strings.Split(item, tokenValueSeparator)
		if len(pair) == 2 {
			switch pair[0] {
			case tokenFg:
				style.Fg = StyleParserColorMap[pair[1]]
			case tokenBg:
				style.Bg = StyleParserColorMap[pair[1]]
			case tokenModifier:
				style.Modifier = modifierMap[pair[1]]
			}
		}
	}
	return style
}

// this will start at ]( and look backwards to find the [ and forward
// to find the ). It reports false when either bracket is missing, so text
// like "plain ]( text" or "[unclosed" is not mistaken for a style block.
func findStartEndOfStyle(pos int, runes []rune) (StyleBlock, bool) {
	start := -1
	for current := pos - 1; current >= 0; current-- {
		if runes[current] == tokenBeginStyledText {
			start = current
			break
		}
	}
	if start == -1 {
		return StyleBlock{}, false
	}

	end := -1
	for current := pos + 1; current < len(runes); current++ {
		if runes[current] == tokenEndStyle {
			end = current
			break
		}
	}
	if end == -1 {
		return StyleBlock{}, false
	}
	return StyleBlock{start, end}, true
}

// if are string is "foo [thing](style) foo [more](style)"
// this will return "foo ", "[thing](style)", " foo ", "[more](style)"
// All indexes are rune indexes; slicing happens on runes so multibyte
// text keeps its character boundaries.
func breakBlocksIntoStrings(s string) []string {
	runes := []rune(s)
	buff := []string{}
	blocks := findStyleBlocks(s)
	if len(blocks) == 0 {
		return buff
	}
	startEnd := len(runes)
	for i := len(blocks) - 1; i >= 0; i-- {
		b := blocks[i]
		item := string(runes[b.End+1 : startEnd])
		if item != "" {
			buff = append([]string{item}, buff...)
		}
		item = string(runes[b.Start : b.End+1])
		buff = append([]string{item}, buff...)
		startEnd = b.Start
	}
	item := string(runes[0:startEnd])
	if item != "" {
		buff = append([]string{item}, buff...)
	}
	return buff
}

// loop through positions and make [] of StyleBlocks. Blocks that do not
// form a complete "[text](style)" pair, or that overlap an already found
// block, are skipped so their text renders verbatim.
func findStyleBlocks(s string) []StyleBlock {
	items := []StyleBlock{}
	runes := []rune(s)

	next := 0
	for _, pos := range findStylePositions(s) {
		if pos < next {
			continue
		}
		sb, ok := findStartEndOfStyle(pos, runes)
		if !ok || sb.Start < next {
			continue
		}
		items = append(items, sb)
		next = sb.End + 1
	}
	return items
}

// "]( )" tells us we may have both a [text] and a (style): this returns
// the rune index of every "](" occurrence in s, in ascending order.
func findStylePositions(s string) []int {
	runes := []rune(s)
	buff := []int{}
	for i := 0; i+1 < len(runes); i++ {
		if runes[i] == tokenEndStyledText && runes[i+1] == tokenBeginStyle {
			buff = append(buff, i)
		}
	}
	return buff
}

func containsStyle(s string) bool {
	if strings.HasPrefix(s, string(tokenBeginStyledText)) &&
		strings.HasSuffix(s, string(tokenEndStyle)) &&
		strings.Contains(s, string(tokenEndStyledText)) &&
		strings.Contains(s, string(tokenBeginStyle)) {
		return true
	}
	return false
}

// [text](style) will return text
func extractTextFromBlock(item string) string {
	index := strings.Index(item, string(tokenEndStyledText))
	return item[1:index]
}

// [text](style) will return style
func extractStyleFromBlock(item string) string {
	index := strings.Index(item, string(tokenBeginStyle))
	return item[index+1 : len(item)-1]
}

// ParseStyles parses a string for embedded Styles and returns []Cell with the correct styling.
// Uses defaultStyle for any text without an embedded style.
// Syntax is of the form [text](fg:<color>,mod:<attribute>,bg:<color>).
// Ordering does not matter. All fields are optional.
func ParseStyles(s string, defaultStyle Style) []Cell {
	cells := []Cell{}

	items := breakBlocksIntoStrings(s)
	if len(items) == 0 {
		return RunesToStyledCells([]rune(s), defaultStyle)
	}

	for _, item := range items {
		if containsStyle(item) {
			text := extractTextFromBlock(item)
			styleText := extractStyleFromBlock(item)
			style := readStyle([]rune(styleText), defaultStyle)
			cells = append(cells, RunesToStyledCells([]rune(text), style)...)
		} else {
			cells = append(cells, RunesToStyledCells([]rune(item), defaultStyle)...)
		}
	}
	return cells
}
