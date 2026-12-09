package main

import (
	"fmt"

	wordwrap "github.com/arran4/golang-wordwrap"
	"github.com/arran4/golang-wordwrap/util"
	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

func main() {
	const dpi = 300
	face, err := util.GetFace("goregular", 11, dpi)
	if err != nil {
		panic(err)
	}
	mm := wordwrap.UnitScale(dpi / 25.4)
	pageBounds, err := mm.Rectangle(12, 15, 75, 26)
	if err != nil {
		panic(err)
	}
	toFixed := func(value float64) fixed.Int26_6 {
		result, err := mm.Fixed(value)
		if err != nil {
			panic(err)
		}
		return result
	}
	slot := wordwrap.NewMeasuredBox("", toFixed(35), font.Metrics{Ascent: toFixed(5.5), Descent: toFixed(1.5)})
	wrapper := wordwrap.NewSimpleWrapper([]*wordwrap.Content{
		wordwrap.NewContent("Form label: "),
		wordwrap.NewBoxContent(slot, wordwrap.WithID("writable slot")),
		wordwrap.NewContent("\n\nKeep entries legible and leave room for notes. Write dates in the same format throughout."),
	}, face, wordwrap.HorizontalCenterBlock)

	for index := 0; wrapper.HasNext(); index++ {
		page, err := wrapper.LayoutPage(pageBounds)
		if err != nil {
			panic(err)
		}
		if page.Stalled || page.OverflowX || page.OverflowY {
			panic("page is too small for its contents")
		}
		fmt.Printf("Page %d (%d lines)\n", index+1, len(page.Lines))
		for _, line := range page.Lines {
			fmt.Printf("  %q at (%.2f, %.2f) baseline %.2f mm\n",
				line.Line.TextValue(), mm.Value(line.Bounds.Min.X), mm.Value(line.Bounds.Min.Y), mm.Value(line.Baseline))
			for _, pos := range line.Boxes {
				if id, ok := pos.Box.(wordwrap.Identifier); ok {
					fmt.Printf("    %s, advance %.2f mm\n", id.ID(), mm.Value(pos.Advance()))
				}
			}
		}
	}
}
