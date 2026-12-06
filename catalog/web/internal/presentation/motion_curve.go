package presentation

import (
	"fmt"
	"math"
	"strings"
)

// MotionCurvePreview holds a plotted SVG spring response for a motionReference token.
type MotionCurvePreview struct {
	Damping    float64
	Stiffness  float64
	DurationMs int
	Path       string
	TargetY    string
}

func springValueAt(damping, stiffness, t float64) float64 {
	omega := math.Sqrt(stiffness)
	const x0 = -1.0 // from=0, to=1 -> x = from - to = -1
	if damping < 1 {
		decay := damping * omega
		freq := omega * math.Sqrt(1-damping*damping)
		b := (decay * x0) / freq
		envelope := math.Exp(-decay * t)
		return 1 + envelope*(x0*math.Cos(freq*t)+b*math.Sin(freq*t))
	}
	if damping == 1 {
		b := omega * x0
		return 1 + math.Exp(-omega*t)*(x0+b*t)
	}
	root := math.Sqrt(damping*damping - 1)
	a := -omega * (damping - root)
	b := -omega * (damping + root)
	c := (-b * x0) / (a - b)
	d := x0 - c
	return 1 + c*math.Exp(a*t) + d*math.Exp(b*t)
}

// springSamples mirrors forge/components/helpers/springs.ts springFrames at 60fps.
func springSamples(damping, stiffness float64) ([]float64, int) {
	samples := []float64{0}
	for i := 1; i <= 600; i++ {
		v := springValueAt(damping, stiffness, float64(i)/60.0)
		samples = append(samples, v)
		if i > 2 && math.Abs(1-v) < 0.001 && math.Abs(v-samples[i-1]) < 0.001 {
			break
		}
	}
	samples[len(samples)-1] = 1
	durationMs := int(math.Round(float64(len(samples)-1) * 1000.0 / 60.0))
	return samples, durationMs
}

// BuildMotionCurve generates an SVG path (viewBox 0 0 96 48) from physical spring parameters.
// Returns nil when damping or stiffness is non-positive or non-finite.
func BuildMotionCurve(damping, stiffness float64) *MotionCurvePreview {
	if !(damping > 0) || !(stiffness > 0) || math.IsNaN(damping) || math.IsNaN(stiffness) || math.IsInf(damping, 0) || math.IsInf(stiffness, 0) {
		return nil
	}
	samples, durationMs := springSamples(damping, stiffness)
	if len(samples) < 2 {
		return nil
	}

	const (
		x0     = 6.0
		x1     = 90.0
		y0     = 40.0
		y1     = 14.0
		yScale = y0 - y1
	)

	// Downsample smoothly to <= 33 points when a very slow spring has more frames.
	maxPoints := 33
	count := len(samples)
	step := 1
	if count > maxPoints {
		step = (count + maxPoints - 2) / (maxPoints - 1)
	}

	var indices []int
	for i := 0; i < count-1; i += step {
		indices = append(indices, i)
	}
	indices = append(indices, count-1)

	var path strings.Builder
	denom := float64(count - 1)
	for pos, idx := range indices {
		x := x0 + (x1-x0)*(float64(idx)/denom)
		y := y0 - yScale*samples[idx]
		if y < 2 {
			y = 2
		} else if y > 46 {
			y = 46
		}
		if pos == 0 {
			fmt.Fprintf(&path, "M%.1f %.1f", x, y)
		} else {
			fmt.Fprintf(&path, "L%.1f %.1f", x, y)
		}
	}

	return &MotionCurvePreview{
		Damping:    damping,
		Stiffness:  stiffness,
		DurationMs: durationMs,
		Path:       path.String(),
		TargetY:    fmt.Sprintf("%.0f", y1),
	}
}
