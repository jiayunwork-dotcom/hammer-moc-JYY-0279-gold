package moc

import (
	"errors"
	"math"

	"hammer-moc/internal/pipe"
	"hammer-moc/internal/valve"
)

var (
	ErrNonGridded  = errors.New("moc: courant condition a*dt/dx != 1 (grid must be matched)")
	ErrStepLimit   = errors.New("moc: step limit exceeded")
	ErrInvalidGrid = errors.New("moc: invalid grid")
	ErrNoConverge  = errors.New("moc: valve orifice iteration failed")
)

type State struct {
	H []float64
	V []float64
}

type SimConfig struct {
	Pipe            pipe.Pipe
	Valve           valve.Valve
	ReservoirHead   float64
	InitialVelocity float64
	DeltaX          float64
	DeltaT          float64
	MaxSteps        int
	Nodes           int
}

type SimResult struct {
	States         []State
	Time           []float64
	ValveHead      []float64
	ValveVelocity  []float64
	PeakValveHead  float64
	PeakTime       float64
	FinalState     State
	Joukowski      float64
	PeakRatio      float64
	SecondPeakTime float64
	PipePeriod     float64
}

func (s SimConfig) Validate() error {
	if s.DeltaX <= 0 || s.DeltaT <= 0 {
		return ErrInvalidGrid
	}
	if !pipe.CheckCourant(s.DeltaT, s.DeltaX, s.Pipe.WaveSpeed, 1e-9) {
		return ErrNonGridded
	}
	if s.Nodes < 2 {
		return ErrInvalidGrid
	}
	return nil
}

func (s SimConfig) frictionTerm(v float64) float64 {
	return s.Pipe.Friction * v * math.Abs(v) * s.DeltaX / (2 * s.Pipe.Gravity * s.Pipe.Diameter)
}

func (s SimConfig) characteristicB() float64 {
	return s.Pipe.WaveSpeed / s.Pipe.Gravity
}

func (s SimConfig) Run() (SimResult, error) {
	if err := s.Validate(); err != nil {
		return SimResult{}, err
	}
	if s.MaxSteps <= 0 {
		s.MaxSteps = 100000
	}
	dt := s.DeltaT
	n := s.Nodes
	B := s.characteristicB()

	prevH := make([]float64, n)
	prevV := make([]float64, n)
	for i := 0; i < n; i++ {
		// steady-state head profile with linear friction loss toward the valve
		x := float64(i) * s.DeltaX
		loss := s.Pipe.Friction * x * s.InitialVelocity * math.Abs(s.InitialVelocity) / (2 * s.Pipe.Gravity * s.Pipe.Diameter)
		prevH[i] = s.ReservoirHead - loss
		prevV[i] = s.InitialVelocity
	}

	states := []State{{H: cloneF(prevH), V: cloneF(prevV)}}
	times := []float64{0}
	valveHeads := []float64{prevH[n-1]}
	valveVelocities := []float64{prevV[n-1]}

	peak := prevH[n-1]
	peakT := 0.0
	secondPeak := 0.0

	for step := 1; step <= s.MaxSteps; step++ {
		t := float64(step) * dt
		curH := make([]float64, n)
		curV := make([]float64, n)

		// upstream boundary: reservoir, use C- from node 1
		cm0 := prevH[1] - B*prevV[1] + s.frictionTerm(prevV[1])
		curH[0] = s.ReservoirHead
		curV[0] = (curH[0] - cm0) / B

		// interior nodes
		for i := 1; i < n-1; i++ {
			cp := prevH[i-1] + B*prevV[i-1] - s.frictionTerm(prevV[i-1])
			cm := prevH[i+1] - B*prevV[i+1] + s.frictionTerm(prevV[i+1])
			curH[i] = (cp + cm) / 2
			curV[i] = (cp - cm) / (2 * B)
		}

		// downstream boundary: valve
		cpN := prevH[n-2] + B*prevV[n-2] - s.frictionTerm(prevV[n-2])
		tau := s.Valve.OpeningAt(t)
		var hv, vv float64
		if tau <= 0 {
			vv = 0
			hv = cpN
		} else {
			cd := s.Valve.DischargeCoefficient(tau)
			// orifice V = Cd*sqrt(2gH) with H = cpN - B*V
			// closed form: V^2 + Cd^2*2g*B*V - Cd^2*2g*cpN = 0
			k := cd * cd * 2 * s.Pipe.Gravity
			a := 1.0
			b := k * B
			c := -k * cpN
			disc := b*b - 4*a*c
			if disc < 0 {
				disc = 0
			}
			vv = (-b + math.Sqrt(disc)) / (2 * a)
			if vv < 0 {
				vv = 0
			}
			hv = cpN - B*vv
			if hv < 0 {
				hv = 0
			}
		}
		curH[n-1] = hv
		curV[n-1] = vv

		states = append(states, State{H: cloneF(curH), V: cloneF(curV)})
		times = append(times, t)
		valveHeads = append(valveHeads, hv)
		valveVelocities = append(valveVelocities, vv)

		peak, peakT = recordPeak(peak, hv, t, peakT)
		// second peak near 4L/a (after first reflection cycle)
		if secondPeak == 0 && t > s.Pipe.WavePeriod()*0.75 {
			if hv > valveHeads[len(valveHeads)-3] && hv > prevH[n-1] {
				secondPeak = t
			}
		}

		prevH = curH
		prevV = curV
	}

	J := s.Pipe.Joukowski(s.InitialVelocity)
	final := states[len(states)-1]
	return SimResult{
		States:         states,
		Time:           times,
		ValveHead:      valveHeads,
		ValveVelocity:  valveVelocities,
		PeakValveHead:  peak,
		PeakTime:       peakT,
		FinalState:     final,
		Joukowski:      J,
		PeakRatio:      peak / J,
		SecondPeakTime: secondPeak,
		PipePeriod:     s.Pipe.WavePeriod(),
	}, nil
}

func cloneF(a []float64) []float64 {
	out := make([]float64, len(a))
	copy(out, a)
	return out
}

func MaxHead(r SimResult) float64 {
	return r.PeakValveHead
}

func MinHead(r SimResult) float64 {
	min := r.ValveHead[0]
	for _, h := range r.ValveHead {
		if h < min {
			min = h
		}
	}
	return min
}

func MeanVelocity(r SimResult) float64 {
	sum := 0.0
	for _, v := range r.ValveVelocity {
		sum += v
	}
	return sum / float64(len(r.ValveVelocity))
}
