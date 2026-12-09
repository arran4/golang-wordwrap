package wordwrap

import (
	"fmt"
	"image"

	"golang.org/x/image/font"
)

// SimpleWrapper provides basic text wrapping functionality.
type SimpleWrapper struct {
	folderOptions           []FolderOption
	boxerOptions            []BoxerOption
	boxer                   Boxer
	fontDrawer              *font.Drawer
	currentPage             int
	boxCount                int
	horizontalBlockPosition HorizontalBlockPosition
	verticalBlockPosition   VerticalBlockPosition
}

// SetHorizontalBlockPosition sets the horizontal alignment for the entire block.
func (sw *SimpleWrapper) SetHorizontalBlockPosition(hp HorizontalBlockPosition) {
	sw.horizontalBlockPosition = hp
}

// SetVerticalBlockPosition sets the vertical alignment for the entire block.
func (sw *SimpleWrapper) SetVerticalBlockPosition(hp VerticalBlockPosition) {
	sw.verticalBlockPosition = hp
}

// AddFoldConfig registers a FolderOption to be applied when constructing folders.
func (sw *SimpleWrapper) AddFoldConfig(option FolderOption) {
	sw.folderOptions = append(sw.folderOptions, option)
}

// addFoldConfig allows passing down of FolderOption
func (sw *SimpleWrapper) addFoldConfig(option FolderOption) {
	sw.AddFoldConfig(option)
}

// SimpleWrapTextToImage all in one helper function to wrap text onto an image. Use image.Image's SubImage() to specify
// the exact location to render:
//
//	SimpleWrapTextToImage("text", i.SubImage(image.Rect(30,30,400,400)), font)
func SimpleWrapTextToImage(text string, i Image, grf font.Face, opts ...WrapperOption) error {
	sw := NewSimpleWrapper([]*Content{{text: text}}, grf, opts...)
	ls, _, err := sw.TextToRect(i.Bounds())
	if err != nil {
		return fmt.Errorf("wrapping text: %s", err)
	}
	return sw.RenderLines(i, ls, i.Bounds().Min)
}

// NewSimpleWrapper creates a new wrapper. This function retains previous text position, useful for creating "pages."
// assumes black text
func NewSimpleWrapper(contents []*Content, grf font.Face, opts ...WrapperOption) *SimpleWrapper {
	args := []interface{}{contents, grf}
	for _, opt := range opts {
		args = append(args, opt)
	}
	return NewRichWrapper(args...)
}

// NewRichWrapper creates a new wrapper. valid args are font.Face, string, and WrapperOption
func NewRichWrapper(args ...interface{}) *SimpleWrapper {
	contents, fontDrawer, wrapperOptions, boxerOptions, boxer, tokenizer := ProcessRichArgs(args...)

	sw := &SimpleWrapper{
		fontDrawer:   fontDrawer,
		boxerOptions: boxerOptions,
	}
	sw.ApplyOptions(wrapperOptions...)
	if boxer == nil {
		sb := NewSimpleBoxer(contents, fontDrawer, sw.boxerOptions...)
		if tokenizer != nil {
			sb.Tokenizer = tokenizer
		}
		sw.boxer = sb
	} else {
		sw.boxer = boxer
	}
	return sw
}

// HorizontalLinePositioner is a simple interface denoting a getter
type HorizontalLinePositioner interface {
	GetHorizontalLinePosition() HorizontalLinePosition
}

// RenderLines draws the boxes for the given lines. on the image, starting at the specified point ignoring the original
// boundaries but maintaining the wrapping. Also applies alignment options.
func (sw *SimpleWrapper) RenderLines(i Image, ls []Line, at image.Point, options ...DrawOption) error {
	return sw.placeLines(ls, i.Bounds(), at, false, false, func(line Line, x, y int64) error {
		point := image.Pt(int(x>>6), int(y>>6))
		rgba := i.SubImage(line.Size().Add(point)).(Image)
		if err := line.DrawLine(rgba, options...); err != nil {
			return fmt.Errorf("drawing text: %s", err)
		}
		return nil
	})
}

// placeLines aligns the block once and aligns its lines within it. The raster
// path uses each line's integer size. Measured pages use fitted fixed sizes.
func (sw *SimpleWrapper) placeLines(lines []Line, bounds image.Rectangle, at image.Point, ignoreY, exact bool, visit func(Line, int64, int64) error) error {
	sizeOf := func(line Line) (w, h int64) {
		if exact {
			sl := line.(*SimpleLine)
			return int64(sl.size.Max.X), int64(sl.height())
		}
		size := line.Size().Size()
		return int64(size.X) * 64, int64(size.Y) * 64
	}
	center := func(space int64) int64 {
		if exact {
			return space / 2
		}
		return (space / 128) * 64
	}
	var blockWidth, blockHeight int64
	if sw.horizontalBlockPosition != LeftBLock || !ignoreY && sw.verticalBlockPosition != TopBLock {
		for _, line := range lines {
			w, h := sizeOf(line)
			blockWidth = max(blockWidth, w)
			blockHeight += h
		}
	}
	areaWidth, areaHeight := int64(bounds.Dx())*64, int64(bounds.Dy())*64
	x, y := int64(at.X)*64, int64(at.Y)*64
	lineWidth := areaWidth
	switch sw.horizontalBlockPosition {
	case HorizontalCenterBlock:
		x += center(areaWidth - blockWidth)
		lineWidth = blockWidth
	case RightBlock:
		x += areaWidth - blockWidth
		lineWidth = blockWidth
	}
	if !ignoreY {
		switch sw.verticalBlockPosition {
		case VerticalCenterBlock:
			y += center(areaHeight - blockHeight)
		case BottomBlock:
			y += areaHeight - blockHeight
		}
	}
	for _, line := range lines {
		w, h := sizeOf(line)
		lineX := x
		if positioner, ok := line.(HorizontalLinePositioner); ok {
			switch positioner.GetHorizontalLinePosition() {
			case HorizontalCenterLines:
				lineX += center(lineWidth - w)
			case RightLines:
				lineX += lineWidth - w
			}
		}
		if err := visit(line, lineX, y); err != nil {
			return err
		}
		y += h
	}
	return nil
}

