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

	// 1. Raster wrapping onto an image.RGBA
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

	// Use the same face and wrapper to inspect positions without a destination.
	wrapper := wordwrap.NewSimpleWrapper([]*wordwrap.Content{
		wordwrap.NewContent("Measure a line without drawing."),
	}, face)
	page, err := wrapper.LayoutPage(image.Rect(0, 0, 260, 120))
	if err != nil {
		panic(err)
	}
	fmt.Printf("Laid out %d line(s), more=%v\n", len(page.Lines), page.More)
}
