//go:build ignore

// Demonstration for #379: Form and TextBox dropped the space bar and every
// non-ASCII key, parsed typed text as style markup, and drew wide runes one
// column apart so they overlapped. The same keys go to both builds: Enter
// focuses, then "hi 你好 [ok](fg:red)" is typed into the first field, Down
// switches to the field with the wide label and "é" is typed there, Enter
// submits. The box under the form counts the characters each field holds
// (the field itself shows the text; a Paragraph would parse its brackets).
//
// Record (see CONTRIBUTING.md):
//
//	go build -o /tmp/before _repro/379/main.go   # on master
//	go build -o /tmp/after  _repro/379/main.go   # on the fix
//	go run ./internal/cmd/beforeafter -title "#379 Form input: space, Unicode, brackets" \
//	    -label-before "BEFORE  master" -label-after "AFTER  fix" \
//	    -before /tmp/before -after /tmp/after \
//	    -keys "Enter,h,i,Space,你,好,Space,[,o,k,],(,f,g,:,r,e,d,),Down,é,Enter,q" \
//	    -hold 400ms -fps 4 -size 46x9 \
//	    -out docs/fixes/379/before_after.gif
package main

import (
	"fmt"
	"log"
	"unicode/utf8"

	ui "github.com/gizak/termui/v3"
	"github.com/gizak/termui/v3/widgets"
)

func main() {
	if err := ui.Init(); err != nil {
		log.Fatalf("failed to initialize termui: %v", err)
	}
	defer ui.Close()

	form := widgets.NewForm("name", "名前")
	form.Title = "Form"
	form.SetRect(0, 0, 46, 4)

	values := widgets.NewParagraph()
	values.Title = "Values()"
	values.SetRect(0, 4, 46, 9)

	render := func() {
		v := form.Values()
		values.Text = fmt.Sprintf("name: %d characters (18 typed)\n名前: %d characters (1 typed)",
			utf8.RuneCountInString(v[0]), utf8.RuneCountInString(v[1]))
		ui.Render(form, values)
	}
	render()

	for e := range ui.PollEvents() {
		if e.Type != ui.KeyboardEvent {
			continue
		}
		if !form.HandleKey(e) && (e.ID == "q" || e.ID == "<C-c>") {
			return
		}
		render()
	}
}
