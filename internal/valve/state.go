package valve

import (
	"errors"
	"math"
)

var ErrInvalidOpening = errors.New("valve: opening must be in [0,1]")

type ValveState struct {
	Opening float64
	FlowCoeff float64
	Velocity float64
	Head     float64
}

func (v Valve) StateAt(t, v0, g float64) ValveState {
	o := v.OpeningAt(t)
	cd := v.DischargeCoefficient(o)
	return ValveState{
		Opening:   o,
		FlowCoeff: cd,
		Velocity:  v0 * o,
		Head:      velocityToHead(v0*o, cd, g),
	}
}

func velocityToHead(v, cd, g float64) float64 {
	if cd <= 0 {
		return 0
	}
	return v * v / (2 * g * cd * cd)
}

func (v Valve) MaxOpening() float64 {
	return v.InitialOpening
}

func (v Valve) TimeToHalfClose() float64 {
	if v.CloseTime <= 0 {
		return 0
	}
	return v.CloseTime / 2
}

func (v Valve) OpeningDerivative(t float64) float64 {
	if v.CloseTime <= 0 {
		return 0
	}
	if t >= v.CloseTime {
		return 0
	}
	return -v.InitialOpening / v.CloseTime
}

func (v Valve) CheckOpening(o float64) error {
	if o < 0 || o > 1 {
		return ErrInvalidOpening
	}
	return nil
}

func (v Valve) ReboilOpening(t float64) float64 {
	o := v.OpeningAt(t)
	if o < 0.05 {
		return 0.05
	}
	return o
}

func (v Valve) FractionClosed(t float64) float64 {
	return 1 - v.OpeningAt(t)
}

func (v Valve) OpenDurationUntil(t, threshold float64) float64 {
	if t < 0 {
		return 0
	}
	// how long the opening stays above threshold
	if v.CloseTime <= 0 {
		return 0
	}
	tt := v.CloseTime * (1 - threshold)
	if t < tt {
		return t
	}
	return tt
}

func (v Valve) IntegralOpening(t float64) float64 {
	// trapezoidal integral of opening from 0 to t
	if t <= 0 {
		return 0
	}
	n := 400
	if t < v.CloseTime {
		step := t / float64(n)
		sum := 0.0
		for i := 0; i < n; i++ {
			a := float64(i) * step
			b := a + step
			sum += (v.OpeningAt(a) + v.OpeningAt(b)) / 2 * step
		}
		return sum
	}
	// fully closed after close time
	full := v.CloseTime
	step := full / float64(n)
	sum := 0.0
	for i := 0; i < n; i++ {
		a := float64(i) * step
		b := a + step
		sum += (v.OpeningAt(a) + v.OpeningAt(b)) / 2 * step
	}
	return sum
}

func MaxOpeningRatio(a, b Valve) float64 {
	return math.Max(a.InitialOpening, b.InitialOpening)
}
