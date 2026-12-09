package wordwrap

import (
	"image"
	"image/color"
	"testing"
)

func TestTiledImage(t *testing.T) {
	t.Run("Zero width or height bounds", func(t *testing.T) {
		testCases := []struct {
			name string
			rect image.Rectangle
		}{
			{"0x0", image.Rect(0, 0, 0, 0)},
			{"0xN", image.Rect(0, 0, 0, 10)},
			{"Nx0", image.Rect(0, 0, 10, 0)},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				emptyImg := image.NewRGBA(tc.rect)
				tiled := Tiled(emptyImg)

				// This should not panic
				c := tiled.At(0, 0)
				_, _, _, a := c.RGBA()
				if a != 0 {
					t.Errorf("Expected transparent color, got %v", c)
				}
			})
		}
	})

	t.Run("Tiling behavior", func(t *testing.T) {
		// Create a 10x10 image with origin at (5, 5)
		// Bounds are Min: (5,5), Max: (15,15)
		img := image.NewRGBA(image.Rect(5, 5, 15, 15))

		// Set distinct colors at known locations within the source image bounds
		// (5,5) is the top-left of the source image
		img.Set(5, 5, color.RGBA{255, 0, 0, 255}) // Red
		// (14,14) is the bottom-right of the source image
		img.Set(14, 14, color.RGBA{0, 255, 0, 255}) // Green

		tiled := Tiled(img)

		testCases := []struct {
			name     string
			query    image.Point
			expected color.Color
		}{
			{
				name:     "Within bounds top-left maps to top-left",
				query:    image.Point{5, 5},
				expected: color.RGBA{255, 0, 0, 255},
			},
			{
				name:     "Within bounds bottom-right maps to bottom-right",
				query:    image.Point{14, 14},
				expected: color.RGBA{0, 255, 0, 255},
			},
			{
				name: "Negative coordinates map to correct modulo",
				// x = -5. (-5 - 5) % 10 = -10 % 10 = 0. + 5 = 5.
				// y = -5. (-5 - 5) % 10 = -10 % 10 = 0. + 5 = 5.
				query:    image.Point{-5, -5},
				expected: color.RGBA{255, 0, 0, 255},
			},
			{
				name: "Origin query (0,0) maps to center of image",
				// x = 0. (0 - 5) % 10 = -5. -5 < 0 -> 5. 5 + 5 = 10.
				// y = 0. (0 - 5) % 10 = -5. -5 < 0 -> 5. 5 + 5 = 10.
				query:    image.Point{0, 0},
				expected: color.RGBA{0, 0, 0, 0}, // Transparent, since (10,10) was not set.
			},
			{
				name: "Query right before origin maps to bottom-right",
				// x = 4. (4 - 5) % 10 = -1. -1 < 0 -> 9. 9 + 5 = 14.
				// y = 4. (4 - 5) % 10 = -1. -1 < 0 -> 9. 9 + 5 = 14.
				query:    image.Point{4, 4},
				expected: color.RGBA{0, 255, 0, 255},
			},
			{
				name: "Query far outside bounds",
				// x = 25. (25 - 5) % 10 = 20 % 10 = 0. + 5 = 5.
				// y = 25. (25 - 5) % 10 = 20 % 10 = 0. + 5 = 5.
				query:    image.Point{25, 25},
				expected: color.RGBA{255, 0, 0, 255},
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				got := tiled.At(tc.query.X, tc.query.Y)

				gr, gg, gb, ga := got.RGBA()
				er, eg, eb, ea := tc.expected.RGBA()

				if gr != er || gg != eg || gb != eb || ga != ea {
					t.Errorf("At(%d, %d) = %v; want %v", tc.query.X, tc.query.Y, got, tc.expected)
				}
			})
		}
	})
}

