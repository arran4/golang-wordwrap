package wordwrap_test

import (
	"fmt"
	"image"
	"math"
	"testing"

	wordwrap "github.com/arran4/golang-wordwrap"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
)

func mustOpenTypeFace(t *testing.T, pt, dpi float64) font.Face {
	t.Helper()
	f, err := opentype.Parse(goregular.TTF)
	if err != nil {
		t.Fatalf("parse goregular: %v", err)
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{
		Size:    pt,
		DPI:     dpi,
		Hinting: font.HintingFull,
	})
	if err != nil {
		t.Fatalf("new face: %v", err)
	}
	return face
}

func assertNear(t *testing.T, label string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-4 {
		t.Fatalf("%s = %.4f, want %.4f", label, got, want)
	}
}

func TestLayoutToSpecsDelegation(t *testing.T) {
	face := basicfont.Face7x13
	text := "Hello generic constraint world"

	sw := wordwrap.NewSimpleWrapper([]*wordwrap.Content{wordwrap.NewContent(text)}, face)
	res1, err := sw.TextToSpecs(wordwrap.Width(wordwrap.Fixed(120)), wordwrap.Padding(8, nil))
	if err != nil {
		t.Fatalf("TextToSpecs failed: %v", err)
	}

	sw2 := wordwrap.NewSimpleWrapper([]*wordwrap.Content{wordwrap.NewContent(text)}, face)
	res2, err := wordwrap.LayoutToSpecs(sw2, wordwrap.Width(wordwrap.Fixed(120)), wordwrap.Padding(8, nil))
	if err != nil {
		t.Fatalf("LayoutToSpecs failed: %v", err)
	}

	if res1.PageSize != res2.PageSize || res1.ContentStart != res2.ContentStart || len(res1.Lines) != len(res2.Lines) {
		t.Fatalf("delegation mismatch: %+v vs %+v", res1, res2)
	}

	if _, err := wordwrap.LayoutToSpecs(nil); err == nil {
		t.Fatalf("expected error for nil SpecLayoutWrapper")
	}
}

func TestLayoutFlow_PhysicalMMAndInlineObjects(t *testing.T) {
	const dpi = 300.0
	const mmScale = 25.4 / dpi
	face := mustOpenTypeFace(t, 11, dpi)
	m := wordwrap.FaceMeasurer(face, mmScale)

	type spanKind int
	const (
		spanText spanKind = iota
		spanWritableSlot
	)
	type printableSpan struct {
		kind spanKind
		text string
	}

	var items []wordwrap.FlowItem[printableSpan]
	for _, tok := range wordwrap.TokenizeFlow("Service name:", m, wordwrap.LatinTokenizer) {
		items = append(items, wordwrap.FlowItem[printableSpan]{
			Advance:    tok.Advance,
			Metrics:    tok.Metrics,
			Whitespace: tok.Whitespace,
			LineBreak:  tok.LineBreak,
			Payload:    printableSpan{kind: spanText, text: tok.Payload},
		})
	}
	items = append(items, wordwrap.FlowItem[printableSpan]{
		Advance: 45.0,
		Metrics: wordwrap.UnitMetrics{Ascent: 6.0, Descent: 2.0, Height: 8.0},
		Payload: printableSpan{kind: spanWritableSlot, text: "[writable]"},
	})
	for _, tok := range wordwrap.TokenizeFlow("with notes.", m, wordwrap.LatinTokenizer) {
		items = append(items, wordwrap.FlowItem[printableSpan]{
			Advance:    tok.Advance,
			Metrics:    tok.Metrics,
			Whitespace: tok.Whitespace,
			LineBreak:  tok.LineBreak,
			Payload:    printableSpan{kind: spanText, text: tok.Payload},
		})
	}

	plan := wordwrap.LayoutFlow(items, wordwrap.LayoutConfig{
		OriginX:           15.0,
		OriginY:           22.5,
		MaxWidth:          80.0,
		MaxHeight:         60.0,
		LineSpacing:       1.5,
		TrimTrailingSpace: true,
	})

	if plan.Overflow {
		t.Fatalf("unexpected overflow: %+v", plan)
	}
	if len(plan.Pages) != 1 {
		t.Fatalf("pages = %d, want 1", len(plan.Pages))
	}
	lines := plan.Pages[0].Lines
	if len(lines) < 2 {
		t.Fatalf("expected wrapping across >= 2 lines, got %d", len(lines))
	}
	assertNear(t, "line 0 X", lines[0].X, 15.0)
	assertNear(t, "line 0 Y", lines[0].Y, 22.5)

	var foundSlot bool
	for _, l := range lines {
		for _, it := range l.Items {
			if it.Item.kind == spanWritableSlot {
				foundSlot = true
				assertNear(t, "writable slot baseline", it.BaselineY, l.BaselineY)
				assertNear(t, "writable slot width", it.Width, 45.0)
			}
		}
	}
	if !foundSlot {
		t.Fatalf("writable slot missing from layout plan")
	}
}

