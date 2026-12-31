# termui

[![CI](https://github.com/gizak/termui/actions/workflows/ci.yml/badge.svg)](https://github.com/gizak/termui/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/gizak/termui/v3)](https://goreportcard.com/report/github.com/gizak/termui/v3)
[![Go Reference](https://pkg.go.dev/badge/github.com/gizak/termui/v3.svg)](https://pkg.go.dev/github.com/gizak/termui/v3)
[![Release](https://img.shields.io/github/v/release/gizak/termui.svg)](https://github.com/gizak/termui/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

[<img src="./_assets/demo.gif" alt="demo cast under osx 10.10; Terminal.app; Menlo Regular 12pt." width="100%">](./_examples/demo.go)

termui is a cross-platform and fully-customizable terminal dashboard and widget library written purely in Go, built on [termbox-go](https://github.com/nsf/termbox-go). It is inspired by [blessed-contrib](https://github.com/yaronn/blessed-contrib) and [ratatui](https://github.com/ratatui/ratatui).

## Status

Active. **v3** is the current major version (`github.com/gizak/termui/v3`) and receives bug-fix releases. The next major, **v4**, will replace termbox-go with [tcell](https://github.com/gdamore/tcell) for truecolor and better terminal support, under the `/v4` import path. Contributions and additional maintainers are welcome; see [CONTRIBUTING.md](CONTRIBUTING.md).

## Features

- Several premade widgets for common use cases
- Easily create custom widgets
- Position widgets either in a relative grid or with absolute coordinates
- Keyboard, mouse, and terminal resizing events
- Colors and styling

## Requirements

Go 1.19 or newer. termui tracks the Go version shipped by the current Debian **oldstable**, which is also the minimum version exercised by CI.

`Plot` (with its default `MarkerBraille`) and `Canvas` draw with Braille patterns (U+2800–U+28FF). Not every terminal font covers that range: some show empty cells, and some render the unused dots as visible circles, which makes plots look faint or wrong. If charts render oddly, switch to a font with full Braille coverage — for example Symbola or a Nerd Font.

## Installation

Go modules handle everything. Import the module with the `/v3` suffix and run `go mod tidy`, or pin the latest release explicitly:

```sh
go get github.com/gizak/termui/v3@latest
```

## Hello World

```go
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

	p := widgets.NewParagraph()
	p.Text = "Hello World!"
	p.SetRect(0, 0, 25, 5)

	ui.Render(p)

	for e := range ui.PollEvents() {
		if e.Type == ui.KeyboardEvent {
			break
		}
	}
}
```

## Widgets

- [BarChart](./_examples/barchart.go)
- [Canvas](./_examples/canvas.go) (for drawing braille dots)
- [Gauge](./_examples/gauge.go)
- [Image](./_examples/image.go)
- [List](./_examples/list.go)
- [Tree](./_examples/tree.go)
- [Paragraph](./_examples/paragraph.go)
- [PieChart](./_examples/piechart.go)
- [Plot](./_examples/plot.go) (for scatterplots and linecharts)
- [Sparkline](./_examples/sparkline.go)
- [StackedBarChart](./_examples/stacked_barchart.go)
- [Table](./_examples/table.go)
- [Tabs](./_examples/tabs.go)

Each example doubles as documentation for its widget and exits on `q`. Run one with `go run _examples/{example}.go`, or all of them in sequence with `make run-examples`.

## Documentation

- [pkg.go.dev reference](https://pkg.go.dev/github.com/gizak/termui/v3)
- [wiki](https://github.com/gizak/termui/wiki)
- [CONTRIBUTING.md](CONTRIBUTING.md) for developing, testing and submitting changes

## Uses

- [dockdash](https://github.com/byrnedo/dockdash)
- [expvarmon](https://github.com/divan/expvarmon)
- [go-ethereum/monitorcmd](https://github.com/ethereum/go-ethereum/blob/master/cmd/geth/monitorcmd.go)
- [go-jira-ui](https://github.com/mikepea/go-jira-ui)
- [gotop](https://github.com/cjbassi/gotop)
- [termeter](https://github.com/atsaki/termeter)
- [updo](https://github.com/Owloops/updo)

## Related Works

- [blessed-contrib](https://github.com/yaronn/blessed-contrib)
- [bubbletea](https://github.com/charmbracelet/bubbletea)
- [gocui](https://github.com/jroimartin/gocui)
- [ratatui](https://github.com/ratatui/ratatui) (Rust)
- [termdash](https://github.com/mum4k/termdash)
- [tview](https://github.com/rivo/tview)

## License

[MIT](LICENSE)
