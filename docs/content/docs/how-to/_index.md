---
title: "How-To Guides"
weight: 30
---

# How-To Guides

## Backend-Neutral Physical Unit (`mm` / `pt`) Layout

Use a face loaded at the same DPI as the coordinate conversion.

```go
face, err := util.GetFace("goregular", 11, 300)
if err != nil {
	return err
}
mm := wordwrap.UnitScale(300.0 / 25.4)
bounds, err := mm.Rectangle(12, 15, 75, 40)
if err != nil {
	return err
}
w := wordwrap.NewSimpleWrapper([]*wordwrap.Content{
	wordwrap.NewContent("Alpha beta\n\nGamma delta"),
}, face)
page, err := w.LayoutPage(bounds)
if err != nil {
	return err
}
```

The page reports pending input, overflow, and stalled pagination. Its lines carry their original boxes and position statistics. Convert fixed coordinates with `mm.Value`. For points at the same DPI, use `wordwrap.UnitScale(300.0 / 72)`.

Use `WithTextMeasurement` to return your own token advances and font metrics in layout units. `UnitScale.Fixed` checks and converts physical measurements. For arbitrary inline objects, pass an existing box or `NewMeasuredBox` to `NewBoxContent`. Use `WithID` to carry extra data to the renderer.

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

Always pass the target's actual `Bounds()` or construct a measured page with `UnitScale.Rectangle(x, y, width, height)`. Wrapping and `TiledImage` respect non-zero `image.Rectangle.Min` origins.