func TestLayoutFlow_ExplicitBlankLinesPreserved(t *testing.T) {
	m := wordwrap.TextMeasurerFunc(func(s string) (float64, wordwrap.UnitMetrics) {
		return float64(len([]rune(s))) * 5.0, wordwrap.UnitMetrics{Ascent: 10, Descent: 3, Height: 14}
	})

	for _, trim := range []bool{false, true} {
		items := wordwrap.TokenizeFlow("alpha\n\nbeta", m, wordwrap.LatinTokenizer)
		plan := wordwrap.LayoutFlow(items, wordwrap.LayoutConfig{
			MaxWidth:          100,
			LineSpacing:       2,
			TrimTrailingSpace: trim,
		})
		if len(plan.Pages) != 1 || len(plan.Pages[0].Lines) != 3 {
			t.Fatalf("trim=%v: lines = %d, want 3", trim, len(plan.Pages[0].Lines))
		}
		lines := plan.Pages[0].Lines
		if lines[1].Height <= 0 {
			t.Fatalf("trim=%v: middle blank line height = %.2f, want > 0", trim, lines[1].Height)
		}
		assertNear(t, "blank line height", lines[1].Height, 14)
		assertNear(t, "beta Y advances past blank line", lines[2].Y, 14+2+14+2)

		wsOnly := wordwrap.TokenizeFlow("   \nnext", m, wordwrap.LatinTokenizer)
		wsPlan := wordwrap.LayoutFlow(wsOnly, wordwrap.LayoutConfig{
			MaxWidth:          100,
			TrimTrailingSpace: trim,
		})
		if len(wsPlan.Pages) != 1 || len(wsPlan.Pages[0].Lines) != 2 {
			t.Fatalf("trim=%v whitespace+newline: lines = %d, want 2", trim, len(wsPlan.Pages[0].Lines))
		}
		assertNear(t, "whitespace+newline blank line height", wsPlan.Pages[0].Lines[0].Height, 14)
		assertNear(t, "next line Y", wsPlan.Pages[0].Lines[1].Y, 14)
	}
}

func TestLayoutFlow_MixedItemMetricsAscentPlusDescent(t *testing.T) {
	items := []wordwrap.FlowItem[string]{
		{
			Advance: 20,
			Metrics: wordwrap.UnitMetrics{Ascent: 18, Descent: 0, Height: 18},
			Payload: "tall-ascender",
		},
		{
			Advance: 20,
			Metrics: wordwrap.UnitMetrics{Ascent: 6, Descent: 10, Height: 16},
			Payload: "deep-descender",
		},
		{LineBreak: true, Metrics: wordwrap.UnitMetrics{Ascent: 10, Descent: 3, Height: 14}, Payload: "\n"},
		{
			Advance: 20,
			Metrics: wordwrap.UnitMetrics{Ascent: 10, Descent: 3, Height: 14},
			Payload: "next-line",
		},
	}

	plan := wordwrap.LayoutFlow(items, wordwrap.LayoutConfig{MaxWidth: 100})
	lines := plan.Pages[0].Lines
	if len(lines) != 2 {
		t.Fatalf("lines = %d, want 2", len(lines))
	}
	assertNear(t, "line 0 Ascent", lines[0].Ascent, 18)
	assertNear(t, "line 0 Descent", lines[0].Descent, 10)
	assertNear(t, "line 0 Height covers max(Ascent)+max(Descent)", lines[0].Height, 28)
	assertNear(t, "line 0 BaselineY", lines[0].BaselineY, 18)
	assertNear(t, "line 1 Y avoids deep-descender overlap", lines[1].Y, 28)
}

