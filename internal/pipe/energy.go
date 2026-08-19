package pipe

import "math"

type Rate struct {
	Velocity float64
	Flow     float64
}

func (p Pipe) RateAt(v float64) Rate {
	return Rate{
		Velocity: v,
		Flow:     p.FlowRate(v),
	}
}

func (p Pipe) HeadFromVelocity(v float64) float64 {
	return v * v / (2 * p.Gravity)
}

func (p Pipe) TimeToTransit(v float64) float64 {
	if v <= 0 {
		return 0
	}
	return p.Length / v
}

func (p Pipe) VolumePerSecond(v float64) float64 {
	return p.FlowRate(v)
}

func (p Pipe) PowerAt(v, density float64) float64 {
	head := p.HeadFromVelocity(v)
	return density * p.Gravity * head * p.FlowRate(v)
}

func (p Pipe) KineticEnergy(v, density float64) float64 {
	return 0.5 * density * p.Volume() * v * v
}

func (p Pipe) PressureEnergy(h, density float64) float64 {
	return density * p.Gravity * h * p.Volume()
}

func (p Pipe) TotalEnergy(h, v, density float64) float64 {
	return p.PressureEnergy(h, density) + p.KineticEnergy(v, density)
}

func (p Pipe) ContinuityCheck(v1, v2 float64) bool {
	return math.Abs(v1-v2) < 1e-9
}

func (p Pipe) EnergyHead(h, v float64) float64 {
	return h + p.HeadFromVelocity(v)
}

func (p Pipe) SpecificEnergy(h, v float64) float64 {
	return p.Gravity*h + v*v/2
}
