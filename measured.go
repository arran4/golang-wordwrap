package wordwrap

import (
	"math"

	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

// UnitMetrics describes vertical typography metrics in caller-defined layout units
// (for example pixels, millimetres, or points).
type UnitMetrics struct {
	Ascent  float64
	Descent float64
	Height  float64
}

// EffectiveHeight returns Height when positive, otherwise Ascent + Descent.
func (m UnitMetrics) EffectiveHeight() float64 {
	if m.Height > 0 {
		return m.Height
	}
	if sum := m.Ascent + m.Descent; sum > 0 {
		return sum
	}
	return 0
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
	if unitScale <= 0 {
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
				Metrics:   metrics,
				LineBreak: true,
				Payload:   string(atom),
			})
			continue
		}
		s := string(atom)
		adv, metrics := m.Measure(s)
		items = append(items, FlowItem[string]{
			Advance:    adv,
			Metrics:    metrics,
			Whitespace: IsSpaceButNotCRLF(atom[0]),
			Payload:    s,
		})
	}
	return items
}

// BoxesToFlowItems converts an existing slice of wordwrap.Box values into FlowItems
// scaled by unitScale (1.0 for pixel coordinates).
func BoxesToFlowItems(boxes []Box, unitScale float64) []FlowItem[Box] {
	if unitScale <= 0 {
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
			Advance:    fixedToFloat(b.AdvanceRect()) * unitScale,
			Whitespace: b.Whitespace(),
			LineBreak:  isLB,
			Metrics: UnitMetrics{
				Ascent:  fixedToFloat(m.Ascent) * unitScale,
				Descent: fixedToFloat(m.Descent) * unitScale,
				Height:  fixedToFloat(m.Height) * unitScale,
			},
			Payload: b,
		})
	}
	return out
}

// LayoutConfig controls backend-neutral wrapping, positioning, overflow, and pagination.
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

