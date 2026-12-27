package canvas

import (
	"testing"

	"gioui.org/f32"
)

func TestScratchGestureRecognisesCompactBackAndForth(t *testing.T) {
	points := []f32.Point{
		f32.Pt(0, 0), f32.Pt(15, 0), f32.Pt(0, 4),
		f32.Pt(15, 8), f32.Pt(0, 12), f32.Pt(15, 16),
		f32.Pt(0, 20),
	}
	if !scratchGesture(points) {
		t.Fatal("expected compact back-and-forth scribble to trigger scratch erase")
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
	// A typical W has only a few direction changes and a shorter path.
	points := []f32.Point{
		f32.Pt(0, 0), f32.Pt(8, 18), f32.Pt(16, 0),
		f32.Pt(24, 18), f32.Pt(32, 0),
	}
	if scratchGesture(points) {
		t.Fatal("ordinary handwritten W must not trigger scratch erase")
	}
}

func TestScratchGestureNeedsSustainedBackAndForth(t *testing.T) {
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
