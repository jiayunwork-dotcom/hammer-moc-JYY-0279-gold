package pipe

import (
	"math"
)

type Section struct {
	Length   float64
	Diameter float64
	WaveSpeed float64
}

type PipeSystem struct {
	Sections []Section
}

func (p Pipe) CrossSection() float64 {
	return math.Pi * p.Diameter * p.Diameter / 4
}

func (p Pipe) Area() float64 {
	return p.CrossSection()
}

func (p Pipe) Volume() float64 {
	return p.CrossSection() * p.Length
}

func (p Pipe) MassOfWater(density float64) float64 {
	return p.Volume() * density
}

func (p Pipe) FrictionLoss(v float64) float64 {
	return p.Friction * p.Length * v * v / (2 * p.Gravity * p.Diameter)
}

func (p Pipe) Reynolds(v float64, kinematicViscosity float64) float64 {
	if kinematicViscosity <= 0 {
		return 0
	}
	return v * p.Diameter / kinematicViscosity
}

func (p Pipe) RelativeRoughness(roughness float64) float64 {
	if p.Diameter <= 0 {
		return 0
	}
	return roughness / p.Diameter
}

func (p Pipe) FlowRate(v float64) float64 {
	return v * p.CrossSection()
}

func (p Pipe) VelocityFromFlow(q float64) float64 {
	area := p.CrossSection()
	if area <= 0 {
		return 0
	}
	return q / area
}

func (p Pipe) WaveTravelSegments(dx float64) int {
	if dx <= 0 {
		return 0
	}
	return int(math.Ceil(p.Length / dx))
}

func (p Pipe) SuggestedSegments() int {
	// ~2s travel time per segment is a common starting point
	seg := int(math.Round(p.WavePeriod() / (p.Length / p.WaveSpeed) / 2))
	if seg < 4 {
		return 4
	}
	if seg > 200 {
		return 200
	}
	return seg
}

func (s PipeSystem) TotalLength() float64 {
	sum := 0.0
	for _, sec := range s.Sections {
		sum += sec.Length
	}
	return sum
}

func (s PipeSystem) TravelTime() float64 {
	sum := 0.0
	for _, sec := range s.Sections {
		if sec.WaveSpeed > 0 {
			sum += sec.Length / sec.WaveSpeed
		}
	}
	return sum
}

func CombineSections(sections []Section) Pipe {
	total := 0.0
	for _, s := range sections {
		total += s.Length
	}
	diam := sections[0].Diameter
	if len(sections) > 1 {
		sum := 0.0
		for _, s := range sections {
			sum += s.Diameter
		}
		diam = sum / float64(len(sections))
	}
	p, _ := NewPipe(total, diam, sections[0].WaveSpeed, 0)
	return p
}