func TestLayoutFlow_OversizedWidthAndPostBreakOverflow(t *testing.T) {
	items := []wordwrap.FlowItem[string]{
		{Advance: 10, Metrics: wordwrap.UnitMetrics{Ascent: 8, Descent: 2, Height: 10}, Payload: "fit"},
		{Advance: 75, Metrics: wordwrap.UnitMetrics{Ascent: 8, Descent: 2, Height: 10}, Payload: "too-wide"},
	}
	wPlan := wordwrap.LayoutFlow(items, wordwrap.LayoutConfig{MaxWidth: 50})
	if !wPlan.Overflow || wPlan.OverflowItemIndex != 1 {
		t.Fatalf("horizontal overflow = (%v, %d), want (true, 1)", wPlan.Overflow, wPlan.OverflowItemIndex)
	}
	if len(wPlan.Pages[0].Lines) != 2 {
		t.Fatalf("expected 2 lines with forward progress, got %d", len(wPlan.Pages[0].Lines))
	}

	// Oversized line appearing AFTER a page break must still report overflow on the new page.
	vItems := []wordwrap.FlowItem[string]{
		{Advance: 10, Metrics: wordwrap.UnitMetrics{Ascent: 10, Descent: 2, Height: 12}, Payload: "p0"},
		{LineBreak: true, Metrics: wordwrap.UnitMetrics{Ascent: 10, Descent: 2, Height: 12}, Payload: "\n"},
		{Advance: 10, Metrics: wordwrap.UnitMetrics{Ascent: 10, Descent: 2, Height: 12}, Payload: "p0-b"},
		{LineBreak: true, Metrics: wordwrap.UnitMetrics{Ascent: 10, Descent: 2, Height: 12}, Payload: "\n"},
		{Advance: 10, Metrics: wordwrap.UnitMetrics{Ascent: 24, Descent: 6, Height: 30}, Payload: "too-tall-after-break"},
	}
	vPlan := wordwrap.LayoutFlow(vItems, wordwrap.LayoutConfig{
		MaxWidth:  100,
		MaxHeight: 25,
		Paginate:  true,
	})
	if len(vPlan.Pages) != 2 {
		t.Fatalf("pages = %d, want 2", len(vPlan.Pages))
	}
	if !vPlan.Overflow || vPlan.OverflowItemIndex != 4 {
		t.Fatalf("post-break vertical overflow = (%v, %d), want (true, 4)", vPlan.Overflow, vPlan.OverflowItemIndex)
	}
}

