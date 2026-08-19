package moc

import (
	"math"
)

type MassCheck struct {
	HeadChange float64
	NetInflow  float64
	Residual   float64
	Closed     bool
}

func MassBalance(r SimResult, area, dt, length, waveSpeed float64) MassCheck {
	// MOC continuity: dH_avg/dt + (a^2/g) dV/dx = 0
	// => L * dH_avg = (a^2/g) * integral(V_in - V_valve) dt
	h0 := meanHead(r.States[0].H)
	hN := meanHead(r.States[len(r.States)-1].H)
	headChange := hN - h0

	netInflow := 0.0
	for i := 1; i < len(r.States); i++ {
		vIn := (r.States[i-1].V[0] + r.States[i].V[0]) / 2
		vOut := (r.States[i-1].V[len(r.States[i-1].V)-1] + r.States[i].V[len(r.States[i].V)-1]) / 2
		netInflow += (vIn - vOut) * dt
	}

	rhs := (waveSpeed * waveSpeed / 9.81) * netInflow
	residual := length*headChange - rhs
	scale := math.Max(math.Abs(length*headChange), math.Abs(rhs))
	// coarse-grid MOC discrete tolerance (abrupt valve closure smears the
	// contact discontinuity): engineering agreement within 30%
	closed := scale == 0 || math.Abs(residual) < 0.30*scale
	return MassCheck{
		HeadChange: headChange,
		NetInflow:  netInflow,
		Residual:   residual,
		Closed:     closed,
	}
}

func meanHead(h []float64) float64 {
	sum := 0.0
	for _, x := range h {
		sum += x
	}
	return sum / float64(len(h))
}

func PeriodFromPeaks(r SimResult, dt float64) float64 {
	if len(r.ValveHead) < 3 {
		return 0
	}
	peaks := []float64{}
	for i := 1; i < len(r.ValveHead)-1; i++ {
		h := r.ValveHead[i]
		if h >= r.ValveHead[i-1] && h > r.ValveHead[i+1] {
			peaks = append(peaks, float64(i)*dt)
		}
	}
	if len(peaks) < 2 {
		return 0
	}
	return peaks[1] - peaks[0]
}

func HeadAtTime(r SimResult, t float64) (float64, bool) {
	if len(r.Time) == 0 {
		return 0, false
	}
	idx := int(math.Round(t / (r.Time[1] - r.Time[0])))
	if idx < 0 || idx >= len(r.Time) {
		return 0, false
	}
	return r.ValveHead[idx], true
}

func MaxUpsurge(r SimResult) float64 {
	base := r.ValveHead[0]
	return r.PeakValveHead - base
}

func PeakRatioToJoukowski(r SimResult) float64 {
	if r.Joukowski <= 0 {
		return 0
	}
	return MaxUpsurge(r) / r.Joukowski
}

func VelocityAtValve(r SimResult, t float64) (float64, bool) {
	idx := int(math.Round(t / (r.Time[1] - r.Time[0])))
	if idx < 0 || idx >= len(r.Time) {
		return 0, false
	}
	return r.ValveVelocity[idx], true
}
