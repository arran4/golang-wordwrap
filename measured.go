package wordwrap

import (
	"math"

	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

// UnitMetrics describes vertical typography metrics in caller-defined layout units
// (for example pixels, millimetres, or points). Non-finite or negative fields are
// treated as zero during layout.
type UnitMetrics struct {
	Ascent  float64
	Descent float64
	Height  float64
}

func sanitizeNonNeg(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 {
		return 0
	}
	return v
}

func sanitizeCoord(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return v
}

func sanitizeMetrics(m UnitMetrics) UnitMetrics {
	return UnitMetrics{
		Ascent:  sanitizeNonNeg(m.Ascent),
		Descent: sanitizeNonNeg(m.Descent),
		Height:  sanitizeNonNeg(m.Height),
	}
}

// EffectiveHeight returns the vertical line height needed for m, guaranteeing at least
// Ascent + Descent (while preserving larger explicit line heights / leading).
// Non-finite or negative values are clamped to 0.
func (m UnitMetrics) EffectiveHeight() float64 {
	sm := sanitizeMetrics(m)
	if span := sm.Ascent + sm.Descent; span > sm.Height {
		return span
	}
	return sm.Height
}

// FlowItem represents a single indivisible measurable item (word, whitespace run,
// explicit line break, or inline object) passed to LayoutFlow.
type FlowItem[T any] struct {
	Advance    float64
	Metrics    UnitMetrics
	Whitespace bool
	LineBreak  bool
	Payload    T
}

// TextMeasurer measures strings in caller-defined layout units without requiring
// a raster surface or *font.Drawer.
type TextMeasurer interface {
	Measure(text string) (advance float64, metrics UnitMetrics)
}

// TextMeasurerFunc adapts a plain function to TextMeasurer.
type TextMeasurerFunc func(text string) (advance float64, metrics UnitMetrics)

// Measure delegates to f(text).
func (f TextMeasurerFunc) Measure(text string) (float64, UnitMetrics) {
	return f(text)
}

// FaceMeasurer adapts a font.Face into a TextMeasurer, scaling font.Face pixel
// metrics (fixed.Int26_6) by unitScale (use 1.0 for pixels, 25.4/dpi for mm, 72.0/dpi for pt).
func FaceMeasurer(face font.Face, unitScale float64) TextMeasurer {
	if math.IsNaN(unitScale) || math.IsInf(unitScale, 0) || unitScale <= 0 {
		unitScale = 1.0
	}
	return TextMeasurerFunc(func(text string) (float64, UnitMetrics) {
		if face == nil {
			return 0, UnitMetrics{}
		}
		m := face.Metrics()
		adv := font.MeasureString(face, text)
		return fixedToFloat(adv) * unitScale, UnitMetrics{
			Ascent:  fixedToFloat(m.Ascent) * unitScale,
			Descent: fixedToFloat(m.Descent) * unitScale,
			Height:  fixedToFloat(m.Height) * unitScale,
		}
	})
}

func fixedToFloat(v fixed.Int26_6) float64 {
	return float64(v) / 64.0
}

// TokenizeFlow splits plain text using tok (defaulting to LatinTokenizer) and measures
// each token using m without allocating any raster surface.
func TokenizeFlow(text string, m TextMeasurer, tok Tokenizer) []FlowItem[string] {
	if text == "" || m == nil {
		return nil
	}
	if tok == nil {
		tok = LatinTokenizer
	}
	runes := []rune(text)
	var items []FlowItem[string]
	pos := 0
	for pos < len(runes) {
		n, atom, _ := tok(runes[pos:])
		if n <= 0 {
			break
		}
		pos += n
		if len(atom) == 0 {
			continue
		}
		if IsCR(atom[0]) || IsLF(atom[0]) {
			_, metrics := m.Measure(" ")
			items = append(items, FlowItem[string]{
				Metrics:   sanitizeMetrics(metrics),
				LineBreak: true,
				Payload:   string(atom),
			})
			continue
		}
		s := string(atom)
		adv, metrics := m.Measure(s)
		items = append(items, FlowItem[string]{
			Advance:    sanitizeNonNeg(adv),
			Metrics:    sanitizeMetrics(metrics),
			Whitespace: IsSpaceButNotCRLF(atom[0]),
			Payload:    s,
		})
	}
	return items
}

// BoxesToFlowItems converts an existing slice of wordwrap.Box values into FlowItems
// scaled by unitScale (1.0 for pixel coordinates).
func BoxesToFlowItems(boxes []Box, unitScale float64) []FlowItem[Box] {
	if math.IsNaN(unitScale) || math.IsInf(unitScale, 0) || unitScale <= 0 {
		unitScale = 1.0
	}
	out := make([]FlowItem[Box], 0, len(boxes))
	for _, b := range boxes {
		if b == nil {
			continue
		}
		_, isLB := b.(*LineBreakBox)
		m := b.MetricsRect()
		out = append(out, FlowItem[Box]{
			Advance:    sanitizeNonNeg(fixedToFloat(b.AdvanceRect()) * unitScale),
			Whitespace: b.Whitespace(),
			LineBreak:  isLB,
			Metrics: sanitizeMetrics(UnitMetrics{
				Ascent:  fixedToFloat(m.Ascent) * unitScale,
				Descent: fixedToFloat(m.Descent) * unitScale,
				Height:  fixedToFloat(m.Height) * unitScale,
			}),
			Payload: b,
		})
	}
	return out
}

// LayoutConfig controls backend-neutral wrapping, positioning, overflow, and pagination.
//
// Alignment & Overflow Contracts:
//   - MaxWidth <= 0 (or non-finite) disables horizontal wrapping (unbounded width);
//     MaxHeight <= 0 (or non-finite) disables vertical bounds checking (unbounded height).
//   - Oversized indivisible items wider than MaxWidth still advance onto a single line so
//     layout always makes forward progress, and set Plan.Overflow = true with
//     OverflowItemIndex pointing to the earliest overflowing item.
//   - HorizontalBlockAlign positions the bounding block (width = max line width on page)
//     within MaxWidth. HorizontalAlign aligns individual lines inside MaxWidth when
//     HorizontalBlockAlign == LeftBLock, or inside the positioned block width when centered
//     or right-aligned as a block.
//   - Line height is always at least max(Ascent) + max(Descent) across the line's items so
//     mixed-metric items (e.g. tall ascenders plus deep descenders) never overlap vertically.
//   - Under FullOverflowDuplicate with Paginate == false, the first overflowing line is
//     included on the page before stopping and setting Overflow = true. With Paginate == true,
//     a boundary line that exceeds the remaining page height is emitted at the bottom of
//     the ending page AND duplicated at the top of the next page (matching SimpleWrapper).
type LayoutConfig struct {
	OriginX              float64
	OriginY              float64
	MaxWidth             float64 // <= 0 means unbounded width
	MaxHeight            float64 // <= 0 means unbounded height
	LineSpacing          float64
	Overflow             OverflowMode
	HorizontalAlign      HorizontalLinePosition
	HorizontalBlockAlign HorizontalBlockPosition
	VerticalBlockAlign   VerticalBlockPosition
	Paginate             bool
	TrimTrailingSpace    bool
}

// PlacedItem records the positioned coordinates and baseline for a single FlowItem.
type PlacedItem[T any] struct {
	X          float64
	Y          float64
	BaselineY  float64
	Width      float64
	Height     float64
	Ascent     float64
	Descent    float64
	Whitespace bool
	Item       T
}

// MeasuredLine records a laid-out line and all placed items within it.
type MeasuredLine[T any] struct {
	Index     int
	X         float64
	Y         float64
	Width     float64
	Height    float64
	Ascent    float64
	Descent   float64
	BaselineY float64
	Items     []PlacedItem[T]
}

// MeasuredPage records a single page of measured lines.
type MeasuredPage[T any] struct {
	Index  int
	X      float64
	Y      float64
	Width  float64
	Height float64
	Lines  []MeasuredLine[T]
}

// LayoutPlan holds the complete backend-neutral layout output.
type LayoutPlan[T any] struct {
	Pages             []MeasuredPage[T]
	TotalWidth        float64
	TotalHeight       float64
	Overflow          bool
	OverflowItemIndex int
}

const layoutEpsilon = 1e-6

type flowLineBuilder struct {
	indices       []int
	width         float64
	ascent        float64
	descent       float64
	height        float64
	explicitBreak bool
	breakItemIdx  int
	blankMetrics  UnitMetrics
}

func (lb *flowLineBuilder) firstIndex() int {
	if len(lb.indices) > 0 {
		return lb.indices[0]
	}
	if lb.explicitBreak {
		return lb.breakItemIdx
	}
	return -1
}

// LayoutFlow wraps, positions, and optionally paginates items in caller-defined units
// without allocating any raster surface.
func LayoutFlow[T any](items []FlowItem[T], cfg LayoutConfig) LayoutPlan[T] {
	plan := LayoutPlan[T]{OverflowItemIndex: -1}
	if len(items) == 0 {
		return plan
	}

	originX := sanitizeCoord(cfg.OriginX)
	originY := sanitizeCoord(cfg.OriginY)
	maxWidth := sanitizeNonNeg(cfg.MaxWidth)
	maxHeight := sanitizeNonNeg(cfg.MaxHeight)
	lineSpacing := sanitizeNonNeg(cfg.LineSpacing)

	norm := make([]FlowItem[T], len(items))
	for i, it := range items {
		norm[i] = FlowItem[T]{
			Advance:    sanitizeNonNeg(it.Advance),
			Metrics:    sanitizeMetrics(it.Metrics),
			Whitespace: it.Whitespace,
			LineBreak:  it.LineBreak,
			Payload:    it.Payload,
		}
	}

	markOverflow := func(itemIdx int) {
		plan.Overflow = true
		if plan.OverflowItemIndex < 0 && itemIdx >= 0 {
			plan.OverflowItemIndex = itemIdx
		}
	}

	appendItem := func(lb *flowLineBuilder, idx int, it FlowItem[T]) {
		lb.indices = append(lb.indices, idx)
		lb.width += it.Advance
		if it.Metrics.Ascent > lb.ascent {
			lb.ascent = it.Metrics.Ascent
		}
		if it.Metrics.Descent > lb.descent {
			lb.descent = it.Metrics.Descent
		}
		if h := it.Metrics.EffectiveHeight(); h > lb.height {
			lb.height = h
		}
		if span := lb.ascent + lb.descent; span > lb.height {
			lb.height = span
		}
	}

	recalcLine := func(lb *flowLineBuilder) {
		lb.width = 0
		lb.ascent = 0
		lb.descent = 0
		lb.height = 0
		for _, idx := range lb.indices {
			it := norm[idx]
			lb.width += it.Advance
			if it.Metrics.Ascent > lb.ascent {
				lb.ascent = it.Metrics.Ascent
			}
			if it.Metrics.Descent > lb.descent {
				lb.descent = it.Metrics.Descent
			}
			if h := it.Metrics.EffectiveHeight(); h > lb.height {
				lb.height = h
			}
		}
		if len(lb.indices) == 0 && lb.explicitBreak {
			lb.ascent = lb.blankMetrics.Ascent
			lb.descent = lb.blankMetrics.Descent
			lb.height = lb.blankMetrics.EffectiveHeight()
		}
		if span := lb.ascent + lb.descent; span > lb.height {
			lb.height = span
		}
	}

	finalizeLine := func(lb *flowLineBuilder) {
		trimmed := false
		if cfg.TrimTrailingSpace {
			var trimmedFallback UnitMetrics
			for len(lb.indices) > 0 {
				lastIdx := lb.indices[len(lb.indices)-1]
				if !norm[lastIdx].Whitespace || norm[lastIdx].LineBreak {
					break
				}
				trimmed = true
				if trimmedFallback.EffectiveHeight() == 0 {
					trimmedFallback = norm[lastIdx].Metrics
				}
				lb.indices = lb.indices[:len(lb.indices)-1]
			}
			if len(lb.indices) == 0 && lb.explicitBreak && lb.blankMetrics.EffectiveHeight() == 0 {
				lb.blankMetrics = trimmedFallback
			}
		}
		if trimmed {
			recalcLine(lb)
		} else if len(lb.indices) == 0 && lb.explicitBreak {
			lb.width = 0
			lb.ascent = lb.blankMetrics.Ascent
			lb.descent = lb.blankMetrics.Descent
			lb.height = lb.blankMetrics.EffectiveHeight()
			if span := lb.ascent + lb.descent; span > lb.height {
				lb.height = span
			}
		}
		if maxWidth > 0 && len(lb.indices) > 0 && lb.width > maxWidth+layoutEpsilon {
			markOverflow(lb.indices[0])
		}
	}

	// Step 1: Line breaking
	var rawLines []flowLineBuilder
	cur := flowLineBuilder{breakItemIdx: -1}
	for idx, it := range norm {
		if it.LineBreak {
			cur.explicitBreak = true
			cur.breakItemIdx = idx
			cur.blankMetrics = it.Metrics
			if len(cur.indices) > 0 && cur.blankMetrics.EffectiveHeight() == 0 {
				cur.blankMetrics = UnitMetrics{Ascent: cur.ascent, Descent: cur.descent, Height: cur.height}
			}
			finalizeLine(&cur)
			rawLines = append(rawLines, cur)
			cur = flowLineBuilder{breakItemIdx: -1}
			continue
		}

		exceeds := maxWidth > 0 && len(cur.indices) > 0 && (cur.width+it.Advance) > maxWidth+layoutEpsilon
		if exceeds {
			finalizeLine(&cur)
			rawLines = append(rawLines, cur)
			cur = flowLineBuilder{breakItemIdx: -1}
			if cfg.TrimTrailingSpace && it.Whitespace {
				continue
			}
		}
		appendItem(&cur, idx, it)
	}
	if len(cur.indices) > 0 {
		finalizeLine(&cur)
		rawLines = append(rawLines, cur)
	}

	// Step 2: Vertical placement and pagination
	buildPage := func(pageIdx int, lines []flowLineBuilder) MeasuredPage[T] {
		page := MeasuredPage[T]{
			Index: pageIdx,
			X:     originX,
			Y:     originY,
		}
		var maxW float64
		var contentH float64
		for i, lb := range lines {
			if lb.width > maxW {
				maxW = lb.width
			}
			contentH += lb.height
			if i+1 < len(lines) {
				contentH += lineSpacing
			}
		}

		blockOffsetX := 0.0
		if maxWidth > 0 {
			switch cfg.HorizontalBlockAlign {
			case HorizontalCenterBlock:
				blockOffsetX = (maxWidth - maxW) / 2.0
			case RightBlock:
				blockOffsetX = maxWidth - maxW
			}
		}
		blockOffsetY := 0.0
		if maxHeight > 0 {
			switch cfg.VerticalBlockAlign {
			case VerticalCenterBlock:
				blockOffsetY = (maxHeight - contentH) / 2.0
			case BottomBlock:
				blockOffsetY = maxHeight - contentH
			}
		}

		// Lines align across maxWidth when block-left-aligned inside a bounded width;
		// otherwise lines align within the positioned block's own width (maxW).
		alignWidth := maxW
		if maxWidth > 0 && cfg.HorizontalBlockAlign == LeftBLock {
			alignWidth = maxWidth
		}

		curY := originY + blockOffsetY
		for i, lb := range lines {
			lineOffsetX := 0.0
			switch cfg.HorizontalAlign {
			case HorizontalCenterLines:
				lineOffsetX = (alignWidth - lb.width) / 2.0
			case RightLines:
				lineOffsetX = alignWidth - lb.width
			}

			lineX := originX + blockOffsetX + lineOffsetX
			baselineY := curY + lb.ascent
			ml := MeasuredLine[T]{
				Index:     i,
				X:         lineX,
				Y:         curY,
				Width:     lb.width,
				Height:    lb.height,
				Ascent:    lb.ascent,
				Descent:   lb.descent,
				BaselineY: baselineY,
				Items:     make([]PlacedItem[T], 0, len(lb.indices)),
			}

			curX := lineX
			for _, idx := range lb.indices {
				it := norm[idx]
				ih := it.Metrics.EffectiveHeight()
				ml.Items = append(ml.Items, PlacedItem[T]{
					X:          curX,
					Y:          baselineY - it.Metrics.Ascent,
					BaselineY:  baselineY,
					Width:      it.Advance,
					Height:     ih,
					Ascent:     it.Metrics.Ascent,
					Descent:    it.Metrics.Descent,
					Whitespace: it.Whitespace,
					Item:       it.Payload,
				})
				curX += it.Advance
			}
			page.Lines = append(page.Lines, ml)
			curY += lb.height
			if i+1 < len(lines) {
				curY += lineSpacing
			}
		}
		page.Width = math.Max(maxW, 0)
		page.Height = math.Max(contentH, 0)
		return page
	}

	flushPage := func(pageIdx int, lines []flowLineBuilder) {
		p := buildPage(pageIdx, lines)
		plan.Pages = append(plan.Pages, p)
		if p.Width > plan.TotalWidth {
			plan.TotalWidth = p.Width
		}
		if p.Height > plan.TotalHeight {
			plan.TotalHeight = p.Height
		}
	}

	lineFits := func(lb flowLineBuilder, curH float64, hasExisting bool) bool {
		if maxHeight <= 0 {
			return true
		}
		gap := 0.0
		if hasExisting {
			gap = lineSpacing
		}
		if curH+gap+lb.height <= maxHeight+layoutEpsilon {
			return true
		}
		if cfg.Overflow == DescentOverflow {
			return curH+gap+lb.ascent <= maxHeight+layoutEpsilon
		}
		return false
	}

	if maxHeight <= 0 {
		flushPage(0, rawLines)
		return plan
	}

	var curPageLines []flowLineBuilder
	curH := 0.0
	pageIdx := 0
	for _, lb := range rawLines {
		hasExisting := len(curPageLines) > 0
		if !lineFits(lb, curH, hasExisting) {
			if hasExisting && cfg.Paginate {
				if cfg.Overflow == FullOverflowDuplicate {
					curPageLines = append(curPageLines, lb)
				}
				flushPage(pageIdx, curPageLines)
				pageIdx++
				curPageLines = nil
				curH = 0
				// Recheck against the fresh empty page height.
				if !lineFits(lb, 0, false) {
					markOverflow(lb.firstIndex())
				}
			} else {
				markOverflow(lb.firstIndex())
				if cfg.Overflow == FullOverflowDuplicate && !cfg.Paginate {
					curPageLines = append(curPageLines, lb)
				}
				if !cfg.Paginate {
					break
				}
			}
		}

		stepH := lb.height
		if len(curPageLines) > 0 {
			stepH += lineSpacing
		}
		curPageLines = append(curPageLines, lb)
		curH += stepH
	}
	if len(curPageLines) > 0 {
		flushPage(pageIdx, curPageLines)
	}
	return plan
}