// SimpleWrapTextToRect calculates and returns the position of each box and the image.Point it would end.
func SimpleWrapTextToRect(text string, r image.Rectangle, grf font.Face, opts ...WrapperOption) (*SimpleWrapper, []Line, image.Point, error) {
	sw := NewSimpleWrapper([]*Content{{text: text}}, grf, opts...)
	l, p, err := sw.TextToRect(r)
	return sw, l, p, err
}

// ApplyOptions allows the application of options to the SimpleWrapper (Such as new fonts, or turning on / off boxes.
func (sw *SimpleWrapper) ApplyOptions(opts ...WrapperOption) {
	for _, opt := range opts {
		opt.ApplyWrapperConfig(sw)
	}
}

// AddBoxConfig registers a BoxerOption to be applied when constructing or configuring a boxer.
func (sw *SimpleWrapper) AddBoxConfig(bo BoxerOption) {
	sw.boxerOptions = append(sw.boxerOptions, bo)
}

// addBoxConfig Adds a constructor box config option to the boxer
func (sw *SimpleWrapper) addBoxConfig(bo BoxerOption) {
	sw.AddBoxConfig(bo)
}

type FitterConfig struct {
	IgnoreY bool
}

type FitterOption interface {
	Apply(*FitterConfig)
}

type FitterIgnoreY struct{}

func (fiy FitterIgnoreY) Apply(c *FitterConfig) {
	c.IgnoreY = true
}

var _ FitterOption = (*FitterIgnoreY)(nil)

func fitterConfig(ops []FitterOption) FitterConfig {
	config := FitterConfig{}
	for _, op := range ops {
		op.Apply(&config)
	}
	return config
}

// TextToRect folds the next page and returns its lines and the endpoint in r.
func (sw *SimpleWrapper) TextToRect(r image.Rectangle, ops ...FitterOption) ([]Line, image.Point, error) {
	lines, end, _, err := sw.textToRect(r, fitterConfig(ops), false)
	return lines, end, err
}

func (sw *SimpleWrapper) textToRect(r image.Rectangle, config FitterConfig, measured bool) ([]Line, image.Point, bool, error) {
	ls := make([]Line, 0)
	sf := NewSimpleFolder(sw.boxer, r, sw.fontDrawer, sw.folderOptions...)
	sf.useLeading = measured
	pageBoxCount := 0
	pageHeight := int64(r.Dy()) * 64
	var used int64
	stalled := false
	for used <= pageHeight || config.IgnoreY {
		line, err := sf.next(pageHeight-used, config.IgnoreY)
		if err != nil {
			return nil, image.Point{}, false, fmt.Errorf("boxing text at line %d: %w", len(ls), err)
		}
		if line == nil {
			stalled = len(ls) == 0 && sf.boxer.HasNext()
			break
		}
		height, baseline := int64(line.height()), int64(line.yoffset)
		if !measured {
			height, baseline = int64(line.Size().Dy())*64, int64(line.YValue())*64
		}
		keepLine := true
		if !config.IgnoreY {
			switch sf.yOverflow {
			case DescentOverflow:
				if used+baseline > pageHeight {
					sf.boxer.Unshift(line.Boxes()...)
					keepLine = false
					stalled = len(ls) == 0
				}
			case FullOverflowDuplicate:
				if used+height > pageHeight {
					sf.boxer.Unshift(line.Boxes()...)
					stalled = len(ls) == 0
				}
			}
		}
		if !keepLine {
			break
		}
		line.SetStats(len(ls), sw.currentPage, sw.boxCount, pageBoxCount)
		boxCount := len(line.Boxes())
		sw.boxCount += boxCount
		pageBoxCount += boxCount
		ls = append(ls, line)
		used += height
	}
	if sf.pageBreakBox != nil && sf.boxer.HasNext() {
		if len(ls) > 0 {
			line := ls[len(ls)-1].(*SimpleLine)
			originalHeight := line.height()
			n, err := line.PopSpaceFor(sf, r, NewPageBreak(sf.pageBreakBox))
			if err != nil {
				return nil, image.Point{}, false, err
			}
			sw.boxCount -= n
			if len(line.Boxes()) == 1 {
				return nil, image.Point{}, false, fmt.Errorf("page break too long or rect too small")
			}
			if measured {
				line.recalculateHeight()
				used += int64(line.height() - originalHeight)
			}
		} else if !config.IgnoreY && int64(sf.pageBreakBox.MetricsRect().Height.Ceil())*64 > pageHeight {
			return nil, image.Point{}, false, fmt.Errorf("page break too tall or rect too small")
		}
	}
	sw.currentPage++
	sw.fontDrawer = sf.lastFontDrawer
	return ls, r.Min.Add(image.Pt(0, int((used+63)/64))), stalled, nil
}

// HasNext are there any unprocessed bytes in the boxer
func (sw *SimpleWrapper) HasNext() bool {
	return sw.boxer.HasNext()
}

// Reset resets the underlying boxer and pagination counters so layout can run from the beginning.
func (sw *SimpleWrapper) Reset() {
	if sw.boxer != nil {
		sw.boxer.Reset()
	}
	sw.currentPage = 0
	sw.boxCount = 0
}
