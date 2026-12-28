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

// Draw renders the current frame composed with the label via FormatString;
// Advance cycles through the frames and wraps. See PR #338.
func TestSpinnerRendersFrameAndLabel(t *testing.T) {
	s := NewSpinner()
	s.Frames = []string{"|", "/", "-", "\\"}
	s.Label = "loading"
	s.FormatString = "%s [%s]" // frame, label
	s.SetRect(0, 0, 20, 4)

	buf := ui.NewBuffer(s.GetRect())
	s.Draw(buf)
	if got := cellRow(buf, s.Inner, s.Inner.Min.Y); !strings.Contains(got, "loading [|]") {
		t.Fatalf("frame 0: %q, want it to contain %q", got, "loading [|]")
	}

	s.Advance()
	buf = ui.NewBuffer(s.GetRect())
	s.Draw(buf)
	if got := cellRow(buf, s.Inner, s.Inner.Min.Y); !strings.Contains(got, "loading [/]") {
		t.Fatalf("frame 1: %q, want it to contain %q", got, "loading [/]")
	}

	// Advance wraps at the end of the frame list.
	s.Index = len(s.Frames) - 1
	s.Advance()
	if s.Index != 0 {
		t.Fatalf("Advance did not wrap: Index = %d, want 0", s.Index)
	}
}

// LabelOnRight swaps the FormatString arguments.
func TestSpinnerLabelOnRight(t *testing.T) {
	s := NewSpinner()
	s.Label = "busy"
	s.LabelOnRight = true
	s.FormatString = "[%s] %s"
	s.SetRect(0, 0, 20, 4)

	buf := ui.NewBuffer(s.GetRect())
	s.Draw(buf)
	if got := cellRow(buf, s.Inner, s.Inner.Min.Y); !strings.Contains(got, "[|] busy") {
		t.Fatalf("label-on-right: %q, want it to contain %q", got, "[|] busy")
	}
}

// No frames: Draw is a no-op, not a panic.
func TestSpinnerNoFrames(t *testing.T) {
	s := NewSpinner()
	s.Frames = nil
	s.SetRect(0, 0, 10, 3)
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("Draw panicked with no frames: %v", r)
			}
		}()
		s.Draw(ui.NewBuffer(s.GetRect()))
	}()
}

func cellRow(buf *ui.Buffer, inner image.Rectangle, y int) string {
	s := ""
	for x := inner.Min.X; x < inner.Max.X; x++ {
		s += string(buf.GetCell(image.Pt(x, y)).Rune)
	}
	return strings.TrimRight(s, " ")
}
