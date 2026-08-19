package pipe

import (
	"testing"
)

func TestRateAt(t *testing.T) {
	p, _ := NewPipe(1000, 0.5, 1000, 0)
	r := p.RateAt(1.5)
	if r.Flow <= 0 || r.Velocity != 1.5 {
		t.Fatalf("rate wrong: %+v", r)
	}
}

func TestHeadFromVelocity(t *testing.T) {
	p, _ := NewPipe(1000, 0.5, 1000, 0)
	h := p.HeadFromVelocity(1.5)
	if h <= 0 {
		t.Fatalf("head should be positive: %v", h)
	}
}

func TestEnergyMethods(t *testing.T) {
	p, _ := NewPipe(1000, 0.5, 1000, 0)
	if p.PowerAt(1.5, 1000) <= 0 {
		t.Fatal("power should be positive")
	}
	if p.KineticEnergy(1.5, 1000) <= 0 {
		t.Fatal("kinetic energy should be positive")
	}
	if p.SpecificEnergy(50, 1.5) <= 0 {
		t.Fatal("specific energy should be positive")
	}
}

func TestContinuityCheck(t *testing.T) {
	p, _ := NewPipe(1000, 0.5, 1000, 0)
	if !p.ContinuityCheck(1.5, 1.5) {
		t.Fatal("equal velocities should pass")
	}
	if p.ContinuityCheck(1.5, 1.6) {
		t.Fatal("different velocities should fail")
	}
}

func TestTimeToTransit(t *testing.T) {
	p, _ := NewPipe(1000, 0.5, 1000, 0)
	if p.TimeToTransit(0) != 0 {
		t.Fatal("zero velocity transit should be 0")
	}
	if p.TimeToTransit(2.0) != 500 {
		t.Fatalf("transit want 500, got %v", p.TimeToTransit(2))
	}
}

func TestTotalEnergy(t *testing.T) {
	p, _ := NewPipe(1000, 0.5, 1000, 0)
	e := p.TotalEnergy(50, 1.5, 1000)
	if e <= 0 {
		t.Fatalf("total energy should be positive: %v", e)
	}
}

func TestEnergyHead(t *testing.T) {
	p, _ := NewPipe(1000, 0.5, 1000, 0)
	h := p.EnergyHead(50, 1.5)
	if h <= 50 {
		t.Fatalf("energy head should exceed static head: %v", h)
	}
}
