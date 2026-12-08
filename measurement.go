package wordwrap

import (
	"fmt"
	"image"
	"math"

	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

// TextMeasureFunc supplies a token's advance and baseline metrics in layout units.
// It can measure an entire shaped run. Return an error when a token cannot be measured.
type TextMeasureFunc func(text string) (fixed.Int26_6, font.Metrics, error)

// NewMeasuredBox creates an indivisible, measurement-only box. Its DrawBox is a
// no-op. A consumer can associate any payload using NewBoxContent and WithID.
func NewMeasuredBox(text string, advance fixed.Int26_6, metrics font.Metrics) *SimpleTextBox {
	return &SimpleTextBox{Contents: text, Advance: advance, Metrics: metrics}
}

// UnitScale is the number of layout units per caller unit. For a face at
// 300 DPI and caller coordinates in millimetres, use 300/25.4.
// A finer grid can be used when measuring directly in physical units.
type UnitScale float64

// Fixed converts a caller coordinate or metric to a rounded layout value.
func (s UnitScale) Fixed(value float64) (fixed.Int26_6, error) {
	rounded := math.Round(value * float64(s) * 64)
	if !(s > 0) || math.IsInf(float64(s), 0) || !(rounded >= math.MinInt32 && rounded <= math.MaxInt32) {
		return 0, fmt.Errorf("coordinate %g is outside the layout range at scale %g", value, s)
	}
	return fixed.Int26_6(rounded), nil
}

// Value converts a layout value to the caller's units. The scale must be
// positive and finite.
func (s UnitScale) Value(value fixed.Int26_6) float64 {
	return float64(value) / (64 * float64(s))
}

// Rectangle converts a physical rectangle to whole layout units. It rounds the
// edges inward so that a fitted page stays within the requested rectangle.
func (s UnitScale) Rectangle(x, y, width, height float64) (image.Rectangle, error) {
	loX := math.Ceil(x * float64(s))
	loY := math.Ceil(y * float64(s))
	hiX := math.Floor((x + width) * float64(s))
	hiY := math.Floor((y + height) * float64(s))
	const limit = math.MaxInt32 / 64
	if !(s > 0 && loX >= -limit && loY >= -limit && hiX <= limit && hiY <= limit &&
		hiX >= loX && hiY >= loY && hiX-loX <= limit && hiY-loY <= limit) {
		return image.Rectangle{}, fmt.Errorf("rectangle (%g, %g, %g, %g) is outside the layout range at scale %g", x, y, width, height, s)
	}
	return image.Rect(int(loX), int(loY), int(hiX), int(hiY)), nil
}

// PositionedBox pairs the original box with its allocated advance and
// baseline-relative metric bounds, in layout coordinates. The rectangle's
// horizontal span is the fitted advance. Ink can extend beyond it.
type PositionedBox struct {
	Box      Box
	Bounds   fixed.Rectangle26_6
	Baseline fixed.Int26_6
	Stats    *BoxPositionStats
}

// Advance returns the fitted width of the box.
func (p PositionedBox) Advance() fixed.Int26_6 {
	return p.Bounds.Max.X - p.Bounds.Min.X
}

// PositionedLine contains the original line and its placed geometry. Bounds
// includes explicit line leading. Ascent and Descent are the baseline extents
// of its boxes, excluding leading.
type PositionedLine struct {
	Line            Line
	Bounds          fixed.Rectangle26_6
	Baseline        fixed.Int26_6
	Ascent, Descent fixed.Int26_6
	Boxes           []PositionedBox
}

// Position yields the line's fitted geometry at origin, the top left of the
// line. The translated geometry must fit in fixed.Int26_6 coordinates.
// Position does not draw or change the line.
func (l *SimpleLine) Position(origin fixed.Point26_6) PositionedLine {
	baseline := origin.Y + l.yoffset
	positioned := PositionedLine{
		Line: l, Baseline: baseline, Ascent: l.yoffset, Descent: l.size.Max.Y,
		Bounds: fixed.Rectangle26_6{
			Min: origin,
			Max: fixed.Point26_6{X: origin.X + l.size.Max.X, Y: origin.Y + l.height()},
		},
		Boxes: make([]PositionedBox, 0, len(l.boxes)),
	}
	x := origin.X
	for i, box := range l.boxes {
		next := x + l.boxAdvances[i]
		metrics := box.MetricsRect()
		pos := PositionedBox{
			Box: box, Baseline: baseline,
			Bounds: fixed.Rectangle26_6{
				Min: fixed.Point26_6{X: x, Y: baseline - metrics.Ascent},
				Max: fixed.Point26_6{X: next, Y: baseline + metrics.Descent},
			},
		}
		if l.stats != nil {
			pos.Stats = l.stats.BoxPositionStats(i)
		}
		positioned.Boxes = append(positioned.Boxes, pos)
		x = next
	}
	return positioned
}

// PageLayout reports a page of positioned lines. More indicates pending input.
// OverflowX and OverflowY report content extending outside the page. Stalled
// indicates that this page cannot advance pagination, including when the first
// line would be duplicated on every page. Retry with a larger page or stop.
type PageLayout struct {
	Lines                []PositionedLine
	More, Stalled        bool
	OverflowX, OverflowY bool
}

// LayoutPage consumes one page from the wrapper and positions its existing
// lines without drawing. It respects explicit line height as a minimum pitch.
// A space that would exceed the width ends the line with zero fitted advance.
// Use FitterIgnoreY for bounded-width layout without a height limit.
func (sw *SimpleWrapper) LayoutPage(bounds image.Rectangle, opts ...FitterOption) (PageLayout, error) {
	const limit = math.MaxInt32 / 64
	if bounds.Min.X < -limit || bounds.Min.Y < -limit || bounds.Max.X > limit || bounds.Max.Y > limit ||
		bounds.Dx() < 0 || bounds.Dx() > limit || bounds.Dy() < 0 || bounds.Dy() > limit {
		return PageLayout{}, fmt.Errorf("page %v is outside the layout range", bounds)
	}
	config := fitterConfig(opts)
	lines, end, stalled, err := sw.textToRect(bounds, config, true)
	if err != nil {
		return PageLayout{}, err
	}
	page := PageLayout{
		Lines: make([]PositionedLine, 0, len(lines)), More: sw.HasNext(),
		OverflowY: stalled || !config.IgnoreY && end.Y > bounds.Max.Y,
		Stalled:   stalled,
	}
	err = sw.placeLines(lines, bounds, bounds.Min, config.IgnoreY, true, func(line Line, x, y int64) error {
		sl := line.(*SimpleLine)
		if x < math.MinInt32 || y < math.MinInt32 || x+int64(sl.size.Max.X) > math.MaxInt32 || y+int64(sl.height()) > math.MaxInt32 {
			return fmt.Errorf("positioned line is outside the fixed-point layout range")
		}
		pos := sl.Position(fixed.Point26_6{X: fixed.Int26_6(x), Y: fixed.Int26_6(y)})
		page.OverflowX = page.OverflowX || pos.Bounds.Min.X < fixed.I(bounds.Min.X) || pos.Bounds.Max.X > fixed.I(bounds.Max.X)
		page.OverflowY = page.OverflowY || !config.IgnoreY &&
			(pos.Bounds.Min.Y < fixed.I(bounds.Min.Y) || pos.Bounds.Max.Y > fixed.I(bounds.Max.Y))
		page.Lines = append(page.Lines, pos)
		return nil
	})
	if err != nil {
		return PageLayout{}, err
	}
	return page, nil
}
