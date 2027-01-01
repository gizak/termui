# Changelog
All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- `Table.ColumnSeparator` hides the │ between columns; cells keep their
  positions so `ColumnWidths` keep their meaning, and with `FillRow` the
  blank separator cell carries the row background [#319] [#246] [#252] [#278]
- `_examples/autoscroll.go`: an auto-scrolling list example with styled and
  multi-byte rows [#289] [#325]
  (wraps long rows with `WrapText` and follows the tail with `ScrollBottom`)
- `Spinner`: an animated loading indicator with customisable frames, label,
  label placement and format string [#193] [#338]
- `HorizontalStackedBar`: a horizontal orientation for stacked bars — segments
  stack left to right per row, rows stack down, labels sit on the left [#290] [#339]
- `Table.TextWrap` wraps long cell text onto following lines instead of
  truncating it; `Draw` never modifies `Table.Rows` [#154]

- `TextBox` and `Form`: single-line input widgets. `TextBox` stores text as
  cells (the cursor moves over characters, never bytes, and the cursor is
  drawn with reverse video); `Form` renders named fields, routes keys to the
  active field, starts unfocused so apps keep `q` for quitting, and submits
  via `OnSubmit` [#34] [#129] [#316]

### Fixed

- `TextBox` and `Form` insert spaces (`<Space>`) and non-ASCII characters,
  treat typed text literally instead of parsing style tags, and lay out
  wide runes and non-ASCII labels by display width [#379]
- Modifiers now map to the right termbox attributes: `ModifierReverse`
  renders reversed video instead of hiding the text, and `ModifierUnderline`
  underlines instead of blinking [#381]
- `Grid`: adjacent rows and columns share the same rounded edge, so two
  quarter-width columns line up with a half-width column [#317]
- `PieChart`: labels sit at 0.6 radius and are centred on their anchor, so they
  rest on their own slice instead of floating inside the pie or leaning right;
  the `PieChartLabel` callback signature is unchanged [#340]
- `List`: the selected row keeps its inline colour tags instead of being flattened to
  `SelectedRowStyle` [#248]
- `Plot`: a series with fewer than two points, or data that is all zero, no longer
  panics on draw; a single point is drawn as a point [#282]
- `Paragraph` and `List` expand tabs to the next tab stop instead of dropping
  them; `Paragraph.TabWidth` sets the stop width [#250]
- `WrapCells` wraps on cells instead of on the string, so every cell keeps its
  own style across breaks, long words are broken at the line end, and
  double-width runes count as two columns; `List` computes its window in
  lines so wrapped rows no longer hide the selected row [#296] [#301]
- Widget default colour and style slices are cloned per widget, so configuring
  one plot or chart no longer recolours the other widgets or the theme [#324]
- `TabPane`: with more tabs than fit the pane, the strip scrolls so the active
  tab stays visible; separators use the dashed vertical character that renders
  reliably across terminals; wide (multibyte) names advance by cell width [#229] [#334]
- Style parsing no longer eats `]` (or `(`) from text that contains brackets
  without style intent, e.g. `array[0]`; malformed or overlapping style blocks
  render verbatim instead of panicking or garbling multibyte text [#311]
- `Gauge`: the label is drawn in a colour that contrasts with the bar instead of
  relying on reverse video, which made it invisible on light bars and with
  termbox-go 1.1.1 [#306] [#315]
- `List`: scrolling an empty list no longer leaves `SelectedRow` at -1, which
  made the next draw panic with `index out of range [-1]` [#326]
- Plot now honors `DrawLeft` for dot and braille markers, keeping the latest
  samples visible at the right edge as data grows [#212]

## [3.2.0] - 2026-12-27

First release since 3.1.0 (July 2019). It includes everything merged to `master` in the
meantime and a tooling overhaul; there are no breaking API changes.

### Added

- CI: GitHub Actions builds, vets, tests and gofmt-checks every push and pull request on
  Linux, macOS and Windows, on the minimum supported Go and the latest release, and
  smoke-tests every example under tmux [#345]
- `scripts/smoke.sh` (`make smoke`): runs each example headlessly, checks that it rendered,
  quits it with `q` and checks the exit status [#345]
- `Sparkline.MaxHeight` caps the height of a sparkline's bars [#327]
- Contributing guide, issue and pull request templates, security policy and code of
  conduct [#345]
- Guide for driving the examples from [Rex](docs/developing-with-rex.md) [#345]

### Changed

- Minimum Go version is now 1.19, the version shipped by Debian oldstable (was 1.15) [#345]
- Dependencies updated: `go-runewidth` v0.0.15, `go-wordwrap` v1.0.1, `termbox-go` v1.1.1,
  `uniseg` v0.4.4 [#327]
- Source tree moved from the `v3/` subdirectory to the repository root; the import path is
  unchanged [#288]
- README rewritten: badges, current requirements and release model, pkg.go.dev link [#345]

### Fixed

- `BarChart` no longer draws incorrectly when a value is negative [#337]
- Malformed build constraint in the `tree` example; all build tags now carry a `//go:build`
  line [#345]

### Removed

- `_scripts/copyright_header.py`, which targeted directories that no longer exist [#345]

## [3.1.0] - 2019-07-15

### Added

- Added Tree widget [#237]

## [3.0.0] - 2019-03-07

### Changed

- Added sync.Locker interface to Drawable interface

## 2019-03-01

### Changed

- Change scroll method names in List widget

### Fixed

- Fix List widget scrolling

## 2019-02-28

### Added

- Add `ColumnResizer` to table which allows for custom column sizing
- Add widget padding

### Changed

- Change various widget field names
- s/`TextParse`/`ParseStyles`
- Remove `AddColorMap` in place of modifying `StyleParserColorMap` directly

## 2019-01-31

### Added

- Add more scrolling options to List

### Changed

- Make list scroll automatically

### Added

## 2019-01-26

### Added

- Add scrolling to List widget
- Add WrapText option to Paragraph
  - controls if text should wrap automatically

## 2019-01-24

### Added

- Add image widget [#126]

### Changed

- Change LineChart to Plot
  - Added ScatterPlot mode which plots points instead of lines between points

## 2019-01-23

### Added

- Add `Canvas` which allows for drawing braille lines to a `Buffer`

### Changed

- Set `termbox-go` backend to 256 colors by default
- Moved widgets to `github.com/gizak/termui/widgets`
- Rewrote widgets (check examples and code)
- Rewrote grid
  - grids are instantiated locally instead of through `termui.Body`
  - grids can be nested
  - change grid layout mechanism
    - columns and rows can be arbitrarily nested
    - column and row size is now specified as a ratio of the available space
- `Cell`s now contain a `Style` which holds a `Fg`, `Bg`, and `Modifier`
- Change `Bufferer` interface to `Drawable`
  - Add `GetRect` and `SetRect` methods to control widget sizing
  - Change `Buffer` method to `Draw`
    - `Draw` takes a `Buffer` and draws to it instead of returning a new `Buffer`
- Refactor `Theme`
  - `Theme` is now a large struct which holds the default `Styles` of everything
- Combine `TermWidth` and `TermHeight` functions into `TerminalDimensions`
- Rework `Block`
- Rework `Buffer` methods
- Decremente color numbers by 1 to match xterm colors
- Change text parsing
  - change style items from `fg-color` to `fg:color`
  - adde mod item like `mod:reverse`

## 2018-11-29

### Changed

- Move Tabpane from termui/extra to termui and rename it to TabPane
- Rename PollEvent to PollEvents

## 2018-11-28

### Changed

- Migrate from Dep to vgo
- Overhaul the event system
  - check the wiki/examples for details
- Rename Par widget to Paragraph
- Rename MBarChart widget to StackedBarChart

[#237]: https://github.com/gizak/termui/pull/237
[#126]: https://github.com/gizak/termui/pull/126

[Unreleased]: https://github.com/gizak/termui/compare/v3.2.0...HEAD
[3.2.0]: https://github.com/gizak/termui/compare/v3.1.0...v3.2.0
[3.1.0]: https://github.com/gizak/termui/compare/v3.0.0...v3.1.0
[3.0.0]: https://github.com/gizak/termui/compare/v2.3.0...v3.0.0
[#345]: https://github.com/gizak/termui/pull/345
[#379]: https://github.com/gizak/termui/issues/379
[#381]: https://github.com/gizak/termui/issues/381
[#248]: https://github.com/gizak/termui/issues/248
[#282]: https://github.com/gizak/termui/issues/282
[#250]: https://github.com/gizak/termui/issues/250
[#306]: https://github.com/gizak/termui/issues/306
[#315]: https://github.com/gizak/termui/issues/315
[#317]: https://github.com/gizak/termui/issues/317
[#296]: https://github.com/gizak/termui/issues/296
[#301]: https://github.com/gizak/termui/issues/301
[#324]: https://github.com/gizak/termui/pull/324
[#311]: https://github.com/gizak/termui/issues/311
[#305]: https://github.com/gizak/termui/issues/305
[#154]: https://github.com/gizak/termui/issues/154
[#290]: https://github.com/gizak/termui/issues/290
[#339]: https://github.com/gizak/termui/pull/339
[#193]: https://github.com/gizak/termui/issues/193
[#338]: https://github.com/gizak/termui/pull/338
[#319]: https://github.com/gizak/termui/pull/319
[#246]: https://github.com/gizak/termui/pull/246
[#252]: https://github.com/gizak/termui/issues/252
[#278]: https://github.com/gizak/termui/issues/278
[#289]: https://github.com/gizak/termui/pull/289
[#325]: https://github.com/gizak/termui/issues/325
[#340]: https://github.com/gizak/termui/pull/340
[#229]: https://github.com/gizak/termui/issues/229
[#326]: https://github.com/gizak/termui/issues/326
[#337]: https://github.com/gizak/termui/pull/337
[#327]: https://github.com/gizak/termui/pull/327
[#288]: https://github.com/gizak/termui/pull/288
[#212]: https://github.com/gizak/termui/issues/212