func TestLayoutFlow_HorizontalBlockAndLineAlignmentMatrix(t *testing.T) {
	items := []wordwrap.FlowItem[string]{
		{Advance: 40, Metrics: wordwrap.UnitMetrics{Ascent: 8, Descent: 2, Height: 10}, Payload: "wide-40"},
		{LineBreak: true, Metrics: wordwrap.UnitMetrics{Ascent: 8, Descent: 2, Height: 10}, Payload: "\n"},
		{Advance: 10, Metrics: wordwrap.UnitMetrics{Ascent: 8, Descent: 2, Height: 10}, Payload: "short-10"},
	}

	cases := []struct {
		name       string
		block      wordwrap.HorizontalBlockPosition
		line       wordwrap.HorizontalLinePosition
		wantWideX  float64
		wantShortX float64
	}{
		{"LeftBlock+LeftLines", wordwrap.LeftBLock, wordwrap.LeftLines, 10 + 0, 10 + 0},
		{"LeftBlock+CenterLines", wordwrap.LeftBLock, wordwrap.HorizontalCenterLines, 10 + 30, 10 + 45},
		{"LeftBlock+RightLines", wordwrap.LeftBLock, wordwrap.RightLines, 10 + 60, 10 + 90},
		{"CenterBlock+LeftLines", wordwrap.HorizontalCenterBlock, wordwrap.LeftLines, 10 + 30, 10 + 30},
		{"CenterBlock+CenterLines", wordwrap.HorizontalCenterBlock, wordwrap.HorizontalCenterLines, 10 + 30, 10 + 45},
		{"CenterBlock+RightLines", wordwrap.HorizontalCenterBlock, wordwrap.RightLines, 10 + 30, 10 + 60},
		{"RightBlock+LeftLines", wordwrap.RightBlock, wordwrap.LeftLines, 10 + 60, 10 + 60},
		{"RightBlock+CenterLines", wordwrap.RightBlock, wordwrap.HorizontalCenterLines, 10 + 60, 10 + 75},
		{"RightBlock+RightLines", wordwrap.RightBlock, wordwrap.RightLines, 10 + 60, 10 + 90},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			plan := wordwrap.LayoutFlow(items, wordwrap.LayoutConfig{
				OriginX:              10,
				OriginY:              5,
				MaxWidth:             100,
				HorizontalBlockAlign: tc.block,
				HorizontalAlign:      tc.line,
			})
			lines := plan.Pages[0].Lines
			assertNear(t, "wide line X", lines[0].X, tc.wantWideX)
			assertNear(t, "short line X", lines[1].X, tc.wantShortX)
			assertNear(t, "line 0 Y preserves OriginY", lines[0].Y, 5)
		})
	}
}

func TestLayoutFlow_FullOverflowDuplicateContract(t *testing.T) {
	items := []wordwrap.FlowItem[string]{
		{Advance: 10, Metrics: wordwrap.UnitMetrics{Ascent: 8, Descent: 2, Height: 10}, Payload: "L0"},
		{LineBreak: true, Metrics: wordwrap.UnitMetrics{Ascent: 8, Descent: 2, Height: 10}, Payload: "\n"},
		{Advance: 10, Metrics: wordwrap.UnitMetrics{Ascent: 8, Descent: 2, Height: 10}, Payload: "L1"},
		{LineBreak: true, Metrics: wordwrap.UnitMetrics{Ascent: 8, Descent: 2, Height: 10}, Payload: "\n"},
		{Advance: 10, Metrics: wordwrap.UnitMetrics{Ascent: 8, Descent: 2, Height: 10}, Payload: "L2"},
	}

	unpaginated := wordwrap.LayoutFlow(items, wordwrap.LayoutConfig{
		MaxWidth:  100,
		MaxHeight: 15, // fits L0 (10), overflows at L1
		Overflow:  wordwrap.FullOverflowDuplicate,
		Paginate:  false,
	})
	if !unpaginated.Overflow || unpaginated.OverflowItemIndex != 2 {
		t.Fatalf("unpaginated FullOverflowDuplicate = (%v, %d), want (true, 2)", unpaginated.Overflow, unpaginated.OverflowItemIndex)
	}
	if len(unpaginated.Pages) != 1 || len(unpaginated.Pages[0].Lines) != 2 {
		t.Fatalf("unpaginated expected 1 page with 2 lines (including L1), got %+v", unpaginated.Pages)
	}

	paginated := wordwrap.LayoutFlow(items, wordwrap.LayoutConfig{
		MaxWidth:  100,
		MaxHeight: 15,
		Overflow:  wordwrap.FullOverflowDuplicate,
		Paginate:  true,
	})
	if paginated.Overflow {
		t.Fatalf("unexpected overflow on normal paginated lines: %+v", paginated)
	}
	if len(paginated.Pages) < 2 {
		t.Fatalf("expected >= 2 pages, got %d", len(paginated.Pages))
	}
	p0Last := paginated.Pages[0].Lines[len(paginated.Pages[0].Lines)-1].Items[0].Item
	p1First := paginated.Pages[1].Lines[0].Items[0].Item
	if p0Last != "L1" || p1First != "L1" {
		t.Fatalf("expected boundary line L1 duplicated across page break, got p0Last=%q p1First=%q", p0Last, p1First)
	}
}