// LayoutFlow wraps, positions, and optionally paginates items in caller-defined units
// without allocating any raster surface.
func LayoutFlow[T any](items []FlowItem[T], cfg LayoutConfig) LayoutPlan[T] {
	plan := LayoutPlan[T]{OverflowItemIndex: -1}
	if len(items) == 0 {
		return plan
	}

	type lineBuilder struct {
		indices []int
		width   float64
		ascent  float64
		descent float64
		height  float64
	}

	pushItem := func(lb *lineBuilder, idx int, it FlowItem[T]) {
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
	}

	trimLine := func(lb *lineBuilder) {
		if !cfg.TrimTrailingSpace {
			return
		}
		for len(lb.indices) > 0 {
			last := lb.indices[len(lb.indices)-1]
			if !items[last].Whitespace || items[last].LineBreak {
				break
			}
			lb.indices = lb.indices[:len(lb.indices)-1]
		}
		lb.width = 0
		lb.ascent = 0
		lb.descent = 0
		lb.height = 0
		for _, idx := range lb.indices {
			it := items[idx]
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
	}

	// Step 1: Line breaking
	var rawLines []lineBuilder
	cur := lineBuilder{}
	for idx, it := range items {
		if it.LineBreak {
			// Ensure blank line retains font line height.
			if len(cur.indices) == 0 {
				cur.ascent = it.Metrics.Ascent
				cur.descent = it.Metrics.Descent
				cur.height = it.Metrics.EffectiveHeight()
			}
			trimLine(&cur)
			rawLines = append(rawLines, cur)
			cur = lineBuilder{}
			continue
		}

		// Drop leading whitespace after an automatic wrap (only when line is empty
		// due to a previous wrap, not at start of document or explicit line break?
		// Keep explicit leading spaces at start of document/after explicit newline,
		// skip spaces only when auto-wrapping? Matching SimpleFolder: keep spaces unless trimmed.)
		exceeds := cfg.MaxWidth > 0 && len(cur.indices) > 0 && (cur.width+it.Advance) > cfg.MaxWidth+layoutEpsilon
		if exceeds {
			trimLine(&cur)
			rawLines = append(rawLines, cur)
			cur = lineBuilder{}
			if cfg.TrimTrailingSpace && it.Whitespace {
				continue
			}
		}
		pushItem(&cur, idx, it)
	}
	if len(cur.indices) > 0 {
		trimLine(&cur)
		rawLines = append(rawLines, cur)
	}

	// Step 2: Vertical placement and pagination
	buildPage := func(pageIdx int, lines []lineBuilder) MeasuredPage[T] {
		page := MeasuredPage[T]{
			Index: pageIdx,
			X:     cfg.OriginX,
			Y:     cfg.OriginY,
		}
		var maxW float64
		var contentH float64
		for i, lb := range lines {
			if lb.width > maxW {
				maxW = lb.width
			}
			contentH += lb.height
			if i+1 < len(lines) {
				contentH += cfg.LineSpacing
			}
		}

		blockOffsetX := 0.0
		if cfg.MaxWidth > 0 {
			switch cfg.HorizontalBlockAlign {
			case HorizontalCenterBlock:
				blockOffsetX = (cfg.MaxWidth - maxW) / 2.0
			case RightBlock:
				blockOffsetX = cfg.MaxWidth - maxW
			}
		}
		blockOffsetY := 0.0
		if cfg.MaxHeight > 0 {
			switch cfg.VerticalBlockAlign {
			case VerticalCenterBlock:
				blockOffsetY = (cfg.MaxHeight - contentH) / 2.0
			case BottomBlock:
				blockOffsetY = cfg.MaxHeight - contentH
			}
		}

		curY := cfg.OriginY + blockOffsetY
		for i, lb := range lines {
			lineOffsetX := 0.0
			alignWidth := maxW
			if cfg.MaxWidth > 0 {
				alignWidth = cfg.MaxWidth - blockOffsetX
			}
			switch cfg.HorizontalAlign {
			case HorizontalCenterLines:
				lineOffsetX = (alignWidth - lb.width) / 2.0
			case RightLines:
				lineOffsetX = alignWidth - lb.width
			}

			lineX := cfg.OriginX + blockOffsetX + lineOffsetX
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
				it := items[idx]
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
				curY += cfg.LineSpacing
			}
		}
		page.Width = math.Max(maxW, 0)
		page.Height = math.Max(contentH, 0)
		return page
	}

	if cfg.MaxHeight <= 0 {
		p := buildPage(0, rawLines)
		plan.Pages = []MeasuredPage[T]{p}
		plan.TotalWidth = p.Width
		plan.TotalHeight = p.Height
		return plan
	}

	var curPageLines []lineBuilder
	curH := 0.0
	pageIdx := 0
	for lineIdx, lb := range rawLines {
		stepH := lb.height
		if len(curPageLines) > 0 {
			stepH += cfg.LineSpacing
		}
		fits := curH+stepH <= cfg.MaxHeight+layoutEpsilon
		if !fits && cfg.Overflow == DescentOverflow {
			fits = curH+lb.ascent <= cfg.MaxHeight+layoutEpsilon
			if len(curPageLines) > 0 {
				fits = curH+cfg.LineSpacing+lb.ascent <= cfg.MaxHeight+layoutEpsilon
			}
		}
		if !fits && len(curPageLines) > 0 {
			if cfg.Paginate {
				p := buildPage(pageIdx, curPageLines)
				plan.Pages = append(plan.Pages, p)
				if p.Width > plan.TotalWidth {
					plan.TotalWidth = p.Width
				}
				if p.Height > plan.TotalHeight {
					plan.TotalHeight = p.Height
				}
				pageIdx++
				curPageLines = nil
				curH = 0
				stepH = lb.height
				if cfg.Overflow == FullOverflowDuplicate && lineIdx > 0 {
					// Keep deterministic single-occurrence pagination unless FullOverflowDuplicate requested on non-paginated single frame.
					_ = lineIdx
				}
			} else {
				plan.Overflow = true
				if len(lb.indices) > 0 {
					plan.OverflowItemIndex = lb.indices[0]
				}
				if cfg.Overflow == FullOverflowDuplicate {
					curPageLines = append(curPageLines, lb)
					curH += stepH
				}
				break
			}
		} else if !fits && len(curPageLines) == 0 {
			// Single line exceeds MaxHeight.
			plan.Overflow = true
			if !cfg.Paginate {
				if len(lb.indices) > 0 {
					plan.OverflowItemIndex = lb.indices[0]
				}
				if cfg.Overflow != FullOverflowDuplicate {
					break
				}
			}
		}
		curPageLines = append(curPageLines, lb)
		curH += stepH
	}
	if len(curPageLines) > 0 {
		p := buildPage(pageIdx, curPageLines)
		plan.Pages = append(plan.Pages, p)
		if p.Width > plan.TotalWidth {
			plan.TotalWidth = p.Width
		}
		if p.Height > plan.TotalHeight {
			plan.TotalHeight = p.Height
		}
	}
	return plan
}
