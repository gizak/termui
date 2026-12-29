// Copyright 2017 Zack Guo <zack.y.guo@gmail.com>. All rights reserved.
// Use of this source code is governed by a MIT license that can
// be found in the LICENSE file.

//go:build ignore
// +build ignore

package main

import (
	"fmt"
	"log"

	ui "github.com/gizak/termui/v3"
	"github.com/gizak/termui/v3/widgets"
)

func main() {
	if err := ui.Init(); err != nil {
		log.Fatalf("failed to initialize termui: %v", err)
	}
	defer ui.Close()

	form := widgets.NewForm("name", "email")
	form.Title = "Form  (Enter: focus/submit  Esc: unfocus)"
	form.OnSubmit = func(fields []*widgets.FormField) {
		form.Title = fmt.Sprintf("Form  submitted: %v", form.Values())
	}
	form.SetRect(4, 4, 50, 9)

	render := func() {
		ui.Render(form)
	}
	render()

	for e := range ui.PollEvents() {
		if e.Type != ui.KeyboardEvent {
			continue
		}
		// Unconsumed keys belong to the app: q still quits.
		if !form.HandleKey(e) && (e.ID == "q" || e.ID == "<C-c>") {
			return
		}
		render()
	}
}
