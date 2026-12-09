package wordwrap_test

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"reflect"
	"testing"

	"github.com/arran4/golang-wordwrap"
	"golang.org/x/image/font/basicfont"
)

type revealUntil struct {
	lastVisible int
}

func (opt revealUntil) Apply(config *wordwrap.DrawConfig) {
	wordwrap.BoxDrawMap(func(box wordwrap.Box, _ *wordwrap.DrawConfig, stats *wordwrap.BoxPositionStats) wordwrap.Box {
		if stats.NumberInLine > opt.lastVisible {
			return nil
		}
		return box
	}).Apply(config)
}

func TestDrawLineSuppressionPreservesLayout(t *testing.T) {
	wrapper := wordwrap.NewSimpleWrapper([]*wordwrap.Content{wordwrap.NewContent("A B C")}, basicfont.Face7x13)
	bounds := image.Rect(17, 31, 52, 44)
	lines, _, err := wrapper.TextToRect(bounds)
	if err != nil || len(lines) != 1 {
		t.Fatalf("TextToRect returned %d lines, err = %v", len(lines), err)
	}
	line := lines[0]

	for _, lastVisible := range []int{2, 4} {
		mapped := make([]int, 0, 5)
		var records []int
		actual := image.NewRGBA(bounds)
		err := line.DrawLine(actual,
			revealUntil{lastVisible},
			wordwrap.BoxDrawMap(nil),
			wordwrap.BoxDrawMap(func(box wordwrap.Box, _ *wordwrap.DrawConfig, stats *wordwrap.BoxPositionStats) wordwrap.Box {
				mapped = append(mapped, stats.NumberInLine)
				if box.TextValue() == "B" {
					return nil
				}
				return box
			}),
			wordwrap.BoxRecorder(func(_ wordwrap.Box, min, max image.Point, stats *wordwrap.BoxPositionStats) {
				records = append(records, stats.NumberInLine)
				wantMin := image.Pt(bounds.Min.X+7*stats.NumberInLine, bounds.Min.Y)
				wantMax := image.Pt(wantMin.X+7, bounds.Max.Y)
				if min != wantMin || max != wantMax || stats.WordOffset != stats.NumberInLine {
					t.Errorf("box %d recorded at %v–%v with word offset %d, want %v–%v",
						stats.NumberInLine, min, max, stats.WordOffset, wantMin, wantMax)
				}
			}),
			wordwrap.BoxRecorder(func(_ wordwrap.Box, _, _ image.Point, stats *wordwrap.BoxPositionStats) {
				records = append(records, -1-stats.NumberInLine)
			}),
		)
		if err != nil {
			t.Fatal(err)
		}
		wantMapped := []int{0, 1, 2, 3, 4}
		if !reflect.DeepEqual(mapped, wantMapped[:lastVisible+1]) {
			t.Errorf("last visible %d: mapper called for %v, want %v", lastVisible, mapped, wantMapped[:lastVisible+1])
		}
		wantRecords := []int{0, -1, 1, -2, 3, -4, 4, -5}
		if lastVisible == 2 {
			wantRecords = wantRecords[:4]
		}
		if !reflect.DeepEqual(records, wantRecords) {
			t.Errorf("last visible %d: recorder calls = %v, want %v", lastVisible, records, wantRecords)
		}

		expected := image.NewRGBA(bounds)
		if err := line.DrawLine(expected); err != nil {
			t.Fatal(err)
		}
		for _, boxIndex := range []int{2, 3, 4} {
			if boxIndex == 2 || boxIndex > lastVisible {
				x := bounds.Min.X + boxIndex*7
				draw.Draw(expected, image.Rect(x, bounds.Min.Y, x+7, bounds.Max.Y), image.NewUniform(color.Transparent), image.Point{}, draw.Src)
			}
		}
		if !bytes.Equal(actual.Pix, expected.Pix) {
			t.Errorf("last visible %d: suppression changed pixels outside the suppressed slots", lastVisible)
		}
	}
}
