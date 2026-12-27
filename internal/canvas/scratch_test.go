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
		f32.Pt(48, 6),
	}
	if scratchGesture(points) {
		t.Fatal("straight pen stroke must not trigger scratch erase")
	}
}

func TestSetZoomPercentClampsToCanvasRange(t *testing.T) {
	c := &Canvas{}
	c.SetZoomPercent(150)
	if c.zoomTarget != 1.5 {
		t.Fatalf("zoom target = %v, want 1.5", c.zoomTarget)
	}
	c.SetZoomPercent(900)
	if c.zoomTarget != maxZoom {
		t.Fatalf("zoom target = %v, want %v", c.zoomTarget, maxZoom)
	}
}
