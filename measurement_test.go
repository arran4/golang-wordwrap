package wordwrap_test

import (
	"errors"
	"fmt"
	"image"
	"image/color"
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

type externalSpecOption struct {
	width int
	bg    color.Color
}

func (o externalSpecOption) ApplySpec(c *wordwrap.SpecConfig) {
	c.WidthFn = wordwrap.Fixed(o.width)
	c.PageBackground = o.bg
}

type externalSpecLine struct {
	rect image.Rectangle
}

func (l *externalSpecLine) Size() image.Rectangle                                 { return l.rect }
func (l *externalSpecLine) DrawLine(wordwrap.Image, ...wordwrap.DrawOption) error { return nil }
func (l *externalSpecLine) Boxes() []wordwrap.Box                                 { return nil }
func (l *externalSpecLine) TextValue() string                                     { return "line" }
func (l *externalSpecLine) YValue() int                                           { return l.rect.Dy() }
func (l *externalSpecLine) PopSpaceFor(*wordwrap.SimpleFolder, image.Rectangle, wordwrap.Box) (int, error) {
	return 0, nil
}
func (l *externalSpecLine) SetStats(int, int, int, int) {}

type externalSpecWrapper struct {
	resets int
	rects  []image.Rectangle
}

func (w *externalSpecWrapper) Reset() { w.resets++ }
func (w *externalSpecWrapper) TextToRect(r image.Rectangle, _ ...wordwrap.FitterOption) ([]wordwrap.Line, image.Point, error) {
	w.rects = append(w.rects, r)
	if r.Dx() < 150 {
		// Force wrap into 3 lines totaling height 45
		return []wordwrap.Line{
			&externalSpecLine{rect: image.Rect(0, 0, r.Dx(), 15)},
			&externalSpecLine{rect: image.Rect(0, 15, r.Dx(), 30)},
			&externalSpecLine{rect: image.Rect(0, 30, r.Dx(), 45)},
		}, image.Pt(r.Dx(), 45), nil
	}
	return []wordwrap.Line{
		&externalSpecLine{rect: image.Rect(0, 0, 220, 15)},
	}, image.Pt(220, 15), nil
}

func TestExternalSpecLayoutWrapper(t *testing.T) {
	w := &externalSpecWrapper{}
	bg := color.RGBA{240, 240, 245, 255}
	res, err := wordwrap.LayoutToSpecs(
		w,
		externalSpecOption{width: 120, bg: bg},
		wordwrap.Padding(10, nil),
		wordwrap.Height(wordwrap.Fixed(40)),
	)
	if err != nil {
		t.Fatalf("LayoutToSpecs failed: %v", err)
	}
	if w.resets != 3 {
		t.Fatalf("expected 3 resets across measure/width/clipped-height passes, got %d", w.resets)
	}
	if res.PageSize != image.Pt(120, 40) {
		t.Fatalf("PageSize = %v, want (120, 40)", res.PageSize)
	}
	if res.ContentStart != image.Pt(10, 10) {
		t.Fatalf("ContentStart = %v, want (10, 10)", res.ContentStart)
	}
	if res.PageBackground != bg {
		t.Fatalf("PageBackground mismatch: got %v", res.PageBackground)
	}
}

func TestMeasuredMultilingualWrapAndWhitespace(t *testing.T) {
	const mm wordwrap.UnitScale = 1024
	const sentence = "日本語の文字列を測定して折り返します。"
	bounds, err := mm.Rectangle(5, 6, 20, 80)
	if err != nil {
		t.Fatal(err)
	}
	m := font.Metrics{Ascent: fixedValue(t, mm, 2.8), Descent: fixedValue(t, mm, 0.7), Height: fixedValue(t, mm, 3.8)}
	c := wordwrap.NewContent(sentence,
		wordwrap.WithTokenizer(func(s []rune) (int, []rune, int) { return 1, s[:1], wordwrap.RSimpleBox }),
		wordwrap.WithTextMeasurement(metrics(fixedValue(t, mm, 3.2), m)))
	p := pageAt(t, wordwrap.NewSimpleWrapper([]*wordwrap.Content{c}, nil), bounds)
	if p.More || p.OverflowX || p.OverflowY || len(p.Lines) < 3 {
		t.Fatalf("expected at least three fully fitted Japanese lines: %+v", p)
	}
	var rebuilt strings.Builder
	for _, line := range p.Lines {
		if width := mm.Value(line.Bounds.Max.X - line.Bounds.Min.X); width > 20 {
			t.Fatalf("line is too wide: %g mm", width)
		}
		for _, box := range line.Boxes {
			if utf8.RuneCountInString(box.Box.TextValue()) != 1 {
				t.Fatalf("expected one rune per box: %q", box.Box.TextValue())
			}
			rebuilt.WriteString(box.Box.TextValue())
		}
	}
	if rebuilt.String() != sentence {
		t.Fatalf("rebuilt text %q, want %q", rebuilt.String(), sentence)
	}

	spaceMetrics := font.Metrics{Ascent: fixed.I(9), Descent: fixed.I(3)}
	code := wordwrap.NewContent("\t  first  \n    next",
		wordwrap.WithTokenizer(func(s []rune) (int, []rune, int) {
			if s[0] == '\n' {
				return 1, s[:1], wordwrap.RCRLF
			}
			return 1, s[:1], wordwrap.RSimpleBox
		}),
		wordwrap.WithTextMeasurement(func(s string) (fixed.Int26_6, font.Metrics, error) {
			if s == "\t" {
				return fixed.I(16), spaceMetrics, nil
			}
			return fixed.I(6), spaceMetrics, nil
		}))
	p = pageAt(t, wordwrap.NewSimpleWrapper([]*wordwrap.Content{code}, nil), image.Rect(0, 0, 100, 30))
	if len(p.Lines) != 2 || p.Lines[0].Line.TextValue() != "\t  first  \n" ||
		p.Lines[1].Boxes[4].Bounds.Min.X != fixed.I(24) {
		t.Fatalf("preformatted indentation or trailing whitespace changed: %+v", p)
	}
}

func TestMeasuredDuplicatesOnlyTheBoundaryLine(t *testing.T) {
	bounds := image.Rect(0, 0, 100, 18)
	w := wordwrap.NewSimpleWrapper([]*wordwrap.Content{wordwrap.NewContent("first\nsecond\nthird")},
		basicfont.Face7x13, wordwrap.YOverflow(wordwrap.FullOverflowDuplicate))
	first := pageAt(t, w, bounds)
	if first.Stalled || !first.More || !first.OverflowY || len(first.Lines) != 2 ||
		first.Lines[1].Line.TextValue() != "second\n" {
		t.Fatalf("unexpected first page: %+v", first)
	}
	second := pageAt(t, w, bounds)
	if second.Stalled || !second.More || len(second.Lines) != 2 ||
		second.Lines[0].Line.TextValue() != "second\n" || second.Lines[1].Line.TextValue() != "third" {
		t.Fatalf("unexpected duplicated boundary: %+v", second)
	}
	third := pageAt(t, w, bounds)
	if third.More || third.Stalled || third.OverflowY || len(third.Lines) != 1 ||
		third.Lines[0].Line.TextValue() != "third" {
		t.Fatalf("unexpected final page: %+v", third)
	}
}
