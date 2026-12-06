package main

import (
	"fmt"

	wordwrap "github.com/arran4/golang-wordwrap"
	"github.com/arran4/golang-wordwrap/util"
)

func main() {
	const dpi = 300.0
	face, err := util.GetFace("goregular", 11, dpi)
	if err != nil {
		panic(err)
	}
	measurer := wordwrap.FaceMeasurer(face, 25.4/dpi)

	type span struct {
		Kind string
		Text string
	}

	var items []wordwrap.FlowItem[span]
	appendText := func(s string) {
		for _, tok := range wordwrap.TokenizeFlow(s, measurer, wordwrap.LatinTokenizer) {
			items = append(items, wordwrap.FlowItem[span]{
				Advance:    tok.Advance,
				Metrics:    tok.Metrics,
				Whitespace: tok.Whitespace,
				LineBreak:  tok.LineBreak,
				Payload:    span{Kind: "text", Text: tok.Payload},
			})
		}
	}

	appendText("Account Label:")
	items = append(items, wordwrap.FlowItem[span]{
		Advance: 35.0,
		Metrics: wordwrap.UnitMetrics{Ascent: 5.5, Descent: 1.5, Height: 7.0},
		Payload: span{Kind: "slot", Text: "[35mm slot]"},
	})
	appendText("\n\nInstructions: store backup words offline with legible spacing.")

	plan := wordwrap.LayoutFlow(items, wordwrap.LayoutConfig{
		OriginX:              12.0,
		OriginY:              15.0,
		MaxWidth:             75.0,
		MaxHeight:            26.0,
		LineSpacing:          1.2,
		HorizontalBlockAlign: wordwrap.HorizontalCenterBlock,
		HorizontalAlign:      wordwrap.LeftLines,
		Paginate:             true,
		TrimTrailingSpace:    true,
	})

	fmt.Printf("Pages=%d Total=%.2fmm x %.2fmm Overflow=%v\n", len(plan.Pages), plan.TotalWidth, plan.TotalHeight, plan.Overflow)
	for _, pg := range plan.Pages {
		fmt.Printf("Page %d (%d lines, %.2fmm x %.2fmm):\n", pg.Index, len(pg.Lines), pg.Width, pg.Height)
		for _, ln := range pg.Lines {
			fmt.Printf("  line %d @ (%.2f, %.2f) baseline=%.2f h=%.2f items=%d\n", ln.Index, ln.X, ln.Y, ln.BaselineY, ln.Height, len(ln.Items))
		}
	}
}
