---
title: "How-To Guides"
weight: 30
---

# How-To Guides

## Custom Fonts with `opentype`

Prefer `golang.org/x/image/font/opentype` via `util.OpenOpenTypeFont` and `util.GetOpenTypeFace` (or `util.GetFace`):

```go
face, err := util.GetFace("goregular", 18, 96)
```

Legacy `util.OpenFont` / `util.GetFontFace` remain available with deprecation notices for existing consumers.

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
