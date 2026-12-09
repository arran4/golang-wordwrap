package wordwrap

import (
	"golang.org/x/image/font"
	"image"
	"image/draw"

	"golang.org/x/image/math/fixed"
)

// DecorationBox is a box that adds padding and margin around another box.
// Padding and margins participate in layout calculations (AdvanceRect, MetricsRect)
// as well as in visual drawing.
type DecorationBox struct {
	Box
	Padding       fixed.Rectangle26_6
	Margin        fixed.Rectangle26_6
	Background    image.Image
	BgPositioning BackgroundPositioning
	boxBox        bool
}

// NewDecorationBox constructor
func NewDecorationBox(b Box, padding, margin fixed.Rectangle26_6, bg image.Image, bgPos BackgroundPositioning) *DecorationBox {
	return &DecorationBox{
		Box:           b,
		Padding:       padding,
		Margin:        margin,
		Background:    bg,
		BgPositioning: bgPos,
	}
}

// DrawBox renders the box with decorations.
func (db *DecorationBox) DrawBox(i Image, y fixed.Int26_6, dc *DrawConfig) {
	b := i.Bounds()

	// Margin is outside the background.
	// Padding is inside the background.

	bgRect := b
	bgRect.Min.X += db.Margin.Min.X.Ceil()
	bgRect.Min.Y += db.Margin.Min.Y.Ceil()
	bgRect.Max.X -= db.Margin.Max.X.Ceil()
	bgRect.Max.Y -= db.Margin.Max.Y.Ceil()

	// Inner Box Rect (Content Box)
	innerRect := bgRect
	innerRect.Min.X += db.Padding.Min.X.Ceil()
	innerRect.Min.Y += db.Padding.Min.Y.Ceil()
	innerRect.Max.X -= db.Padding.Max.X.Ceil()
	innerRect.Max.Y -= db.Padding.Max.Y.Ceil()

	if db.Background != nil {
		srcPoint := image.Point{}
		switch db.BgPositioning {
		case BgPositioningPassThrough:
			srcPoint = bgRect.Min
		case BgPositioningZeroed:
			srcPoint = image.Point{}
		case BgPositioningSection5Zeroed:
			srcPoint = bgRect.Min.Sub(innerRect.Min)
		}
		draw.Draw(i, bgRect, db.Background, srcPoint, draw.Over)
	}

	if innerRect.Empty() {
		// No space for inner box.
		return
	}

	innerImg := i.SubImage(innerRect).(Image)

	yOffset := db.Padding.Min.Y + db.Margin.Min.Y
	db.Box.DrawBox(innerImg, y-yOffset, dc)
	if db.boxBox {
		DrawBox(i, b, dc)
	}
}

func (db *DecorationBox) turnOnBox() {
	db.boxBox = true
	enableBoxBorder(db.Box)
}

// TurnOnBox enables drawing a box around the decorated box and its inner box.
func (db *DecorationBox) TurnOnBox() {
	db.turnOnBox()
}

var _ BoxBorderEnabler = (*DecorationBox)(nil)

// MinSize returns the minimum size of the inner box plus any horizontal and vertical padding and margins.
func (db *DecorationBox) MinSize() (fixed.Int26_6, fixed.Int26_6) {
	w, h := db.Box.MinSize()
	return w + db.Padding.Max.X + db.Padding.Min.X + db.Margin.Max.X + db.Margin.Min.X,
		h + db.Padding.Max.Y + db.Padding.Min.Y + db.Margin.Max.Y + db.Margin.Min.Y
}

// MaxSize returns the maximum size of the inner box plus padding and margins.
// If an inner dimension is unbounded (0), that dimension remains unbounded (0) and padding/margins are not added to it.
func (db *DecorationBox) MaxSize() (fixed.Int26_6, fixed.Int26_6) {
	w, h := db.Box.MaxSize()
	if w != 0 {
		w += db.Padding.Max.X + db.Padding.Min.X + db.Margin.Max.X + db.Margin.Min.X
	}
	if h != 0 {
		h += db.Padding.Max.Y + db.Padding.Min.Y + db.Margin.Max.Y + db.Margin.Min.Y
	}
	return w, h
}

func (db *DecorationBox) AdvanceRect() fixed.Int26_6 {
	return db.Box.AdvanceRect() + db.Padding.Min.X + db.Padding.Max.X + db.Margin.Min.X + db.Margin.Max.X
}

func (db *DecorationBox) MetricsRect() font.Metrics {
	m := db.Box.MetricsRect()
	m.Ascent += db.Padding.Min.Y + db.Margin.Min.Y
	m.Descent += db.Padding.Max.Y + db.Margin.Max.Y
	m.Height += db.Padding.Min.Y + db.Padding.Max.Y + db.Margin.Min.Y + db.Margin.Max.Y
	return m
}
