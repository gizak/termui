// Copyright 2017 Zack Guo <zack.y.guo@gmail.com>. All rights reserved.
// Use of this source code is governed by a MIT license that can
// be found in the LICENSE file.

//go:build ignore
// +build ignore

package main

import (
	"log"

	ui "github.com/gizak/termui/v3"
	"github.com/gizak/termui/v3/widgets"
)

func main() {
	if err := ui.Init(); err != nil {
		log.Fatalf("failed to initialize termui: %v", err)
	}
	defer ui.Close()

	table1 := widgets.NewTable()
	table1.Rows = [][]string{
		[]string{"header1", "header2", "header3"},
		[]string{"你好吗", "Go-lang is so cool", "Im working on Ruby"},
		[]string{"2016", "10", "11"},
	}
	table1.TextStyle = ui.NewStyle(ui.ColorWhite)
	table1.SetRect(0, 0, 60, 10)

	ui.Render(table1)

	table2 := widgets.NewTable()
	table2.Rows = [][]string{
		[]string{"header1", "header2", "header3"},
		[]string{"Foundations", "Go-lang is so cool", "Im working on Ruby"},
		[]string{"2016", "11", "11"},
	}
	table2.TextStyle = ui.NewStyle(ui.ColorWhite)
	table2.TextAlignment = ui.AlignCenter
	table2.RowSeparator = false
	table2.SetRect(0, 10, 20, 20)

	ui.Render(table2)

	table3 := widgets.NewTable()
	table3.Rows = [][]string{
		[]string{"header1", "header2", "header3"},
		[]string{"AAA", "BBB", "CCC"},
		[]string{"DDD", "EEE", "FFF"},
		[]string{"GGG", "HHH", "III"},
	}
	table3.TextStyle = ui.NewStyle(ui.ColorWhite)
	table3.RowSeparator = true
	table3.BorderStyle = ui.NewStyle(ui.ColorGreen)
	table3.SetRect(0, 30, 70, 20)
	table3.FillRow = true
	table3.RowStyles[0] = ui.NewStyle(ui.ColorWhite, ui.ColorBlack, ui.ModifierBold)
	table3.RowStyles[2] = ui.NewStyle(ui.ColorWhite, ui.ColorRed, ui.ModifierBold)
	table3.RowStyles[3] = ui.NewStyle(ui.ColorYellow)

	ui.Render(table3)

	// Fixed column widths, in terminal cells. There is a one-cell gap between
	// columns, so these fill the 48 cells inside the border: 6 + 1 + 30 + 1 + 10.
	table4 := widgets.NewTable()
	table4.Title = "Fixed ColumnWidths"
	table4.Rows = [][]string{
		[]string{"id", "description", "status"},
		[]string{"1", "a wide column for longer text", "done"},
	}
	table4.ColumnWidths = []int{6, 30, 10}
	table4.SetRect(20, 10, 70, 15)

	ui.Render(table4)

	// Column widths that follow the table's width. ColumnResizer runs on every
	// Draw: here the outer columns stay fixed and the middle one takes the rest.
	table5 := widgets.NewTable()
	table5.Title = "ColumnResizer (resize the terminal)"
	table5.Rows = [][]string{
		[]string{"id", "description", "status"},
		[]string{"1", "this column grows with the terminal", "done"},
	}
	table5.ColumnResizer = func() {
		const id, status, gaps = 6, 10, 2
		description := ui.MaxInt(table5.Inner.Dx()-id-status-gaps, 1)
		table5.ColumnWidths = []int{id, description, status}
	}
	termWidth, _ := ui.TerminalDimensions()
	table5.SetRect(20, 15, ui.MaxInt(termWidth, 70), 20)

	ui.Render(table5)

	uiEvents := ui.PollEvents()
	for {
		e := <-uiEvents
		switch e.ID {
		case "q", "<C-c>":
			return
		case "<Resize>":
			payload := e.Payload.(ui.Resize)
			table5.SetRect(20, 15, ui.MaxInt(payload.Width, 70), 20)
			ui.Clear()
			ui.Render(table1, table2, table3, table4, table5)
		}
	}
}
