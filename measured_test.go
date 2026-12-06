package wordwrap_test

import (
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
	// Simulate 300 DPI physical print measurement in millimetres + inline writable slot.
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
	// Add a 45mm x 8mm inline writable box with baseline 6mm from top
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
		MaxWidth:          80.0, // wraps onto 2 lines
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
	// Nonzero origin preserved
	if math.Abs(lines[0].X-15.0) > 1e-6 || math.Abs(lines[0].Y-22.5) > 1e-6 {
		t.Fatalf("line 0 origin = (%.3f, %.3f), want (15.0, 22.5)", lines[0].X, lines[0].Y)
	}
	// Inline writable box sets tallest metrics on its line and shares common BaselineY
	var foundSlot bool
	for _, l := range lines {
		for _, it := range l.Items {
			if it.Item.kind == spanWritableSlot {
				foundSlot = true
				if math.Abs(it.BaselineY-l.BaselineY) > 1e-6 {
					t.Fatalf("writable slot baseline %.3f != line baseline %.3f", it.BaselineY, l.BaselineY)
				}
				if math.Abs(it.Width-45.0) > 1e-6 {
					t.Fatalf("writable slot width = %.3f, want 45.0", it.Width)
				}
			}
		}
	}
	if !foundSlot {
		t.Fatalf("writable slot missing from layout plan")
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
			MaxHeight:         30, // ~2 lines of height 13
			Paginate:          true,
			TrimTrailingSpace: true,
		})
		if plan.Overflow {
			t.Fatalf("paginated layout should not drop content as unpaginated overflow")
		}
		if len(plan.Pages) < 2 {
			t.Fatalf("expected >= 2 pages, got %d", len(plan.Pages))
		}
		// Reconstruct all non-whitespace tokens to confirm zero clipping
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
			MaxHeight: 26, // fits 2 lines of 13px
			Paginate:  false,
		})
		if !plan.Overflow || plan.OverflowItemIndex < 0 {
			t.Fatalf("expected Overflow=true and valid OverflowItemIndex, got %+v", plan)
		}
		if len(plan.Pages) != 1 || len(plan.Pages[0].Lines) != 2 {
			t.Fatalf("expected 1 page with 2 lines, got %d pages", len(plan.Pages))
		}
	})

	t.Run("Oversized token does not stall", func(t *testing.T) {
		items := wordwrap.TokenizeFlow("Supercalifragilisticexpialidocious ok", m, wordwrap.LatinTokenizer)
		plan := wordwrap.LayoutFlow(items, wordwrap.LayoutConfig{
			MaxWidth:          50,
			TrimTrailingSpace: true,
		})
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
