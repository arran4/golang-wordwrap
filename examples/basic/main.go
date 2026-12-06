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

	// 2. Backend-neutral measurement in millimetres (no image allocation)
	const dpi = 300.0
	mmMeasurer := wordwrap.FaceMeasurer(face, 25.4/dpi)
	items := wordwrap.TokenizeFlow(
		"Backend-neutral layout computes physical coordinates without allocating raster buffers.",
		mmMeasurer,
		wordwrap.LatinTokenizer,
	)
	plan := wordwrap.LayoutFlow(items, wordwrap.LayoutConfig{
		OriginX:           10.0,
		OriginY:           10.0,
		MaxWidth:          70.0,
		MaxHeight:         100.0,
		Paginate:          true,
		TrimTrailingSpace: true,
	})
	fmt.Printf("Laid out %d page(s), first page %.2fmm x %.2fmm, %d line(s)\n",
		len(plan.Pages), plan.Pages[0].Width, plan.Pages[0].Height, len(plan.Pages[0].Lines))
}
