---
title: "Tutorials"
weight: 20
---

# Tutorials

## 1. Wrap Plain Text onto an `image.RGBA`

```go
img := image.NewRGBA(image.Rect(0, 0, 320, 180))
face := basicfont.Face7x13
err := wordwrap.SimpleWrapTextToImage(
	"Hello from golang-wordwrap!",
	img,
	face,
	wordwrap.HorizontalCenterLines,
	wordwrap.VerticalCenterBlock,
)
```

## 2. Two-Pass Constrained Sizing (`TextToSpecs`)

```go
sw := wordwrap.NewSimpleWrapper(
	[]*wordwrap.Content{wordwrap.NewContent("Auto-sized width with padding")},
	face,
)
res, err := sw.TextToSpecs(
	wordwrap.Width(wordwrap.Min(wordwrap.A4Width(96), wordwrap.Unbounded())),
	wordwrap.Height(wordwrap.Auto()),
	wordwrap.Padding(16, color.White),
)
```

## 3. Measure and Paginate in Physical Millimetres (`LayoutFlow`)

Use `FaceMeasurer(face, 25.4/dpi)` (or your own `TextMeasurer`) to lay out text and inline objects in millimetres with zero image allocation:

```go
m := wordwrap.FaceMeasurer(face, 25.4/300.0)
items := wordwrap.TokenizeFlow("First paragraph.\nSecond paragraph wraps cleanly.", m, wordwrap.LatinTokenizer)
plan := wordwrap.LayoutFlow(items, wordwrap.LayoutConfig{
	OriginX:           12.0,
	OriginY:           15.0,
	MaxWidth:          90.0,
	MaxHeight:         120.0,
	Paginate:          true,
	TrimTrailingSpace: true,
})
```
