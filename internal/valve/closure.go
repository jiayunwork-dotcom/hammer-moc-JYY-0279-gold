package valve

import (
	"math"
)

type ClosureCurve struct {
	Law    OpeningLaw
	Points []CurvePoint
}

type CurvePoint struct {
	T float64
	Opening float64
}

func (v Valve) OpeningSequence(n int) []CurvePoint {
	if n < 2 {
		n = 2
	}
	pts := make([]CurvePoint, n)
	for i := 0; i < n; i++ {
		t := float64(i) * v.CloseTime / float64(n-1)
		pts[i] = CurvePoint{T: t, Opening: v.OpeningAt(t)}
	}
	return pts
}

func (v Valve) ClosingSpeed() float64 {
	if v.CloseTime <= 0 {
		return math.Inf(1)
	}
	return v.InitialOpening / v.CloseTime
}

func (v Valve) HalfCloseTime() float64 {
	if v.InitialOpening <= 0 {
		return 0
	}
	return v.CloseTime / 2
}

func (v Valve) OpeningAtFraction(frac float64) float64 {
	return v.OpeningAt(frac * v.CloseTime)
}

func (v Valve) IsPartiallyOpen(t float64) bool {
	o := v.OpeningAt(t)
	return o > 0 && o < v.InitialOpening
}

func (v Valve) VelocityReduction(t, v0 float64) float64 {
	return v0 * (1 - v.OpeningAt(t))
}

func (v Valve) CumulativeCloseFraction(t float64) float64 {
	return 1 - v.OpeningAt(t)
}

func (v Valve) EffectiveOrificeArea(opening, area float64) float64 {
	return v.DischargeCoefficient(opening) * area
}

func TwoStageCurve(closeTime float64) ClosureCurve {
	v, _ := New(closeTime)
	n := 20
	pts := make([]CurvePoint, n)
	for i := 0; i < n; i++ {
		t := float64(i) * closeTime / float64(n-1)
		pts[i] = CurvePoint{T: t, Opening: v.OpeningTwoStage(t)}
	}
	return ClosureCurve{Law: TwoStage, Points: pts}
}

func LinearCurve(closeTime float64) ClosureCurve {
	v, _ := New(closeTime)
	n := 20
	pts := make([]CurvePoint, n)
	for i := 0; i < n; i++ {
		t := float64(i) * closeTime / float64(n-1)
		pts[i] = CurvePoint{T: t, Opening: v.OpeningLinear(t)}
	}
	return ClosureCurve{Law: Linear, Points: pts}
}

func (c ClosureCurve) MonotonicDecreasing() bool {
	prev := math.Inf(1)
	for _, p := range c.Points {
		if p.Opening > prev {
			return false
		}
		prev = p.Opening
	}
	return true
}

func (c ClosureCurve) EndsClosed() bool {
	if len(c.Points) == 0 {
		return false
	}
	return c.Points[len(c.Points)-1].Opening == 0
}