func TestDrawOptionComposition(t *testing.T) {
	t.Run("SourceImageMapper composes in registration order", func(t *testing.T) {
		var order []string
		m1 := SourceImageMapper(func(img image.Image) image.Image {
			order = append(order, "m1")
			return img
		})
		m2 := SourceImageMapper(func(img image.Image) image.Image {
			order = append(order, "m2")
			return image.NewUniform(color.RGBA{R: 10, G: 20, B: 30, A: 255})
		})
		m3 := SourceImageMapper(func(img image.Image) image.Image {
			order = append(order, "m3")
			r, _, _, _ := img.At(0, 0).RGBA()
			return image.NewUniform(color.RGBA{R: uint8(r >> 8), G: 99, B: 30, A: 255})
		})

		dc := NewDrawConfig(m1, m2, m3)
		out := dc.SourceImageMapper(image.Black)

		if len(order) != 3 || order[0] != "m1" || order[1] != "m2" || order[2] != "m3" {
			t.Fatalf("composition order = %v, want [m1 m2 m3]", order)
		}
		r, g, b, a := out.At(0, 0).RGBA()
		if r>>8 != 10 || g>>8 != 99 || b>>8 != 30 || a>>8 != 255 {
			t.Fatalf("composed image color = (%d,%d,%d,%d), want (10,99,30,255)", r>>8, g>>8, b>>8, a>>8)
		}
	})

	t.Run("BoxRecorder composes all callbacks with stats", func(t *testing.T) {
		var log1, log2, log3 []int
		r1 := BoxRecorder(func(b Box, min, max image.Point, bps *BoxPositionStats) {
			log1 = append(log1, bps.PageBoxOffset)
		})
		r2 := BoxRecorder(func(b Box, min, max image.Point, bps *BoxPositionStats) {
			log2 = append(log2, bps.WordOffset)
		})
		r3 := BoxRecorder(func(b Box, min, max image.Point, bps *BoxPositionStats) {
			log3 = append(log3, bps.NumberInLine)
		})

		dc := NewDrawConfig(r1, r2, r3)
		lps := &LinePositionStats{LineNumber: 1, PageBoxOffset: 4, WordOffset: 2, PageNumber: 0}
		bps := lps.BoxPositionStats(3)
		dc.BoxRecorder(nil, image.Pt(1, 2), image.Pt(5, 6), bps)

		if len(log1) != 1 || log1[0] != 7 {
			t.Fatalf("r1 recorded %v, want [7]", log1)
		}
		if len(log2) != 1 || log2[0] != 5 {
			t.Fatalf("r2 recorded %v, want [5]", log2)
		}
		if len(log3) != 1 || log3[0] != 3 {
			t.Fatalf("r3 recorded %v, want [3]", log3)
		}
	})

	t.Run("BoxDrawMap composes transformations in registration order", func(t *testing.T) {
		var order []string
		b1 := BoxDrawMap(func(b Box, _ *DrawConfig, _ *BoxPositionStats) Box {
			order = append(order, "b1")
			return b
		})
		b2 := BoxDrawMap(func(b Box, _ *DrawConfig, _ *BoxPositionStats) Box {
			order = append(order, "b2")
			return &LineBreakBox{}
		})
		b3 := BoxDrawMap(func(b Box, _ *DrawConfig, _ *BoxPositionStats) Box {
			order = append(order, "b3")
			if b == nil {
				t.Fatalf("expected non-nil box from b2")
			}
			return b
		})

		dc := NewDrawConfig(b1, b2, b3)
		initial := &IDBox{id: "initial"}
		res := dc.ApplyMap(initial, &BoxPositionStats{LinePositionStats: &LinePositionStats{}})

		if len(order) != 3 || order[0] != "b1" || order[1] != "b2" || order[2] != "b3" {
			t.Fatalf("composition order = %v, want [b1 b2 b3]", order)
		}
		if _, ok := res.(*LineBreakBox); !ok {
			t.Fatalf("result type = %T, want *LineBreakBox", res)
		}
	})

	t.Run("Nil DrawOption and nil typed callbacks do not panic", func(t *testing.T) {
		var nilMapper SourceImageMapper
		var nilRecorder BoxRecorder
		var nilDrawMap BoxDrawMap
		dc := NewDrawConfig(nil, nilMapper, nilRecorder, nilDrawMap)
		if dc.SourceImageMapper != nil || dc.BoxRecorder != nil || dc.BoxDrawMap != nil {
			t.Fatalf("expected nil callbacks in empty DrawConfig")
		}
	})
}
