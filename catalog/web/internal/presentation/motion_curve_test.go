package presentation

import (
	"math"
	"strings"
	"testing"
)

func TestBuildMotionCurve(t *testing.T) {
	if got := BuildMotionCurve(0, 800); got != nil {
		t.Fatalf("expected nil for zero damping, got %+v", got)
	}
	if got := BuildMotionCurve(0.6, -10); got != nil {
		t.Fatalf("expected nil for negative stiffness, got %+v", got)
	}

	expressive := BuildMotionCurve(0.6, 800)
	if expressive == nil {
		t.Fatal("expected non-nil expressive spring curve")
	}
	if expressive.TargetY != "14" || !strings.HasPrefix(expressive.Path, "M6.0 40.0") || !strings.HasSuffix(expressive.Path, "L90.0 14.0") {
		t.Fatalf("unexpected expressive path geometry: %+v", expressive)
	}
	// Underdamped damping=0.6 overshoots above TargetY=14 (smaller SVG y).
	samples, _ := springSamples(0.6, 800)
	peak := 0.0
	for _, v := range samples {
		if v > peak {
			peak = v
		}
	}
	if math.Abs(peak-1.095) > 0.02 {
		t.Fatalf("unexpected underdamped peak for (0.6, 800): got %.4f, want ~1.095", peak)
	}

	standard := BuildMotionCurve(0.9, 1400)
	if standard == nil || standard.Path == expressive.Path {
		t.Fatalf("expected standard curve to differ from expressive curve: std=%+v exp=%+v", standard, expressive)
	}
	if standard.DurationMs <= 0 || expressive.DurationMs <= standard.DurationMs {
		t.Fatalf("unexpected durations: standard=%d expressive=%d", standard.DurationMs, expressive.DurationMs)
	}
}
