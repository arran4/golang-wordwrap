package wordwrap_test

import (
	"image"
	"testing"

	wordwrap "github.com/arran4/golang-wordwrap"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

type customBox struct {
	boxOn bool
}

func (c *customBox) AdvanceRect() fixed.Int26_6                                  { return fixed.I(10) }
func (c *customBox) MetricsRect() font.Metrics                                   { return basicfont.Face7x13.Metrics() }
func (c *customBox) Whitespace() bool                                            { return false }
func (c *customBox) DrawBox(wordwrap.Image, fixed.Int26_6, *wordwrap.DrawConfig) {}
func (c *customBox) FontDrawer() *font.Drawer                                    { return &font.Drawer{Face: basicfont.Face7x13} }
func (c *customBox) Len() int                                                    { return 1 }
func (c *customBox) TextValue() string                                           { return "x" }
func (c *customBox) MinSize() (fixed.Int26_6, fixed.Int26_6)                     { return 0, 0 }
func (c *customBox) MaxSize() (fixed.Int26_6, fixed.Int26_6)                     { return 0, 0 }
func (c *customBox) TurnOnBox()                                                  { c.boxOn = true }

type customLine struct {
	boxOn bool
	hpos  wordwrap.HorizontalLinePosition
}

func (l *customLine) Size() image.Rectangle                                 { return image.Rect(0, 0, 10, 13) }
func (l *customLine) DrawLine(wordwrap.Image, ...wordwrap.DrawOption) error { return nil }
func (l *customLine) Boxes() []wordwrap.Box                                 { return nil }
func (l *customLine) TextValue() string                                     { return "" }
func (l *customLine) YValue() int                                           { return 10 }
func (l *customLine) PopSpaceFor(*wordwrap.SimpleFolder, image.Rectangle, wordwrap.Box) (int, error) {
	return 0, nil
}
func (l *customLine) SetStats(int, int, int, int) {}
func (l *customLine) TurnOnBox()                  { l.boxOn = true }
func (l *customLine) SetHorizontalLinePosition(hp wordwrap.HorizontalLinePosition) {
	l.hpos = hp
}

type customBoxer struct {
	postHooks []func(wordwrap.Box)
}

func (b *customBoxer) Next() (wordwrap.Box, int, error) { return nil, 0, nil }
func (b *customBoxer) SetFontDrawer(*font.Drawer)       {}
func (b *customBoxer) FontDrawer() *font.Drawer         { return nil }
func (b *customBoxer) Back(int)                         {}
func (b *customBoxer) HasNext() bool                    { return false }
func (b *customBoxer) Push(...wordwrap.Box)             {}
func (b *customBoxer) Pos() int                         { return 0 }
func (b *customBoxer) Unshift(...wordwrap.Box)          {}
func (b *customBoxer) Shift() wordwrap.Box              { return nil }
func (b *customBoxer) Reset()                           {}
func (b *customBoxer) AddPostBoxOption(fn func(wordwrap.Box)) {
	b.postHooks = append(b.postHooks, fn)
}

type customFolder struct {
	lineHooks    []func(wordwrap.Line)
	yOverflow    wordwrap.OverflowMode
	pageBreakBox wordwrap.Box
}

func (f *customFolder) Next(int) (wordwrap.Line, error)      { return nil, nil }
func (f *customFolder) AddLineOption(fn func(wordwrap.Line)) { f.lineHooks = append(f.lineHooks, fn) }
func (f *customFolder) SetYOverflow(m wordwrap.OverflowMode) { f.yOverflow = m }
func (f *customFolder) SetPageBreakBox(b wordwrap.Box)       { f.pageBreakBox = b }

type customWrapper struct {
	boxOpts  []wordwrap.BoxerOption
	foldOpts []wordwrap.FolderOption
	hBlock   wordwrap.HorizontalBlockPosition
	vBlock   wordwrap.VerticalBlockPosition
}

func (w *customWrapper) AddBoxConfig(bo wordwrap.BoxerOption)   { w.boxOpts = append(w.boxOpts, bo) }
func (w *customWrapper) AddFoldConfig(fo wordwrap.FolderOption) { w.foldOpts = append(w.foldOpts, fo) }
func (w *customWrapper) SetHorizontalBlockPosition(hp wordwrap.HorizontalBlockPosition) {
	w.hBlock = hp
}
func (w *customWrapper) SetVerticalBlockPosition(vp wordwrap.VerticalBlockPosition) {
	w.vBlock = vp
}

func TestExternalWrapperFolderBoxerExtensibility(t *testing.T) {
	cw := &customWrapper{}
	pbb := &customBox{}
	opts := []wordwrap.WrapperOption{
		wordwrap.BoxBox,
		wordwrap.BoxLine,
		wordwrap.YOverflow(wordwrap.DescentOverflow),
		wordwrap.HorizontalCenterLines,
		wordwrap.HorizontalCenterBlock,
		wordwrap.VerticalCenterBlock,
		wordwrap.NewPageBreakBox(pbb, wordwrap.BoxBox),
	}
	for _, opt := range opts {
		opt.ApplyWrapperConfig(cw)
	}

	if cw.hBlock != wordwrap.HorizontalCenterBlock || cw.vBlock != wordwrap.VerticalCenterBlock {
		t.Fatalf("block positions = (%v, %v), want (HorizontalCenterBlock, VerticalCenterBlock)", cw.hBlock, cw.vBlock)
	}
	if len(cw.boxOpts) != 1 {
		t.Fatalf("boxOpts len = %d, want 1", len(cw.boxOpts))
	}
	if len(cw.foldOpts) != 4 {
		t.Fatalf("foldOpts len = %d, want 4", len(cw.foldOpts))
	}

	cb := &customBoxer{}
	for _, bo := range cw.boxOpts {
		bo.ApplyBoxConfig(cb)
	}
	if len(cb.postHooks) != 1 {
		t.Fatalf("postHooks len = %d, want 1", len(cb.postHooks))
	}
	bx := &customBox{}
	cb.postHooks[0](bx)
	if !bx.boxOn {
		t.Fatalf("expected BoxBox post-hook to call TurnOnBox on custom Box")
	}

	// Direct Box application via BoxBox
	bxDirect := &customBox{}
	wordwrap.BoxBox.ApplyBoxConfig(bxDirect)
	if !bxDirect.boxOn {
		t.Fatalf("expected direct BoxBox application to call TurnOnBox")
	}

	cf := &customFolder{}
	for _, fo := range cw.foldOpts {
		fo.ApplyFoldConfig(cf)
	}
	if !pbb.boxOn {
		t.Fatalf("expected NewPageBreakBox option to enable border on custom Box")
	}
	if cf.yOverflow != wordwrap.DescentOverflow {
		t.Fatalf("yOverflow = %v, want DescentOverflow", cf.yOverflow)
	}
	if cf.pageBreakBox != pbb {
		t.Fatalf("pageBreakBox not set on custom folder")
	}
	if len(cf.lineHooks) != 2 {
		t.Fatalf("lineHooks len = %d, want 2", len(cf.lineHooks))
	}
	cl := &customLine{}
	for _, lh := range cf.lineHooks {
		lh(cl)
	}
	if !cl.boxOn {
		t.Fatalf("expected BoxLine hook to enable box on custom Line")
	}
	if cl.hpos != wordwrap.HorizontalCenterLines {
		t.Fatalf("expected HorizontalCenterLines on custom Line, got %v", cl.hpos)
	}
}

func TestSimpleBoxerPostBoxOptionWorks(t *testing.T) {
	sb := wordwrap.NewSimpleBoxer(
		[]*wordwrap.Content{wordwrap.NewContent("hello")},
		&font.Drawer{Face: basicfont.Face7x13},
		wordwrap.BoxBox,
	)
	var seen []wordwrap.Box
	sb.AddPostBoxOption(func(b wordwrap.Box) {
		seen = append(seen, b)
	})
	b, _, err := sb.Next()
	if err != nil || b == nil {
		t.Fatalf("Next() = (%v, %v), want non-nil box", b, err)
	}
	if len(seen) != 1 {
		t.Fatalf("custom AddPostBoxOption hook invoked %d times, want 1", len(seen))
	}
}

type customFitterOption struct {
	called     *bool
	setIgnoreY bool
}

func (o customFitterOption) Apply(fc *wordwrap.FitterConfig) {
	if o.called != nil {
		*o.called = true
	}
	fc.IgnoreY = o.setIgnoreY
}

type customDrawOption struct {
	called *bool
}

func (o customDrawOption) Apply(dc *wordwrap.DrawConfig) {
	if o.called != nil {
		*o.called = true
	}
	prev := dc.BoxDrawMap
	dc.BoxDrawMap = func(box wordwrap.Box, cfg *wordwrap.DrawConfig, stats *wordwrap.BoxPositionStats) wordwrap.Box {
		if prev != nil {
			box = prev(box, cfg, stats)
		}
		return box
	}
}

type customPositionedLine struct {
	customLine
	drawnAt *image.Point
}

func (l *customPositionedLine) GetHorizontalLinePosition() wordwrap.HorizontalLinePosition {
	return l.hpos
}

func (l *customPositionedLine) DrawLine(img wordwrap.Image, opts ...wordwrap.DrawOption) error {
	dc := wordwrap.NewDrawConfig(opts...)
	if dc.BoxDrawMap != nil {
		dc.BoxDrawMap(&customBox{}, dc, &wordwrap.BoxPositionStats{})
	}
	if l.drawnAt != nil {
		*l.drawnAt = img.Bounds().Min
	}
	return nil
}

type customIdentifiedBox struct {
	customBox
	id string
}

func (b *customIdentifiedBox) ID() interface{} { return b.id }

func TestCustomFitterDrawPositionerAndIdentifier(t *testing.T) {
	// Custom FitterOption invoked by TextToRect.
	fitterCalled := false
	sw := wordwrap.NewSimpleWrapper([]*wordwrap.Content{
		wordwrap.NewContent("Line1\nLine2\nLine3\nLine4"),
	}, basicfont.Face7x13)
	lines, _, err := sw.TextToRect(image.Rect(0, 0, 120, 100), customFitterOption{called: &fitterCalled, setIgnoreY: true})
	if err != nil {
		t.Fatalf("TextToRect with custom FitterOption failed: %v", err)
	}
	if !fitterCalled {
		t.Fatalf("expected custom FitterOption.Apply to be called")
	}
	if len(lines) != 4 {
		t.Fatalf("expected all 4 lines, got %d", len(lines))
	}

	// Custom HorizontalLinePositioner + custom DrawOption in RenderLines.
	var drawnAt image.Point
	var drawOptCalled bool
	ln := &customPositionedLine{
		customLine: customLine{hpos: wordwrap.RightLines},
		drawnAt:    &drawnAt,
	}
	canvas := image.NewRGBA(image.Rect(0, 0, 100, 40))
	if err := sw.RenderLines(canvas, []wordwrap.Line{ln}, image.Point{}, customDrawOption{called: &drawOptCalled}); err != nil {
		t.Fatalf("RenderLines failed: %v", err)
	}
	if !drawOptCalled {
		t.Fatalf("expected custom DrawOption.Apply to be called")
	}
	// RightLines in width 100 for 10px wide line places min X near 90.
	if drawnAt.X != 90 {
		t.Fatalf("expected custom HorizontalLinePositioner RightLines offset at X=90, got %d", drawnAt.X)
	}

	// Custom Identifier + DecorationBox / IDBox TurnOnBox propagation.
	idBox := &customIdentifiedBox{id: "btn-1"}
	wrappedID := &wordwrap.IDBox{Box: idBox}
	decorated := wordwrap.NewDecorationBox(wrappedID, fixed.Rectangle26_6{}, fixed.Rectangle26_6{}, nil, wordwrap.BgPositioningZeroed)
	wordwrap.BoxBox.ApplyBoxConfig(decorated)
	if !idBox.boxOn {
		t.Fatalf("expected TurnOnBox to propagate through DecorationBox -> IDBox -> customBox")
	}
	var ident wordwrap.Identifier = idBox
	if ident.ID() != "btn-1" {
		t.Fatalf("Identifier.ID() = %v, want btn-1", ident.ID())
	}
}
