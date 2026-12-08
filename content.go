package wordwrap

import (
	"image"
	"image/color"

	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

// BaselineAlignment defines how content is aligned relative to the baseline.
type BaselineAlignment int

const (
	AlignBaseline BaselineAlignment = iota
	AlignTop
	AlignMiddle
	AlignBottom
)

// HorizontalAlignment defines how natural content is aligned horizontally INSIDE a wider layout-allocated box (e.g., FillLineBox).
// It composes independently of vertical alignment and whole-line positioning.
//
// Key Differences from other alignment axes:
// - AlignLeft is the zero/default behavior and preserves standard layout drawing.
// - FillLineBox / FillRestOfLine / FillEntireLine determine the allocated box width on the page.
// - HorizontalCenterLines / RightLines positions the whole layout line horizontally.
// - AlignBaseline / AlignTop / AlignMiddle / AlignBottom positions content vertically relative to the text baseline.
type HorizontalAlignment int

const (
	AlignLeft HorizontalAlignment = iota
	AlignCenter
	AlignRight
)

// Content represents a piece of text or an image with associated styling.
type Content struct {
	text       string
	style      *Style
	image      image.Image
	id         interface{}
	imageScale float64
	decorators []func(Box) Box
	children   []*Content
	box        Box
	measure    TextMeasureFunc
	tokenizer  Tokenizer
}

// Style defines the visual properties of content.
type Style struct {
	font            font.Face
	FontDrawerSrc   image.Image
	BackgroundColor image.Image // can be used for colour or image
	Padding         fixed.Rectangle26_6
	Margin          fixed.Rectangle26_6

	Alignment           BaselineAlignment
	HorizontalAlignment HorizontalAlignment
	Effects             []BoxEffect
	FixedBackground     bool
	BgPositioning       BackgroundPositioning
	Border              fixed.Rectangle26_6
	BorderImage         image.Image
	Decorators          []func(Box) Box
	MinSize             fixed.Point26_6
}

// WithMinSize sets the minimum size of the content
func WithMinSize(size fixed.Point26_6) ContentOption {
	return func(c *Content) {
		if c.style == nil {
			c.style = NewStyle()
		}
		c.style.MinSize = size
	}
}

// NewStyle creates a new style
func NewStyle() *Style {
	return &Style{}
}

// NewContent creates a new Content object with the given text and options.
func NewContent(text string, opts ...ContentOption) *Content {
	c := &Content{
		text: text,
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// NewImageContent creates a new Content object with the given image and options.
func NewImageContent(i image.Image, opts ...ContentOption) *Content {
	c := &Content{
		image: i,
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// NewBoxContent inserts an indivisible box into a sequence of contents.
// Options can attach an identifier or decorate the supplied box.
func NewBoxContent(box Box, opts ...ContentOption) *Content {
	c := &Content{box: box}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// ContentOption is a function that can be used to configure a Content object.
type ContentOption func(*Content)

// WithTextMeasurement uses measure to make measurement-only text boxes.
func WithTextMeasurement(measure TextMeasureFunc) ContentOption {
	return func(c *Content) { c.measure = measure }
}

// WithTokenizer overrides the boxer's tokenizer for this content.
func WithTokenizer(tokenizer Tokenizer) ContentOption {
	return func(c *Content) { c.tokenizer = tokenizer }
}

// WithFont sets the font of a Content object.
func WithFont(font font.Face) ContentOption {
	return func(c *Content) {
		if c.style == nil {
			c.style = &Style{}
		}
		c.style.font = font
	}
}

// WithFontColor sets the font color of a Content object.
func WithFontColor(col color.Color) ContentOption {
	return func(c *Content) {
		if c.style == nil {
			c.style = &Style{}
		}
		c.style.FontDrawerSrc = image.NewUniform(col)
	}
}

// WithFontImage sets the font image of a Content object.
func WithFontImage(i image.Image) ContentOption {
	return func(c *Content) {
		if c.style == nil {
			c.style = &Style{}
		}
		c.style.FontDrawerSrc = i
	}
}

// WithAlignment sets the vertical alignment of a Content object.
func WithAlignment(a BaselineAlignment) ContentOption {
	return func(c *Content) {
		if c.style == nil {
			c.style = &Style{}
		}
		c.style.Alignment = a
	}
}

// WithHorizontalAlignment sets the horizontal alignment of a Content object.
func WithHorizontalAlignment(a HorizontalAlignment) ContentOption {
	return func(c *Content) {
		if c.style == nil {
			c.style = &Style{}
		}
		c.style.HorizontalAlignment = a
	}
}

// WithBackgroundColor sets the background color of a Content object.
func WithBackgroundColor(col color.Color) ContentOption {
	return func(c *Content) {
		if c.style == nil {
			c.style = &Style{}
		}
		c.style.BackgroundColor = image.NewUniform(col)
	}
}

// WithPadding sets the padding of a Content object.
func WithPadding(p fixed.Rectangle26_6) ContentOption {
	return func(c *Content) {
		if c.style == nil {
			c.style = NewStyle()
		}
		c.style.Padding = p
	}
}

// WithMargin sets the margin of a Content object.
func WithMargin(m fixed.Rectangle26_6) ContentOption {
	return func(c *Content) {
		if c.style == nil {
			c.style = NewStyle()
		}
		c.style.Margin = m
	}
}

// WithBackendImage sets the background image of a Content object.
func WithBackendImage(i image.Image) ContentOption {
	return func(c *Content) {
		if c.style == nil {
			c.style = NewStyle()
		}
		c.style.BackgroundColor = i
	}
}

// WithID sets the ID of a Content object.
func WithID(id interface{}) ContentOption {
	return func(c *Content) {
		c.id = id
	}
}

// ID returns the ID of the content
func (c *Content) ID() interface{} {
	return c.id
}

// WithFixedBackground sets whether the background is "fixed" (global coordinates)
func WithFixedBackground(fixed bool) ContentOption {
	return func(c *Content) {
		if c.style == nil {
			c.style = NewStyle()
		}
		c.style.FixedBackground = fixed
	}
}

// WithImageScale sets the scale of an image Content object.
func WithImageScale(s float64) ContentOption {
	return func(c *Content) {
		c.imageScale = s
	}
}

// WithDecorators adds decorators to the content
func WithDecorators(ds ...func(Box) Box) ContentOption {
	return func(c *Content) {
		c.decorators = append(c.decorators, ds...)
	}
}

// NewContainerContent creates a new container Content object.
func NewContainerContent(children []*Content, opts ...ContentOption) *Content {
	c := &Content{
		children: children,
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}
