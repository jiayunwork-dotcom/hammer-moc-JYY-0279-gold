package moc

import (
	"math"

	"hammer-moc/internal/pipe"
)

type PeakInfo struct {
	Head     float64
	Time     float64
	Periods  float64
}

func FirstPeak(r SimResult) PeakInfo {
	if len(r.ValveHead) < 2 {
		return PeakInfo{}
	}
	base := r.ValveHead[0]
	peak := base
	peakIdx := 0
	for i, h := range r.ValveHead {
		if h > peak {
			peak = h
			peakIdx = i
		}
	}
	return PeakInfo{
		Head:    peak,
		Time:    r.Time[peakIdx],
		Periods: TimeInPeriods(r.Time[peakIdx], r.PipePeriod),
	}
}

func TimeInPeriods(t, period float64) float64 {
	if period <= 0 {
		return 0
	}
	return t / period
}

func Undershoot(r SimResult) float64 {
	min := r.ValveHead[0]
	for _, h := range r.ValveHead {
		if h < min {
			min = h
		}
	}
	return min
}

func OvershootRatio(r SimResult) float64 {
	base := r.ValveHead[0]
	if base <= 0 {
		return 0
	}
	return r.PeakValveHead / base
}

func HeadEnvelopeWidth(r SimResult) float64 {
	mx, mn := EnvelopeHeads(r)
	top := math.Inf(-1)
	bot := math.Inf(1)
	for i := range mx {
		if mx[i] > top {
			top = mx[i]
		}
		if mn[i] < bot {
			bot = mn[i]
		}
	}
	return top - bot
}

func VelocityEnvelope(r SimResult) (float64, float64) {
	maxV := math.Inf(-1)
	minV := math.Inf(1)
	for _, st := range r.States {
		for _, v := range st.V {
			if v > maxV {
				maxV = v
			}
			if v < minV {
				minV = v
			}
		}
	}
	return maxV, minV
}

func MaxPositiveVelocity(r SimResult) float64 {
	mx, _ := VelocityEnvelope(r)
	return mx
}

func MaxNegativeVelocity(r SimResult) float64 {
	_, mn := VelocityEnvelope(r)
	return mn
}

func ReservoirCheck(p pipe.Pipe, h float64) bool {
	return h >= 0
}

func PeriodDrift(r SimResult, expected float64) float64 {
	if r.SecondPeakTime <= 0 {
		return 0
	}
	return r.SecondPeakTime - expected
}

func (r SimResult) ValveHeadAt(idx int) (float64, bool) {
	if idx < 0 || idx >= len(r.ValveHead) {
		return 0, false
	}
	return r.ValveHead[idx], true
}

func (r SimResult) TimeAt(idx int) (float64, bool) {
	if idx < 0 || idx >= len(r.Time) {
		return 0, false
	}
	return r.Time[idx], true
}

func HeadMean(r SimResult) float64 {
	sum := 0.0
	for _, h := range r.ValveHead {
		sum += h
	}
	if len(r.ValveHead) == 0 {
		return 0
	}
	return sum / float64(len(r.ValveHead))
}