func TestLayoutFlow_SanitizationAndDegenerateConstraints(t *testing.T) {
	badItems := []wordwrap.FlowItem[string]{
		{
			Advance: math.NaN(),
			Metrics: wordwrap.UnitMetrics{Ascent: -5, Descent: math.Inf(1), Height: math.Inf(-1)},
			Payload: "bad",
		},
		{
			Advance: -12,
			Metrics: wordwrap.UnitMetrics{Ascent: 10, Descent: 4, Height: 0},
			Payload: "neg-adv",
		},
	}
	// With Paginate=false and tiny MaxHeight=0.001 under StrictBorders, overflowing line triggers Overflow with 0 pages placed.
	strictPlan := wordwrap.LayoutFlow(badItems, wordwrap.LayoutConfig{
		OriginX:     math.NaN(),
		OriginY:     math.Inf(-1),
		MaxWidth:    0.001,
		MaxHeight:   0.001,
		LineSpacing: -10,
	})
	if !strictPlan.Overflow || strictPlan.OverflowItemIndex != 0 || len(strictPlan.Pages) != 0 {
		t.Fatalf("expected StrictBorders tiny MaxHeight overflow with 0 pages, got %+v", strictPlan)
	}

	// With Paginate=true, sanitized line is placed without NaN/Inf leakage and reports Overflow.
	plan := wordwrap.LayoutFlow(badItems, wordwrap.LayoutConfig{
		OriginX:     math.NaN(),
		OriginY:     math.Inf(-1),
		MaxWidth:    0.001,
		MaxHeight:   0.001,
		LineSpacing: -10,
		Paginate:    true,
	})
	if !plan.Overflow || len(plan.Pages) != 1 || len(plan.Pages[0].Lines) != 1 {
		t.Fatalf("expected valid deterministic plan for sanitized inputs, got %+v", plan)
	}
	l := plan.Pages[0].Lines[0]
	if math.IsNaN(l.X) || math.IsNaN(l.Y) || math.IsNaN(l.Height) || math.IsInf(l.Height, 0) {
		t.Fatalf("non-finite coordinates leaked: %+v", l)
	}
	assertNear(t, "sanitized line height uses Ascent+Descent", l.Height, 14)

	tinyItem := []wordwrap.FlowItem[string]{
		{Advance: 10, Metrics: wordwrap.UnitMetrics{Ascent: 8, Descent: 2, Height: 10}, Payload: "x"},
	}
	tinyPlan := wordwrap.LayoutFlow(tinyItem, wordwrap.LayoutConfig{
		MaxWidth:  0.001,
		MaxHeight: 0.001,
		Paginate:  true,
	})
	if !tinyPlan.Overflow || tinyPlan.OverflowItemIndex != 0 {
		t.Fatalf("tiny 0.001 constraint must report overflow on index 0, got %+v", tinyPlan)
	}
}

