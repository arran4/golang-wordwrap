package wordwrap

import (
	"fmt"
	"image"
	"math"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

// Line refers to a literal line of text
type Line interface {
	// Size the line consumes
	Size() image.Rectangle
	// DrawLine draws the line
	DrawLine(i Image, options ...DrawOption) error
	// Boxes are the lines contents
	Boxes() []Box
	// TextValue extracts the text value
	TextValue() string
	// YValue where the baseline is
	YValue() int
	// PopSpaceFor will push box at the end, if there isn't enough width, it will make width space.
	PopSpaceFor(sf *SimpleFolder, r image.Rectangle, box Box) (int, error)
	// SetStats sets the page stats for the line, including line number and page offsets.
	SetStats(lineNumber int, pageNumber int, boxOffset int, currentPageBoxOffset int)
}

// Folder is the literal line sizer & producer function
type Folder interface {
	// Next line
	Next(yspace int) (Line, error)
}

// SimpleLine is a simple implementation to prevent name space names later. Represents a line
type SimpleLine struct {
	boxes                  []Box
	boxAdvances            []fixed.Int26_6
	size                   fixed.Rectangle26_6
	yoffset                fixed.Int26_6
	leading                fixed.Int26_6
	useLeading             bool
	boxLine                bool
	fontDrawer             *font.Drawer
	stats                  *LinePositionStats
	horizontalLinePosition HorizontalLinePosition
}

// Ensures that the interface is filled
var _ interface{ SetHorizontalLinePosition(HorizontalLinePosition) } = (*SimpleLine)(nil)

// SetHorizontalLinePosition sets the horizontal alignment for the line.
func (l *SimpleLine) SetHorizontalLinePosition(hp HorizontalLinePosition) {
	l.horizontalLinePosition = hp
}

// GetHorizontalLinePosition gets the horizontal alignment for the line.
func (l *SimpleLine) GetHorizontalLinePosition() HorizontalLinePosition {
	return l.horizontalLinePosition
}

// SetStats sets the page stats for the line, including line number and page offsets.
func (l *SimpleLine) SetStats(lineNumber int, pageNumber int, boxOffset int, currentPageBoxOffset int) {
	l.stats = &LinePositionStats{
		LineNumber:    lineNumber,
		PageNumber:    pageNumber,
		PageBoxOffset: currentPageBoxOffset,
		WordOffset:    boxOffset,
	}
}

// PopSpaceFor will push box at the end, if there isn't enough width, it will make width space.
func (l *SimpleLine) PopSpaceFor(sf *SimpleFolder, r image.Rectangle, box Box) (int, error) {
	ar := box.AdvanceRect()
	lastWs := false
	c := 0
	var popped []Box
	for int64(r.Dx())*64 < int64(l.size.Max.X-l.size.Min.X)+int64(ar) {
		b := l.Pop()
		if b == nil {
			if len(popped) > 0 {
				reverseAndUnshift(sf, popped)
			}
			return 0, fmt.Errorf("no more boxes")
		}
		c++
		popped = append(popped, b)
		lastWs = b.Whitespace()
	}
	if len(popped) > 0 {
		reverseAndUnshift(sf, popped)
	}
	switch box := box.(type) {
	case *PageBreakBox:
		if lastWs {
			c--
			box.ContainerBox = sf.boxer.Shift()
		}
	}
	l.Push(box, ar)
	return c, nil
}

func reverseAndUnshift(sf *SimpleFolder, popped []Box) {
	for i, j := 0, len(popped)-1; i < j; i, j = i+1, j-1 {
		popped[i], popped[j] = popped[j], popped[i]
	}
	sf.boxer.Unshift(popped...)
}

// Push a box onto the end, and also copy values in appropriately
func (l *SimpleLine) Push(b Box, a fixed.Int26_6) {
	l.size.Max.X += a
	l.includeMetrics(b.MetricsRect())
	l.boxes = append(l.boxes, b)
	l.boxAdvances = append(l.boxAdvances, a)
}

func (l *SimpleLine) includeMetrics(m font.Metrics) {
	ac := -m.Ascent
	if ac < l.size.Min.Y {
		l.size.Min.Y = ac
	}
	dc := m.Descent
	if dc > l.size.Max.Y {
		l.size.Max.Y = dc
	}
	yoffset := m.Ascent
	if l.yoffset < yoffset {
		l.yoffset = yoffset
	}
	l.leading = max(l.leading, m.Height)
}

func (l *SimpleLine) height() fixed.Int26_6 {
	extent := l.size.Max.Y - l.size.Min.Y
	if l.useLeading {
		return max(extent, l.leading)
	}
	return extent
}

func (l *SimpleLine) recalculateHeight() {
	l.size.Min.Y, l.size.Max.Y, l.yoffset, l.leading = 0, 0, 0, 0
	for _, b := range l.boxes {
		l.includeMetrics(b.MetricsRect())
	}
}

// Pop a box off of the end of a line. Ignores all height components that will require a recalculation, drops PageBreak
func (l *SimpleLine) Pop() Box {
	if len(l.boxes) == 0 {
		return nil
	}
	b := l.boxes[len(l.boxes)-1]
	l.boxes = l.boxes[:len(l.boxes)-1]
	a := l.boxAdvances[len(l.boxAdvances)-1]
	l.boxAdvances = l.boxAdvances[:len(l.boxAdvances)-1]
	l.size.Max.X -= a
	if l.useLeading {
		return b
	}
	for {
		switch box := b.(type) {
		case *LineBreakBox:
			b = box.Box
		default:
			return box
		}
	}
}

// Interface enforcement
var _ Line = (*SimpleLine)(nil)

// Boxes are the lines contents
func (l *SimpleLine) Boxes() []Box {
	return l.boxes
}

// YValue where the baseline is
func (l *SimpleLine) YValue() int {
	return l.yoffset.Ceil()
}

// TextValue extracts the text value of the line
func (l *SimpleLine) TextValue() string {
	var sb strings.Builder
	for _, e := range l.boxes {
		sb.WriteString(e.TextValue())
	}
	return sb.String()
}

// turnOnBox turns on drawing a box around the used portion of the line
func (l *SimpleLine) turnOnBox() {
	l.boxLine = true
}

// TurnOnBox turns on drawing a box around the used portion of the line.
func (l *SimpleLine) TurnOnBox() {
	l.turnOnBox()
}

// DrawLine renders image to image, you can control the location by using the SubImage function.
func (l *SimpleLine) DrawLine(i Image, options ...DrawOption) error {
	bounds := i.Bounds()
	r := image.Rectangle{
		Min: bounds.Min,
		Max: bounds.Min,
	}
	config := NewDrawConfig(options...)
	r.Max.Y = bounds.Max.Y
	var fi = fixed.I(r.Min.X)
	for bi, b := range l.boxes {
		fi += l.boxAdvances[bi]
		r.Max.X = fi.Round()
		subImage := i.SubImage(r).(Image)
		bb := b
		if config.BoxDrawMap != nil {
			bb = config.ApplyMap(bb, l.stats.BoxPositionStats(bi))
		}
		if bb != nil {
			bb.DrawBox(subImage, l.yoffset, config)
			if config.BoxRecorder != nil {
				config.BoxRecorder(bb, r.Min, r.Max, l.stats.BoxPositionStats(bi))
			}
		}
		r.Min.X = r.Max.X
	}
	if l.boxLine {
		DrawBox(i, bounds, config)
	}
	return nil
}

// OverflowMode Ways of describing overflow
type OverflowMode int

const (
	// StrictBorders default overflow mode. Do not allow
	StrictBorders OverflowMode = iota
	// DescentOverflow Allow some decent overflow. Characters such as yjqp will overflow
	DescentOverflow
	// FullOverflowDuplicate Will allow the full line to overflow, and duplicate line next run
	FullOverflowDuplicate
)

// SimpleFolder is a simple Folder
type SimpleFolder struct {
	boxer          Boxer
	container      image.Rectangle
	lineOptions    []func(Line)
	lastFontDrawer *font.Drawer
	yOverflow      OverflowMode
	useLeading     bool
	// Last object on the last line before a page break if it isn't the last page
	pageBreakBox Box
}

// NewSimpleFolder constructs a SimpleFolder applies options provided.
func NewSimpleFolder(boxer Boxer, container image.Rectangle, lastFontDrawer *font.Drawer, options ...FolderOption) *SimpleFolder {
	r := &SimpleFolder{
		boxer:          boxer,
		container:      container,
		lastFontDrawer: lastFontDrawer,
	}
	for _, option := range options {
		option.ApplyFoldConfig(r)
	}
	return r
}

// Next generates the next line if it fits the available vertical space.
func (sf *SimpleFolder) Next(yspace int) (Line, error) {
	line, err := sf.next(int64(yspace)*64, false)
	if line == nil {
		return nil, err
	}
	return line, err
}

func (sf *SimpleFolder) next(yspace int64, ignoreY bool) (*SimpleLine, error) {
	r := sf.NewLine()
	for {
		b, i, err := sf.boxer.Next()
		if err != nil {
			return nil, fmt.Errorf("boxing at pos %d: %w", sf.boxer.Pos()-i, err)
		}
		if b == nil {
			break
		}

		if !sf.useLeading && !ignoreY && r.Size().Dy() < b.MetricsRect().Height.Ceil() {
			reserve := sf.pageBreakBox != nil && yspace < int64(sf.pageBreakBox.MetricsRect().Height.Ceil())*64
			tooTall := sf.yOverflow == StrictBorders && yspace < int64(b.MetricsRect().Height.Ceil())*64
			if reserve || tooTall {
				sf.boxer.Push(r.boxes...)
				sf.boxer.Push(b)
				return nil, nil
			}
		}

		done, err := sf.fitAddBox(i, b, r)
		if err != nil {
			return r, err
		}
		if done {
			break
		}
	}
	if len(r.boxes) == 0 {
		return nil, nil
	}
	if sf.useLeading && int64(r.size.Max.Y)-int64(r.size.Min.Y) > math.MaxInt32 {
		return nil, fmt.Errorf("combined line metrics exceed the fixed-point layout range")
	}
	if sf.useLeading && !ignoreY && sf.yOverflow == StrictBorders && int64(r.height()) > yspace {
		sf.boxer.Unshift(r.boxes...)
		return nil, nil
	}
	for _, option := range sf.lineOptions {
		option(r)
	}
	return r, nil
}

// NewLine constructs a new simple line. (Later to be a factory proxy)
func (sf *SimpleFolder) NewLine() *SimpleLine {
	return &SimpleLine{
		boxes:       []Box{},
		boxAdvances: []fixed.Int26_6{},
		size:        fixed.R(0, 0, 0, 0),
		fontDrawer:  sf.lastFontDrawer,
		useLeading:  sf.useLeading,
	}
}

// fitAddBox fits if the box and if it does fit adds it. returns new array offset, a bool if it
func (sf *SimpleFolder) fitAddBox(i int, b Box, l *SimpleLine) (bool, error) {
	done := false
	fontDrawer := b.FontDrawer()
	if fontDrawer != nil {
		sf.lastFontDrawer = fontDrawer
	}
	a := b.AdvanceRect()
	if sf.useLeading {
		m := b.MetricsRect()
		if a < 0 || m.Ascent < 0 || m.Descent < 0 || m.Height < 0 {
			return false, fmt.Errorf("box has negative advance or vertical metrics")
		}
	}
	fitBox := b
	if identified, ok := b.(*IDBox); ok && sf.useLeading {
		fitBox = identified.Box
	}
	switch bx := fitBox.(type) {
	case *FillLineBox:
		switch bx.Mode {
		case FillEntireLine:
			if len(l.boxes) > 0 {
				sf.boxer.Push(b)
				return true, nil
			}
			a = fixed.I(sf.container.Dx())
			if bx.AdvanceRect() > a {
				a = bx.AdvanceRect()
			}
			l.Push(b, a)
			return true, nil
		case FillRestOfLine:
			currentWidthFixed := l.size.Max.X - l.size.Min.X
			remainingFixed := fixed.I(sf.container.Dx()) - currentWidthFixed
			if bx.AdvanceRect() > remainingFixed && len(l.boxes) > 0 {
				sf.boxer.Push(b)
				return true, nil
			}
			a = remainingFixed
			if bx.AdvanceRect() > a {
				a = bx.AdvanceRect()
			}
			l.Push(b, a)
			return true, nil
		}
	case *LineBreakBox:
		done = true
	default:
		// Check total width (Fixed Int26_6 addition then Ceil) against Container width (Int)
		// irdx (Integers) is not precise enough for strict accumulation
		currentWidthFixed := l.size.Max.X - l.size.Min.X
		newTotalWidthFixed := int64(currentWidthFixed) + int64(a)
		if newTotalWidthFixed > int64(sf.container.Dx())*64 {
			if b.Whitespace() && (!sf.useLeading || len(l.boxes) > 0) {
				if sf.useLeading {
					l.Push(b, 0)
					return true, nil
				}
				b = &LineBreakBox{Box: b}
				l.boxes = append(l.boxes, b)
				l.boxAdvances = append(l.boxAdvances, a)
			} else if len(l.boxes) == 0 {
				// If line is empty, we must add the box even if it overflows to prevent infinite loop/dropping.
				// We do nothing here, falling through to l.Push(b, a) works.
			} else {
				sf.boxer.Push(b)
				done = true
				return done, nil
			}
		}
	case *ImageBox:
		fits := int64(a)+int64(l.size.Max.X) <= int64(sf.container.Dx())*64
		if !sf.useLeading {
			fits = a.Ceil()+l.size.Max.X.Ceil() < sf.container.Dx()
		}
		if !fits && len(l.boxes) > 0 {
			sf.boxer.Push(b)
			return true, nil
		}
	}
	l.Push(b, a)
	return done, nil
}

// Size is the size consumed of the line
func (l *SimpleLine) Size() image.Rectangle {
	return image.Rectangle{
		Min: image.Point{},
		Max: image.Point{
			X: (l.size.Max.X - l.size.Min.X).Ceil(),
			Y: l.height().Ceil(),
		},
	}
}

var _ LineOptionAdder = (*SimpleFolder)(nil)
var _ YOverflowSetter = (*SimpleFolder)(nil)
var _ PageBreakBoxSetter = (*SimpleFolder)(nil)

// AddLineOption registers a hook applied to each newly constructed line.
func (sf *SimpleFolder) AddLineOption(fn func(Line)) {
	if fn != nil {
		sf.lineOptions = append(sf.lineOptions, fn)
	}
}

// SetYOverflow configures the vertical overflow mode on SimpleFolder.
func (sf *SimpleFolder) SetYOverflow(mode OverflowMode) {
	sf.yOverflow = mode
}

// SetPageBreakBox sets the page break box, this is called by an Option
func (sf *SimpleFolder) SetPageBreakBox(b Box) {
	sf.pageBreakBox = b
}

// YOverflowMode returns the current vertical overflow policy applied during layout.
func (sf *SimpleFolder) YOverflowMode() OverflowMode {
	return sf.yOverflow
}

// GetPageBreakBox returns the Box currently configured to represent a page break.
func (sf *SimpleFolder) GetPageBreakBox() Box {
	return sf.pageBreakBox
}

// LastFontDrawer returns the font drawer state left at the end of content folding.
func (sf *SimpleFolder) LastFontDrawer() *font.Drawer {
	return sf.lastFontDrawer
}

// GetStats returns the positioning statistics (line, page, offset) assigned to this line.
func (l *SimpleLine) GetStats() *LinePositionStats {
	return l.stats
}
