package moc

import (
	"errors"
	"math"
)

var ErrNoSteadyState = errors.New("moc: no steady state reached")

type Summary struct {
	PeakHead   float64
	PeakTime   float64
	Joukowski  float64
	Ratio      float64
	Period     float64
	SecondPeak float64
	FinalHead  float64
	FinalVel   float64
	Upsurge    float64
}

func Summarize(r SimResult) Summary {
	finalH := 0.0
	finalV := 0.0
	if len(r.FinalState.H) > 0 {
		finalH = r.FinalState.H[len(r.FinalState.H)-1]
	}
	if len(r.FinalState.V) > 0 {
		finalV = r.FinalState.V[len(r.FinalState.V)-1]
	}
	return Summary{
		PeakHead:   r.PeakValveHead,
		PeakTime:   r.PeakTime,
		Joukowski:  r.Joukowski,
		Ratio:      PeakRatioToJoukowski(r),
		Period:     r.PipePeriod,
		SecondPeak: r.SecondPeakTime,
		FinalHead:  finalH,
		FinalVel:   finalV,
		Upsurge:    MaxUpsurge(r),
	}
}

func (s Summary) JoukowskiTolerance() float64 {
	if s.Joukowski <= 0 {
		return 0
	}
	return math.Abs(s.Upsurge-s.Joukowski) / s.Joukowski
}

func (s Summary) PassedInstantClose(tol float64) bool {
	return s.JoukowskiTolerance() <= tol
}

func (s Summary) PeriodAgrees(tol float64) bool {
	if s.SecondPeak <= 0 || s.Period <= 0 {
		return false
	}
	ratio := s.SecondPeak / s.Period
	return math.Abs(ratio-1) <= tol
}

func (s Summary) SlowCloseBelowInstant(tol float64) bool {
	return s.Ratio <= tol
}

func Describe(r SimResult) string {
	s := Summarize(r)
	out := ""
	if s.PassedInstantClose(0.05) {
		out += "instant-close: peak matches Joukowski\n"
	} else {
		out += "instant-close: peak deviates from Joukowski\n"
	}
	if s.PeriodAgrees(0.25) {
		out += "wave period: second peak near 4L/a\n"
	} else {
		out += "wave period: second peak not near 4L/a\n"
	}
	return out
}

func ResultCompatible(r SimResult, cfg SimConfig) bool {
	if len(r.States) == 0 {
		return false
	}
	return len(r.States[0].H) == cfg.Nodes
}

func CheckStepLimitHit(steps, maxSteps int) bool {
	return steps >= maxSteps
}

func EstimatedPeriod(length, waveSpeed float64) float64 {
	if waveSpeed <= 0 {
		return 0
	}
	return 4 * length / waveSpeed
}
