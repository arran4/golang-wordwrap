package wordwrap_test

import (
	"errors"
	"fmt"
	"image"
	"math"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"

	wordwrap "github.com/arran4/golang-wordwrap"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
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

func metrics(advance fixed.Int26_6, m font.Metrics) wordwrap.TextMeasureFunc {
	return func(string) (fixed.Int26_6, font.Metrics, error) { return advance, m, nil }
}

func fixedValue(t *testing.T, s wordwrap.UnitScale, value float64) fixed.Int26_6 {
	t.Helper()
	result, err := s.Fixed(value)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func pageAt(t *testing.T, w *wordwrap.SimpleWrapper, r image.Rectangle, options ...wordwrap.FitterOption) wordwrap.PageLayout {
	t.Helper()
	p, err := w.LayoutPage(r, options...)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestMeasuredPhysicalPageAndInlineObject(t *testing.T) {
	const grid wordwrap.UnitScale = 1024
	bounds, err := grid.Rectangle(10, 20, 72, 25)
	if err != nil {
		t.Fatal(err)
	}
	advance := fixedValue(t, grid, 2.335)
	ascent := fixedValue(t, grid, 3.125)
	descent := fixedValue(t, grid, 1)
	m := font.Metrics{Ascent: ascent, Descent: descent, Height: fixedValue(t, grid, 5)}
	markerWidth := fixedValue(t, grid, 45)
	marker := wordwrap.NewMeasuredBox("[slot]", markerWidth, m)
	wrapper := wordwrap.NewSimpleWrapper([]*wordwrap.Content{
		wordwrap.NewContent("田é ", wordwrap.WithTextMeasurement(func(s string) (fixed.Int26_6, font.Metrics, error) {
			return advance * fixed.Int26_6(utf8.RuneCountInString(s)), m, nil
		})),
		wordwrap.NewBoxContent(marker, wordwrap.WithID("writable")),
	}, nil, wordwrap.RightLines, wordwrap.BottomBlock)
	page := pageAt(t, wrapper, bounds)
	if page.More || page.OverflowX || page.OverflowY || page.Stalled || len(page.Lines) != 1 {
		t.Fatalf("unexpected page: %+v", page)
	}
	line := page.Lines[0]
	if got := line.Line.TextValue(); got != "田é [slot]" {
		t.Fatalf("line text: %q", got)
	}
	assertNear(t, "width in mm", grid.Value(line.Bounds.Max.X-line.Bounds.Min.X), 52.005)
	assertNear(t, "right edge in mm", grid.Value(line.Bounds.Max.X), 82)
	assertNear(t, "baseline in mm", grid.Value(line.Baseline), 43.125)
	assertNear(t, "height in mm", grid.Value(line.Bounds.Max.Y-line.Bounds.Min.Y), 5)
	assertNear(t, "descent in mm", grid.Value(line.Descent), 1)
	slot := line.Boxes[len(line.Boxes)-1]
	id, ok := slot.Box.(wordwrap.Identifier)
	if !ok || id.ID() != "writable" || slot.Bounds.Max.X-slot.Bounds.Min.X != markerWidth || slot.Baseline != line.Baseline {
		t.Fatalf("unexpected inline object: %+v", slot)
	}
	if slot.Stats.PageNumber != 0 || slot.Stats.LineNumber != 0 || slot.Stats.WordOffset != 2 {
		t.Fatalf("unexpected inline stats: %+v", slot.Stats)
	}

	// Existing raster face metrics can also be measured without a destination.
	const dpi = 300
	face := mustOpenTypeFace(t, 10, dpi)
	t.Cleanup(func() {
		if err := face.Close(); err != nil {
			t.Error(err)
		}
	})
	px := pageAt(t, wordwrap.NewSimpleWrapper([]*wordwrap.Content{wordwrap.NewContent("Ink")}, face), image.Rect(0, 0, 200, 200))
	got := px.Lines[0].Boxes[0].Bounds.Max.X
	if want := font.MeasureString(face, "Ink"); got != want {
		t.Fatalf("face advance %v, want %v", got, want)
	}
	assertNear(t, "px to mm", wordwrap.UnitScale(dpi/25.4).Value(got), float64(got)*25.4/(64*dpi))
	assertNear(t, "px to pt", wordwrap.UnitScale(dpi/72.0).Value(got), float64(got)*72/(64*dpi))
}

func TestMeasuredTokenizerAndBlankLines(t *testing.T) {
	tokenizer := wordwrap.Tokenizer(func(s []rune) (int, []rune, int) {
		switch s[0] {
		case '|':
			return 1, s[:1], wordwrap.RCRLF
		case '~':
			return 1, nil, wordwrap.RNIL
		default:
			return 1, s[:1], wordwrap.RSimpleBox
		}
	})
	content := wordwrap.NewContent("A||B~界", wordwrap.WithTokenizer(tokenizer),
		wordwrap.WithTextMeasurement(metrics(fixed.I(4), font.Metrics{Ascent: fixed.I(3), Descent: fixed.I(1), Height: fixed.I(6)})))
	w := wordwrap.NewSimpleWrapper([]*wordwrap.Content{content}, nil)
	bounds := image.Rect(0, 0, 100, 100)
	first := pageAt(t, w, bounds)
	var names []string
	for _, line := range first.Lines {
		names = append(names, line.Line.TextValue())
	}
	if !reflect.DeepEqual(names, []string{"A|", "|", "B", "界"}) ||
		first.Lines[1].Boxes[0].Advance() != 0 || first.Lines[1].Baseline != fixed.I(9) {
		t.Fatalf("unexpected tokens and blank line: %q, %+v", names, first.Lines)
	}
	if first.More || first.Stalled {
		t.Fatalf("unexpected page status: %+v", first)
	}

	measureErr := errors.New("missing glyph")
	bad := wordwrap.NewContent("bad", wordwrap.WithTextMeasurement(func(string) (fixed.Int26_6, font.Metrics, error) {
		return 0, font.Metrics{}, measureErr
	}))
	_, err := wordwrap.NewSimpleWrapper([]*wordwrap.Content{bad}, nil).LayoutPage(bounds)
	if !errors.Is(err, measureErr) || !strings.Contains(err.Error(), "line 0") || !strings.Contains(err.Error(), "pos 0") {
		t.Fatalf("expected measurement error with cursor, got %v", err)
	}

	badMode := wordwrap.NewContent("bad", wordwrap.WithTokenizer(func(s []rune) (int, []rune, int) { return 1, s[:1], 99 }))
	_, err = wordwrap.NewSimpleWrapper([]*wordwrap.Content{badMode}, nil).LayoutPage(bounds)
	if err == nil || !strings.Contains(err.Error(), "unknown rmode 99") {
		t.Fatalf("expected bad tokenizer mode error, got %v", err)
	}
}

func TestMeasuredMixedMetricsAndPageOverflow(t *testing.T) {
	tall := font.Metrics{Ascent: fixed.I(12), Descent: fixed.I(1), Height: fixed.I(13)}
	deep := font.Metrics{Ascent: fixed.I(2), Descent: fixed.I(7), Height: fixed.I(16)}
	newWrapper := func(mode wordwrap.OverflowMode) *wordwrap.SimpleWrapper {
		return wordwrap.NewSimpleWrapper([]*wordwrap.Content{
			wordwrap.NewBoxContent(wordwrap.NewMeasuredBox("A", fixed.I(8), tall)),
			wordwrap.NewBoxContent(wordwrap.NewMeasuredBox("B", fixed.I(8), deep)),
		}, nil, wordwrap.YOverflow(mode))
	}
	for _, test := range []struct {
		mode                     wordwrap.OverflowMode
		height, lines            int
		more, stalled, overflowY bool
	}{
		{wordwrap.StrictBorders, 16, 0, true, true, true},
		{wordwrap.StrictBorders, 19, 1, false, false, false},
		{wordwrap.DescentOverflow, 12, 1, false, false, true},
		{wordwrap.FullOverflowDuplicate, 11, 1, true, true, true},
	} {
		w := newWrapper(test.mode)
		p := pageAt(t, w, image.Rect(0, 0, 30, test.height))
		if p.More != test.more || p.Stalled != test.stalled || p.OverflowY != test.overflowY || len(p.Lines) != test.lines {
			t.Fatalf("mode %v height %d got layout %+v", test.mode, test.height, p)
		}
		if p.Stalled {
			retry := pageAt(t, w, image.Rect(0, 0, 30, 19))
			if retry.More || retry.Stalled || len(retry.Lines) != 1 || retry.Lines[0].Line.TextValue() != "AB" {
				t.Fatalf("retry did not preserve the pending line: %+v", retry)
			}
		}
		if len(p.Lines) > 0 {
			line := p.Lines[0]
			if line.Baseline != fixed.I(12) || line.Bounds.Max.Y != fixed.I(19) || line.Boxes[1].Bounds.Max.Y > line.Bounds.Max.Y {
				t.Fatalf("mixed line bounds: %+v", line)
			}
		}
	}
	leading := wordwrap.NewSimpleWrapper([]*wordwrap.Content{
		wordwrap.NewBoxContent(wordwrap.NewMeasuredBox("A", fixed.I(8), deep)),
	}, nil)
	line := pageAt(t, leading, image.Rect(0, 0, 30, 1), wordwrap.FitterIgnoreY{}).Lines[0]
	if line.Bounds.Max.Y != fixed.I(16) || line.Boxes[0].Bounds.Max.Y != fixed.I(9) {
		t.Fatalf("leading must extend the line box, not the content: %+v", line)
	}
	oversize := pageAt(t, newWrapper(wordwrap.StrictBorders), image.Rect(0, 0, 7, 40))
	if !oversize.OverflowX || oversize.More || len(oversize.Lines) != 2 || oversize.Lines[0].Line.TextValue() != "A" {
		t.Fatalf("oversized indivisible box: %+v", oversize)
	}
}

func TestMeasuredFillContinuationAndAlignment(t *testing.T) {
	face := basicfont.Face7x13
	marker, err := wordwrap.NewSimpleTextBox(&font.Drawer{Face: face}, ">")
	if err != nil {
		t.Fatal(err)
	}
	bounds := image.Rect(20, 30, 55, 58)
	w := wordwrap.NewSimpleWrapper([]*wordwrap.Content{wordwrap.NewContent("AA BB CC DD EE")}, face,
		wordwrap.NewPageBreakBox(marker), wordwrap.RightLines, wordwrap.RightBlock, wordwrap.BottomBlock)
	first := pageAt(t, w, bounds)
	if !first.More || len(first.Lines) != 2 || first.OverflowX || first.OverflowY {
		t.Fatalf("first page %+v", first)
	}
	last := first.Lines[1]
	if _, ok := last.Boxes[len(last.Boxes)-1].Box.(*wordwrap.PageBreakBox); !ok {
		t.Fatalf("missing continuation marker: %+v", last.Boxes)
	}
	for _, line := range first.Lines {
		if line.Bounds.Max.X != fixed.I(bounds.Max.X) {
			t.Fatalf("block and line should share right edge: %v", line.Bounds)
		}
	}
	if last.Bounds.Max.Y != fixed.I(bounds.Max.Y) {
		t.Fatalf("bottom alignment: %v", last.Bounds)
	}
	next := pageAt(t, w, bounds)
	if next.More || next.Lines[0].Boxes[0].Stats.PageNumber != 1 {
		t.Fatalf("second page %+v", next)
	}
	w.Reset()
	again := pageAt(t, w, bounds)
	if again.Lines[0].Boxes[0].Stats.WordOffset != 0 || again.Lines[0].Line.TextValue() != first.Lines[0].Line.TextValue() {
		t.Fatalf("reset page %+v", again)
	}

	fill := &wordwrap.FillLineBox{Box: wordwrap.NewMeasuredBox("B", fixed.I(4), face.Metrics()), Mode: wordwrap.FillRestOfLine}
	fw := wordwrap.NewSimpleWrapper([]*wordwrap.Content{
		wordwrap.NewContent("A"), wordwrap.NewBoxContent(fill, wordwrap.WithID("fill")), wordwrap.NewContent("C"),
	}, face)
	fitted := pageAt(t, fw, bounds)
	if len(fitted.Lines) != 2 || fitted.Lines[0].Line.TextValue() != "AB" || fitted.Lines[1].Line.TextValue() != "C" ||
		fitted.Lines[0].Boxes[1].Advance() != fixed.I(28) {
		t.Fatalf("incorrect allocated fill width or line contents: %+v", fitted)
	}
	if got := fitted.Lines[0].Boxes[1].Box.(wordwrap.Identifier).ID(); got != "fill" {
		t.Fatalf("fill identifier = %v", got)
	}
}

func TestMeasuredExactFitWithInlineImages(t *testing.T) {
	face := basicfont.Face7x13
	picture := image.NewRGBA(image.Rect(0, 0, 7, 6))
	for _, content := range []*wordwrap.Content{wordwrap.NewImageContent(picture), wordwrap.NewImageContent(picture, wordwrap.WithID("picture"))} {
		w := wordwrap.NewSimpleWrapper([]*wordwrap.Content{wordwrap.NewContent("A"), content}, face)
		p := pageAt(t, w, image.Rect(0, 0, 14, 50))
		if p.More || p.OverflowX || len(p.Lines) != 1 || len(p.Lines[0].Boxes) != 2 ||
			p.Lines[0].Boxes[1].Advance() != fixed.I(7) {
			t.Fatalf("inline image must fit the available advance: %+v", p)
		}
	}
}

func TestMeasuredRasterPositionsAgree(t *testing.T) {
	face := basicfont.Face7x13
	w := wordwrap.NewSimpleWrapper([]*wordwrap.Content{wordwrap.NewContent("AAAA\nBB")}, face,
		wordwrap.RightLines, wordwrap.RightBlock, wordwrap.BottomBlock)
	bounds := image.Rect(20, 10, 120, 70)
	p := pageAt(t, w, bounds)
	var lines []wordwrap.Line
	for _, line := range p.Lines {
		lines = append(lines, line.Line)
	}
	var calls int
	if err := w.RenderLines(image.NewRGBA(bounds), lines, bounds.Min,
		wordwrap.BoxRecorder(func(b wordwrap.Box, min, max image.Point, stats *wordwrap.BoxPositionStats) {
			pos := p.Lines[stats.LineNumber].Boxes[stats.NumberInLine]
			if b != pos.Box || min.X != pos.Bounds.Min.X.Round() || max.X != pos.Bounds.Max.X.Round() ||
				min.Y != p.Lines[stats.LineNumber].Bounds.Min.Y.Round() || stats.WordOffset != pos.Stats.WordOffset {
				t.Fatalf("raster slot %v..%v does not match measured slot %+v", min, max, pos)
			}
			calls++
		})); err != nil {
		t.Fatal(err)
	}
	if calls != 3 {
		t.Fatalf("raster recorder calls %d, want 3", calls)
	}
}

func TestUnitScaleValidation(t *testing.T) {
	for _, value := range []float64{math.NaN(), math.Inf(1), 1e100} {
		if _, err := wordwrap.UnitScale(1).Fixed(value); err == nil {
			t.Fatalf("Fixed(%g) accepted an out of range value", value)
		}
	}
	if _, err := wordwrap.UnitScale(1024).Rectangle(0, 0, 1e6, 50); err == nil {
		t.Fatal("Rectangle accepted an unrepresentable width")
	}
	if _, err := wordwrap.UnitScale(1).Rectangle(0, 0, -1, 1); err == nil {
		t.Fatal("Rectangle accepted a negative width")
	}
}

func BenchmarkMeasuredLongLine(b *testing.B) {
	for _, size := range []int{1000, 5000, 10000} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			c := wordwrap.NewContent(strings.Repeat("漢a ", size),
				wordwrap.WithTextMeasurement(metrics(fixed.I(4)+1, font.Metrics{Ascent: fixed.I(8), Descent: fixed.I(2)})))
			w := wordwrap.NewSimpleWrapper([]*wordwrap.Content{c}, nil)
			r := image.Rect(0, 0, 20*size, 40)
			b.ReportAllocs()
			for b.Loop() {
				w.Reset()
				if p, err := w.LayoutPage(r); err != nil || len(p.Lines) != 1 || len(p.Lines[0].Boxes) != size*2 {
					b.Fatalf("invalid long line: %v", err)
				}
			}
		})
	}
}
