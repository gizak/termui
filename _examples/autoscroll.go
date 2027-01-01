// Copyright 2017 Zack Guo <zack.y.guo@gmail.com>. All rights reserved.
// Use of this source code is governed by a MIT license that can
// be found in the LICENSE file.

//go:build ignore
// +build ignore

package main

import (
	"fmt"
	"log"
	"time"

	ui "github.com/gizak/termui/v3"
	"github.com/gizak/termui/v3/widgets"
)

func main() {
	if err := ui.Init(); err != nil {
		log.Fatalf("failed to initialize termui: %v", err)
	}
	defer ui.Close()

	l := widgets.NewList()
	l.Title = "Autoscroll (wrap: on, w toggles)"
	l.Rows = []string{
		"[0] github.com/gizak/termui/v3",
		"[1] [你好，世界](fg:blue) — a long log line that wraps across multiple rows when wrap is on",
		"[2] [こんにちは世界](fg:red)",
	}
	l.TextStyle = ui.NewStyle(ui.ColorYellow)
	// Wrap long log rows instead of truncating them by N characters yourself (#325).
	l.WrapText = true
	l.SetRect(0, 0, 46, 12)
	l.ScrollBottom() // start following the newest row

	ui.Render(l)

	previousKey := ""
	tick := time.NewTicker(1 * time.Second)
	uiEvents := ui.PollEvents()
	counter := 2
	for {
		select {
		case <-tick.C:
			wasAtBottom := l.SelectedRow >= len(l.Rows)-1
			counter++
			l.Rows = append(l.Rows, fmt.Sprintf("[%d] New log line %d — long enough to wrap across several lines in the list", counter, counter))

			// Follow the tail only if the user was already at the bottom, and
			// scroll by row selection (ScrollBottom) so wrapped line heights are
			// accounted for by List.Draw — not by ScrollPageDown.
			if wasAtBottom {
				l.ScrollBottom()
			}
			ui.Render(l)

		case e := <-uiEvents:
			switch e.ID {
			case "q", "<C-c>":
				return
			case "w":
				l.WrapText = !l.WrapText
				if l.WrapText {
					l.Title = "Autoscroll (wrap: on, w toggles)"
				} else {
					l.Title = "Autoscroll (wrap: off, w toggles)"
				}
			case "j", "<Down>":
				l.ScrollDown()
			case "k", "<Up>":
				l.ScrollUp()
			case "<C-d>":
				l.ScrollHalfPageDown()
			case "<C-u>":
				l.ScrollHalfPageUp()
			case "<C-f>":
				l.ScrollPageDown()
			case "<C-b>":
				l.ScrollPageUp()
			case "g":
				if previousKey == "g" {
					l.ScrollTop()
				}
			case "<Home>":
				l.ScrollTop()
			case "G", "<End>":
				l.ScrollBottom()
			}

			if previousKey == "g" {
				previousKey = ""
			} else {
				previousKey = e.ID
			}

			ui.Render(l)
		}
	}
}
