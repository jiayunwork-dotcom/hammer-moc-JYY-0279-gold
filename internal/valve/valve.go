package valve

import (
	"errors"
	"math"
)

var ErrNegativeCloseTime = errors.New("valve: close time must be non-negative")

type Valve struct {
	CloseTime      float64
	InitialOpening float64
	MaxSteps       int
}

type OpeningLaw int

const (
	Linear OpeningLaw = iota
	TwoStage
)

func New(closeTime float64) (Valve, error) {
	if closeTime < 0 {
		return Valve{}, ErrNegativeCloseTime
	}
	return Valve{CloseTime: closeTime, InitialOpening: 1, MaxSteps: 100000}, nil
}

func WithOpening(closeTime, initialOpening float64) (Valve, error) {
	if closeTime < 0 {
		return Valve{}, ErrNegativeCloseTime
	}
	if initialOpening < 0 || initialOpening > 1 {
		return Valve{}, errors.New("valve: initial opening must be in [0,1]")
	}
	return Valve{CloseTime: closeTime, InitialOpening: initialOpening, MaxSteps: 100000}, nil
}

func (v Valve) OpeningAt(t float64) float64 {
	return applyOpening(v, t)
}

func (v Valve) OpeningLinear(t float64) float64 {
	if v.CloseTime <= 0 {
		if t <= 0 {
			return v.InitialOpening
		}
		return 0
	}
	if t >= v.CloseTime {
		return 0
	}
	return v.InitialOpening * (1 - t/v.CloseTime)
}

func (v Valve) OpeningTwoStage(t float64) float64 {
	if v.CloseTime <= 0 {
		return 0
	}
	half := v.CloseTime / 2
	if t >= v.CloseTime {
		return 0
	}
	if t < half {
		return 1 - 0.8*t/half
	}
	return 0.2 - 0.2*(t-half)/half
}

func (v Valve) DischargeCoefficient(opening float64) float64 {
	if opening < 0 {
		return 0
	}
	return math.Sqrt(math.Max(opening, 0))
}

func (v Valve) IsClosed(t float64) bool {
	return v.OpeningAt(t) <= 0
}

func (v Valve) CloseFraction(t float64) float64 {
	return 1 - v.OpeningAt(t)
}

func (v Valve) VelocityAt(t, v0 float64) float64 {
	return v0 * v.OpeningAt(t)
}

func (v Valve) ClosureRate(v0, closeTime float64) float64 {
	if closeTime <= 0 {
		return 0
	}
	return v0 / closeTime
}

func (v Valve) CheckedCloseTime() float64 {
	if v.CloseTime < 0 {
		return 0
	}
	return v.CloseTime
}
