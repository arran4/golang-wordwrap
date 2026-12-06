---
title: "How-To Guides"
weight: 30
---

# How-To Guides

## Backend-Neutral Physical Unit (`mm` / `pt`) Layout

Measure in physical millimetres without allocating `image.RGBA` (see [`examples/measured_mm/main.go`](https://github.com/arran4/golang-wordwrap/blob/main/examples/measured_mm/main.go)):

```go
const dpi = 300.0
m := wordwrap.FaceMeasurer(face, 25.4/dpi)
items := wordwrap.TokenizeFlow("Alpha beta\n\nGamma delta", m, wordwrap.LatinTokenizer)
plan := wordwrap.LayoutFlow(items, wordwrap.LayoutConfig{
	OriginX:           12.0,
	OriginY:           15.0,
	MaxWidth:          75.0,
	MaxHeight:         40.0,
	LineSpacing:       1.2,
	Paginate:          true,
	TrimTrailingSpace: true,
})
```

## Custom Fonts with `opentype`

Prefer `golang.org/x/image/font/opentype` via `util.OpenOpenTypeFont`, `util.GetOpenTypeFace`, or `util.GetFace`:

```go
face, err := util.GetFace("goregular", 18, 96)
```

## Chaining Multiple `DrawOption` Hooks

`SourceImageMapper`, `BoxRecorder`, and `BoxDrawMap` compose in registration order:

```go
err := sw.RenderLines(
	img,
	lines,
	rect.Min,
	wordwrap.BoxRecorder(recordWordBounds),
	wordwrap.BoxRecorder(recordAnalytics),
)
```

## Non-Zero Coordinate Origins

Always pass the target's actual `Bounds()` or set `LayoutConfig.OriginX` / `OriginY`. Wrapping and `TiledImage` respect non-zero `image.Rectangle.Min` origins.
