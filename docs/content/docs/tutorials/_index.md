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

## 3. Measure and Paginate in Millimetres

With a face loaded at 300 DPI, use `wordwrap.UnitScale(300.0 / 25.4)` to convert the requested page into layout units. Once you have a wrapper and bounds, consume one page at a time.

```go
for wrapper.HasNext() {
	page, err := wrapper.LayoutPage(bounds)
	if err != nil {
		return err
	}
	if page.Stalled || page.OverflowX || page.OverflowY {
		return fmt.Errorf("content exceeds page bounds")
	}
	for _, line := range page.Lines {
		fmt.Printf("%q at baseline %.3f mm\n", line.Line.TextValue(), mm.Value(line.Baseline))
	}
}
```

See the [complete physical-page example](https://github.com/arran4/golang-wordwrap/blob/main/examples/measured_mm/main.go) for an inline box and a non-zero page origin.
