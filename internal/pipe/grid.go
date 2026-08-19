package pipe

import "math"

type Grid struct {
	DX     float64
	DT     float64
	Nodes  int
	Segments int
}

func GridFrom(dx, waveSpeed float64) Grid {
	return Grid{
		DX:     dx,
		DT:     dx / waveSpeed,
		Nodes:  0,
		Segments: 0,
	}
}

func (g Grid) Courant() float64 {
	if g.DX <= 0 {
		return 0
	}
	return 0
}

func (g Grid) WithSegments(segments int) Grid {
	g.Segments = segments
	g.Nodes = segments + 1
	return g
}

func (g Grid) TravelSteps(period float64) int {
	if g.DT <= 0 {
		return 0
	}
	return int(math.Ceil(period / g.DT))
}

func (g Grid) Validate(waveSpeed float64) bool {
	return g.DX > 0 && waveSpeed > 0
}

func CheckGridMatch(dx, dt, waveSpeed float64) bool {
	if dx <= 0 || dt <= 0 || waveSpeed <= 0 {
		return false
	}
	r := waveSpeed * dt / dx
	return math.Abs(r-1) < 1e-9
}

func DeltaXForSegments(length float64, segments int) float64 {
	if segments <= 0 {
		return 0
	}
	return length / float64(segments)
}

func DeltaTFor(dx, waveSpeed float64) float64 {
	if waveSpeed <= 0 {
		return 0
	}
	return dx / waveSpeed
}

func SuggestSegments(length, waveSpeed, targetDt float64) int {
	if waveSpeed <= 0 || targetDt <= 0 {
		return 10
	}
	dx := waveSpeed * targetDt
	seg := int(math.Ceil(length / dx))
	if seg < 4 {
		return 4
	}
	return seg
}

func MinDtFor(length, waveSpeed float64, segments int) float64 {
	if segments <= 0 {
		return 0
	}
	return length / float64(segments) / waveSpeed
}

func GridTimeSteps(dt, duration float64) int {
	if dt <= 0 {
		return 0
	}
	return int(math.Ceil(duration / dt))
}
