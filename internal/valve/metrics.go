package valve

import "math"

type Metrics struct {
	OpenAtQuarter   float64
	OpenAtHalf      float64
	OpenAtThreeQ    float64
	TimeToZero      float64
}

func (v Valve) Metrics() Metrics {
	tq := v.CloseTime * 0.25
	th := v.CloseTime * 0.5
	tt := v.CloseTime * 0.75
	return Metrics{
		OpenAtQuarter: v.OpeningAt(tq),
		OpenAtHalf:    v.OpeningAt(th),
		OpenAtThreeQ:  v.OpeningAt(tt),
		TimeToZero:    v.CloseTime,
	}
}

func (m Metrics) Monotonic() bool {
	return m.OpenAtQuarter >= m.OpenAtHalf && m.OpenAtHalf >= m.OpenAtThreeQ
}

func (m Metrics) HalfByMidpoint() bool {
	return m.OpenAtHalf <= 0.5
}

func (v Valve) Smoothness(t float64) float64 {
	dt := 1e-6
	a := v.OpeningAt(t)
	b := v.OpeningAt(t + dt)
	if dt <= 0 {
		return 0
	}
	return (b - a) / dt
}

func (v Valve) IntegralOfSquare(t float64) float64 {
	if t <= 0 {
		return 0
	}
	n := 200
	step := t / float64(n)
	sum := 0.0
	for i := 0; i < n; i++ {
		o := v.OpeningAt(float64(i)*step + step/2)
		sum += o * o * step
	}
	return sum
}

func (v Valve) OpeningGap(a, b float64) float64 {
	return math.Abs(v.OpeningAt(a) - v.OpeningAt(b))
}

func (v Valve) CompareWith(other Valve, t float64) float64 {
	return math.Abs(v.OpeningAt(t) - other.OpeningAt(t))
}

func (v Valve) ClosesBefore(t float64) bool {
	return v.OpeningAt(t) <= 0
}

func (v Valve) Opens() float64 {
	return v.InitialOpening
}
