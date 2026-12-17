# Pearls

Reusable components for [Bubble Tea v2](https://charm.land/bubbletea/v2) applications. Intended to work alongside [Bubbles](https://charm.land/bubbles/v2) components.

Pearls requires Go 1.27 or later. Add it from your application's module root:

```sh
go get github.com/alesker/pearls@latest
```

## Tiles

A responsive grid of selectable tiles with keyboard and mouse navigation.
Tiles can display styled text, custom content, or nested tiles.

- [Package source](./tiles): `github.com/alesker/pearls/tiles`
- [Layout example](./tiles/content.go)

## Local development

Run `go test ./...` from the module root.