func TestLayoutFlow_PaginationUnicodeAndParity(t *testing.T) {
	face := basicfont.Face7x13
	m := wordwrap.FaceMeasurer(face, 1.0)

	t.Run("Multi-page pagination without clipping", func(t *testing.T) {
		text := "Line one wraps nicely across multiple narrow lines.\nParagraph two has UTF-8: café 日本語 🚀 and stays deterministic."
		items := wordwrap.TokenizeFlow(text, m, wordwrap.LatinTokenizer)
		plan := wordwrap.LayoutFlow(items, wordwrap.LayoutConfig{
			MaxWidth:          120,
			MaxHeight:         30,
			Paginate:          true,
			TrimTrailingSpace: true,
		})
		if plan.Overflow {
			t.Fatalf("paginated layout should not drop content as unpaginated overflow")
		}
		if len(plan.Pages) < 2 {
			t.Fatalf("expected >= 2 pages, got %d", len(plan.Pages))
		}
		var count int
		for _, p := range plan.Pages {
			for _, l := range p.Lines {
				for _, it := range l.Items {
					if !it.Whitespace {
						count++
					}
				}
			}
		}
		var expected int
		for _, it := range items {
			if !it.Whitespace && !it.LineBreak {
				expected++
			}
		}
		if count != expected {
			t.Fatalf("placed non-whitespace tokens = %d, want %d", count, expected)
		}
	})

	t.Run("Unpaginated overflow reports exact item index", func(t *testing.T) {
		items := wordwrap.TokenizeFlow("One\nTwo\nThree\nFour", m, wordwrap.LatinTokenizer)
		plan := wordwrap.LayoutFlow(items, wordwrap.LayoutConfig{
			MaxWidth:  200,
			MaxHeight: 26,
			Paginate:  false,
		})
		if !plan.Overflow || plan.OverflowItemIndex < 0 {
			t.Fatalf("expected Overflow=true and valid OverflowItemIndex, got %+v", plan)
		}
		if len(plan.Pages) != 1 || len(plan.Pages[0].Lines) != 2 {
			t.Fatalf("expected 1 page with 2 lines, got %d pages", len(plan.Pages))
		}
	})

	t.Run("Oversized token reports overflow without stalling", func(t *testing.T) {
		items := wordwrap.TokenizeFlow("Supercalifragilisticexpialidocious ok", m, wordwrap.LatinTokenizer)
		plan := wordwrap.LayoutFlow(items, wordwrap.LayoutConfig{
			MaxWidth:          50,
			TrimTrailingSpace: true,
		})
		if !plan.Overflow || plan.OverflowItemIndex != 0 {
			t.Fatalf("expected Overflow=true at index 0 for oversized token, got %+v", plan)
		}
		if len(plan.Pages) != 1 || len(plan.Pages[0].Lines) != 2 {
			t.Fatalf("expected 2 lines for oversized token + following word, got %d lines", len(plan.Pages[0].Lines))
		}
	})

	t.Run("Parity with SimpleWrapper BoxesToFlowItems", func(t *testing.T) {
		text := "Alpha beta gamma delta"
		sw := wordwrap.NewSimpleWrapper([]*wordwrap.Content{wordwrap.NewContent(text)}, face)
		lines, _, err := sw.TextToRect(image.Rect(0, 0, 80, 200))
		if err != nil {
			t.Fatalf("TextToRect failed: %v", err)
		}
		var boxes []wordwrap.Box
		for _, l := range lines {
			boxes = append(boxes, l.Boxes()...)
		}
		items := wordwrap.BoxesToFlowItems(boxes, 1.0)
		plan := wordwrap.LayoutFlow(items, wordwrap.LayoutConfig{MaxWidth: 80})
		if len(plan.Pages) != 1 || len(plan.Pages[0].Lines) != len(lines) {
			t.Fatalf("line count mismatch: LayoutFlow=%d vs TextToRect=%d", len(plan.Pages[0].Lines), len(lines))
		}
	})
}

func makeBenchmarkFlowItems(n int, withTrailingSpaces int) []wordwrap.FlowItem[string] {
	tall := wordwrap.UnitMetrics{Ascent: 18, Descent: 2, Height: 20}
	deep := wordwrap.UnitMetrics{Ascent: 6, Descent: 12, Height: 18}
	items := make([]wordwrap.FlowItem[string], 0, n+withTrailingSpaces)
	for i := 0; i < n; i++ {
		if i%2 == 1 {
			items = append(items, wordwrap.FlowItem[string]{
				Advance:    4,
				Metrics:    tall,
				Whitespace: true,
				Payload:    " ",
			})
			continue
		}
		m := tall
		if i%4 == 0 {
			m = deep
		}
		items = append(items, wordwrap.FlowItem[string]{
			Advance: 10,
			Metrics: m,
			Payload: "word",
		})
	}
	for i := 0; i < withTrailingSpaces; i++ {
		items = append(items, wordwrap.FlowItem[string]{
			Advance:    4,
			Metrics:    tall,
			Whitespace: true,
			Payload:    " ",
		})
	}
	return items
}

