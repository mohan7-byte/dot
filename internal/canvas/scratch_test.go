package canvas

import (
	"testing"

	"gioui.org/f32"
)

func TestScratchGestureRecognisesSustainedBackAndForth(t *testing.T) {
	points := []f32.Point{
		f32.Pt(0, 0), f32.Pt(16, 0), f32.Pt(0, 4),
		f32.Pt(16, 8), f32.Pt(0, 12), f32.Pt(16, 16),
		f32.Pt(0, 20), f32.Pt(16, 24), f32.Pt(0, 28),
		f32.Pt(16, 32), f32.Pt(0, 36), f32.Pt(16, 40),
	}
	if !scratchGesture(points) {
		t.Fatal("sustained five-plus reversal scribble should trigger scratch erase")
	}
}

func TestScratchGestureDoesNotRecogniseStraightWriting(t *testing.T) {
	points := []f32.Point{
		f32.Pt(0, 0), f32.Pt(8, 1), f32.Pt(16, 2),
		f32.Pt(24, 3), f32.Pt(32, 4), f32.Pt(40, 5),
		f32.Pt(48, 6), f32.Pt(56, 7), f32.Pt(64, 8),
		f32.Pt(72, 9), f32.Pt(80, 10), f32.Pt(88, 11),
	}
	if scratchGesture(points) {
		t.Fatal("straight pen stroke must not trigger scratch erase")
	}
}

func TestScratchGestureDoesNotRecogniseHandwrittenW(t *testing.T) {
	// Sample a complete W densely, as a real stylus would. It has enough
	// points and path length, but only three strong direction reversals.
	corners := []f32.Point{
		f32.Pt(0, 0), f32.Pt(10, 20), f32.Pt(20, 0),
		f32.Pt(30, 20), f32.Pt(40, 0),
	}
	var points []f32.Point
	for i := 0; i < len(corners)-1; i++ {
		a, b := corners[i], corners[i+1]
		steps := int(hypot(b.Sub(a)) / 2)
		for j := 0; j < steps; j++ {
			points = append(points, a.Add(b.Sub(a).Mul(float32(j)/float32(steps))))
		}
	}
	points = append(points, corners[len(corners)-1])
	if scratchGesture(points) {
		t.Fatal("ordinary handwritten W must not trigger scratch erase")
	}
}
