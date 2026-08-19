package pipe

import (
	"errors"
)

var ErrInconsistentSection = errors.New("pipe: inconsistent section data")

type VelocityProfile struct {
	Positions []float64
	Velocities []float64
}

func SteadyVelocity(h0, hLoss, gravity float64) float64 {
	if gravity <= 0 {
		return 0
	}
	dh := h0 - hLoss
	if dh < 0 {
		return 0
	}
	return sqrt2g(dh)
}

func sqrt2g(h float64) float64 {
	return sqrt(2 * 9.81 * h)
}

func sqrt(v float64) float64 {
	if v < 0 {
		return 0
	}
	x := v
	if x == 0 {
		return 0
	}
	guess := x / 2
	for i := 0; i < 60; i++ {
		next := (guess + x/guess) / 2
		if next == guess {
			return next
		}
		guess = next
	}
	return guess
}

func HeadLossTotal(f, l, d, v, g float64) float64 {
	if d <= 0 || g <= 0 {
		return 0
	}
	return f * l / d * v * v / (2 * g)
}

func HydraulicGradient(headLoss, length float64) float64 {
	if length <= 0 {
		return 0
	}
	return headLoss / length
}

func FlowFromVelocity(v, diameter float64) float64 {
	if diameter <= 0 {
		return 0
	}
	return v * math_Pi() * diameter * diameter / 4
}

func math_Pi() float64 {
	return 3.14159265358979323846
}

func VelocityFromFlow(q, diameter float64) float64 {
	if diameter <= 0 {
		return 0
	}
	return q / (math_Pi() * diameter * diameter / 4)
}

func CheckMonotone(xs []float64) bool {
	for i := 1; i < len(xs); i++ {
		if xs[i] > xs[i-1] {
			return false
		}
	}
	return true
}

func Clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func Abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}
