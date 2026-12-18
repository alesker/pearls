# Pearls

Reusable components for [Bubble Tea v2](https://charm.land/bubbletea/v2) applications. Intended to work alongside [Bubbles](https://charm.land/bubbles/v2) components.

Pearls requires Go 1.27 or later. Add it from your application's module root:

```sh
go get github.com/alesker/pearls@latest
```

## Tiles

A responsive grid of selectable tiles with keyboard and mouse navigation.
Tiles can display styled text, custom content, or nested tiles.

Set `TopLeft`, `TopRight`, `BottomLeft` and `BottomRight` independently on
`tiles.Tile`. Each label accepts plain or ANSI-styled text, including any
padding you want. Opposing labels share the edge and leave at least one
border cell between them. Borderless tiles render only their content.

Use `tiles.WithAspectRatio(referenceHeight, minRatio, maxRatio)` to choose a
preferred range of column widths. The ratios measure terminal cells per row.
For example:

```go
grid := tiles.New(tiles.WithAspectRatio(7, 5.5, 8.5), tiles.WithColumnGap(2))
size := grid.Measure(108) // 2 columns, 53 cells each
```

This example prefers widths of 39–59 whole cells. Pearls uses the fewest
columns that fit the range, including the gaps. If another column would make
the tiles too narrow, it lets them exceed the preferred maximum. A narrow
terminal always gets at least one column.

The reference height only sets column widths. Groups share the same columns
even when a row is partly empty or nested content makes some tiles taller.
For a standalone `tiles.Grid`, use `grid.SetAspectRatio` with the same arguments.
Use `tiles.WithMinWidth` alone to fit as many columns as possible.

For selection colors, the host app can run `tea.RequestBackgroundColor` and
`tea.RequestForegroundColor` from its `Init` and forward the replies and
`tea.ColorProfileMsg` to `tiles.Model.Update`. When the host detects an
appearance change, call `ClearTerminalColors` and run both requests again.
The selection border stays visible until both colors are available.

- [Package source](./tiles): `github.com/alesker/pearls/tiles`
- [Layout example](./tiles/content.go)

## Local development

Run `go test ./...` from the module root.