func TestLayoutFlow_IncrementalLongLineMetrics(t *testing.T) {
	items := makeBenchmarkFlowItems(2000, 3)

	unbounded := wordwrap.LayoutFlow(items, wordwrap.LayoutConfig{
		MaxWidth:          0,
		TrimTrailingSpace: false,
	})
	if len(unbounded.Pages) != 1 || len(unbounded.Pages[0].Lines) != 1 {
		t.Fatalf("expected 1 unbounded line, got %+v", unbounded.Pages)
	}
	line := unbounded.Pages[0].Lines[0]
	// 1000 words * 10 + 1000 spaces * 4 + 3 trailing spaces * 4 = 14012
	assertNear(t, "unbounded long line width", line.Width, 14012)
	assertNear(t, "unbounded mixed ascent", line.Ascent, 18)
	assertNear(t, "unbounded mixed descent", line.Descent, 12)
	assertNear(t, "unbounded mixed height (maxAscent+maxDescent)", line.Height, 30)
	if len(line.Items) != 2003 {
		t.Fatalf("expected 2003 items without trimming, got %d", len(line.Items))
	}

	trimmed := wordwrap.LayoutFlow(items, wordwrap.LayoutConfig{
		MaxWidth:          0,
		TrimTrailingSpace: true,
	})
	if len(trimmed.Pages) != 1 || len(trimmed.Pages[0].Lines) != 1 {
		t.Fatalf("expected 1 trimmed line, got %+v", trimmed.Pages)
	}
	tline := trimmed.Pages[0].Lines[0]
	// Last item of 2000 (index 1999) is also a space (i%2==1), plus 3 trailing spaces => 4 spaces trimmed (16px)
	assertNear(t, "trimmed long line width", tline.Width, 13996)
	assertNear(t, "trimmed mixed ascent", tline.Ascent, 18)
	assertNear(t, "trimmed mixed descent", tline.Descent, 12)
	assertNear(t, "trimmed mixed height", tline.Height, 30)
	if len(tline.Items) != 1999 {
		t.Fatalf("expected 1999 items after trimming trailing whitespace, got %d", len(tline.Items))
	}
}

func BenchmarkLayoutFlow_LongLine(b *testing.B) {
	sizes := []int{100, 1000, 5000}
	for _, n := range sizes {
		b.Run(fmt.Sprintf("UnboundedWidth/N=%d", n), func(b *testing.B) {
			items := makeBenchmarkFlowItems(n, 0)
			cfg := wordwrap.LayoutConfig{MaxWidth: 0, TrimTrailingSpace: false}
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				plan := wordwrap.LayoutFlow(items, cfg)
				if len(plan.Pages) == 0 {
					b.Fatal("empty plan")
				}
			}
		})
		b.Run(fmt.Sprintf("UnboundedWidth_TrimTrailing/N=%d", n), func(b *testing.B) {
			items := makeBenchmarkFlowItems(n, 4)
			cfg := wordwrap.LayoutConfig{MaxWidth: 0, TrimTrailingSpace: true}
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				plan := wordwrap.LayoutFlow(items, cfg)
				if len(plan.Pages) == 0 {
					b.Fatal("empty plan")
				}
			}
		})
		b.Run(fmt.Sprintf("BoundedLongLines/N=%d", n), func(b *testing.B) {
			items := makeBenchmarkFlowItems(n, 0)
			cfg := wordwrap.LayoutConfig{MaxWidth: 2000, TrimTrailingSpace: true}
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				plan := wordwrap.LayoutFlow(items, cfg)
				if len(plan.Pages) == 0 {
					b.Fatal("empty plan")
				}
			}
		})
	}
}
