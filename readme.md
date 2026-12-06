# golang-wordwrap

[![Go Reference](https://pkg.go.dev/badge/github.com/arran4/golang-wordwrap.svg)](https://pkg.go.dev/github.com/arran4/golang-wordwrap)

A lightweight Go library for text wrapping, pagination, positional layout, and backend-neutral measurement.

- **Developer Portal:** <https://arran4.github.io/golang-wordwrap/>
- **API Reference:** <https://pkg.go.dev/github.com/arran4/golang-wordwrap>

## What It Does

- Wraps plain text (and arbitrary measurable `Box` or `FlowItem[T]` items) inside rectangles with overflow policies (`StrictBorders`, `DescentOverflow`, `FullOverflowDuplicate`) and per-line or whole-block alignment.
- Supports two-pass width/height constraint sizing (`TextToSpecs` / `LayoutToSpecs`).
- Provides backend-neutral measurement and pagination (`LayoutFlow`, `TextMeasurer`, `FaceMeasurer`) in caller-defined units (pixels, millimetres, points) without allocating raster images.
- Exposes narrow extension interfaces (`BoxConfigAdder`, `FoldConfigAdder`, `PostBoxOptionAdder`, `LineOptionAdder`, `SpecLayoutWrapper`) so higher-level libraries such as [`golang-rich-text`](https://github.com/arran4/golang-rich-text) and [`golang-rpg-textbox`](https://github.com/arran4/golang-rpg-textbox) compose cleanly without copying wrapping logic.

## What It Deliberately Does Not Do

- Does not force rich-text styling, Markdown/HTML parsing, Ebiten, or PDF/SVG dependencies on plain-text callers.
- Does not require an `image.Image` buffer to measure, wrap, or paginate content.

## Installation

Requires Go 1.26 or newer:

```sh
go get github.com/arran4/golang-wordwrap@latest
```

## Minimal Example

```go
package main

import (
	"fmt"
	"image"
	"image/draw"

	wordwrap "github.com/arran4/golang-wordwrap"
	"github.com/arran4/golang-wordwrap/util"
)

func main() {
	face, err := util.GetFace("goregular", 14, 96)
	if err != nil {
		panic(err)
	}

	canvas := image.NewRGBA(image.Rect(0, 0, 260, 120))
	draw.Draw(canvas, canvas.Bounds(), image.White, image.Point{}, draw.Src)
	if err := wordwrap.SimpleWrapTextToImage(
		"Plain text wrapped and centered by golang-wordwrap.",
		canvas,
		face,
		wordwrap.HorizontalCenterLines,
		wordwrap.VerticalCenterBlock,
	); err != nil {
		panic(err)
	}

	mm := wordwrap.FaceMeasurer(face, 25.4/300.0)
	items := wordwrap.TokenizeFlow("Backend-neutral layout in millimetres.", mm, wordwrap.LatinTokenizer)
	plan := wordwrap.LayoutFlow(items, wordwrap.LayoutConfig{MaxWidth: 70, TrimTrailingSpace: true})
	fmt.Printf("Laid out %d line(s) across %d page(s)\n", len(plan.Pages[0].Lines), len(plan.Pages))
}
```

See [`examples/basic/main.go`](examples/basic/main.go) for the full runnable sample.

## Ecosystem Integration

| Library | Role | Link |
| --- | --- | --- |
| `golang-wordwrap` | Generic wrapping, pagination, constraints, `LayoutFlow` | [Docs](https://arran4.github.io/golang-wordwrap/) |
| `golang-rich-text` | Styled spans, inline images, decorators, rich layout | [Repo](https://github.com/arran4/golang-rich-text) |
| `golang-frame` | Nine-slice frame geometry and rendering | [Repo](https://github.com/arran4/golang-frame) |
| `golang-rpg-textbox` | Dialogue boxes, grapheme reveal, themes | [Repo](https://github.com/arran4/golang-rpg-textbox) |

## Compatibility & Migration

- Existing `SimpleWrapper`, `SimpleWrapTextToImage`, `SimpleWrapTextToRect`, `TextToSpecs`, `NewContent`, and `util.OpenFont` APIs are preserved for compatibility.
- New callers should prefer `golang.org/x/image/font/opentype` (`util.OpenOpenTypeFont`, `util.GetOpenTypeFace`, `util.GetFace`) over the deprecated `*truetype.Font` helpers.
- See [Migration & Compatibility](https://arran4.github.io/golang-wordwrap/docs/migration/) for implementing external `Boxer`, `Folder`, and `Wrapper` adapters.

## License

Apache License 2.0 — see [LICENSE](LICENSE).
