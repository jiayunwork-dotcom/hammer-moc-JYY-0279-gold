package moc

import (
	"math"

	"hammer-moc/internal/pipe"
)

type Profile struct {
	Time       float64
	Positions  []float64
	Heads      []float64
	Velocities []float64
}

func Positions(dx float64, n int) []float64 {
	pos := make([]float64, n)
	for i := range pos {
		pos[i] = float64(i) * dx
	}
	return pos
}

func SnapshotAt(r SimResult, idx int, dx float64) Profile {
	if idx < 0 || idx >= len(r.States) {
		return Profile{}
	}
	st := r.States[idx]
	n := len(st.H)
	return Profile{
		Time:       r.Time[idx],
		Positions:  Positions(dx, n),
		Heads:      cloneF(st.H),
		Velocities: cloneF(st.V),
	}
}

func EnvelopeHeads(r SimResult) (maxHead, minHead []float64) {
	n := len(r.States[0].H)
	maxHead = make([]float64, n)
	minHead = make([]float64, n)
	for i := range maxHead {
		maxHead[i] = math.Inf(-1)
		minHead[i] = math.Inf(1)
	}
	for _, st := range r.States {
		for i := 0; i < n; i++ {
			if st.H[i] > maxHead[i] {
				maxHead[i] = st.H[i]
			}
			if st.H[i] < minHead[i] {
				minHead[i] = st.H[i]
			}
		}
	}
	return
}

func MaxHeadAlongPipe(r SimResult) float64 {
	mx, _ := EnvelopeHeads(r)
	top := math.Inf(-1)
	for _, h := range mx {
		if h > top {
			top = h
		}
	}
	return top
}

func MinHeadAlongPipe(r SimResult) float64 {
	_, mn := EnvelopeHeads(r)
	bot := math.Inf(1)
	for _, h := range mn {
		if h < bot {
			bot = h
		}
	}
	return bot
}

func SteadyStateReached(r SimResult, tolerance float64) bool {
	if len(r.ValveHead) < 3 {
		return false
	}
	last := r.ValveHead[len(r.ValveHead)-1]
	prev := r.ValveHead[len(r.ValveHead)-2]
	return math.Abs(last-prev) < tolerance
}

func SimulationDuration(r SimResult) float64 {
	if len(r.Time) == 0 {
		return 0
	}
	return r.Time[len(r.Time)-1]
}

func PressureVelocityPair(p pipe.Pipe, h, v float64) (float64, float64) {
	return h, v
}
