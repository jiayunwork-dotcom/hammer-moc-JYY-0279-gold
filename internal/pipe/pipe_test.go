package pipe

import (
	"errors"
	"math"
	"testing"
)

func TestPipeBasic(t *testing.T) {
	p, err := NewPipe(1000, 0.5, 1000, 0.02)
	if err != nil {
		t.Fatalf("NewPipe: %v", err)
	}
	if math.Abs(p.TravelTime()-1.0) > 1e-12 {
		t.Fatalf("travel time want 1.0, got %v", p.TravelTime())
	}
	if math.Abs(p.WavePeriod()-4.0) > 1e-12 {
		t.Fatalf("wave period want 4.0, got %v", p.WavePeriod())
	}
}

func TestJoukowski(t *testing.T) {
	p, _ := NewPipe(1000, 0.5, 1000, 0.02)
	j := p.Joukowski(1.5)
	if math.Abs(j-1000*1.5/9.81) > 1e-9 {
		t.Fatalf("Joukowski want %.6f, got %v", 1000*1.5/9.81, j)
	}
}

func TestPipeErrors(t *testing.T) {
	if _, err := NewPipe(0, 0.5, 1000, 0.02); !errors.Is(err, ErrNonPositiveLength) {
		t.Fatalf("want ErrNonPositiveLength, got %v", err)
	}
	if _, err := NewPipe(1000, 0, 1000, 0.02); !errors.Is(err, ErrNonPositiveDiameter) {
		t.Fatalf("want ErrNonPositiveDiameter, got %v", err)
	}
	if _, err := NewPipe(1000, 0.5, 0, 0.02); !errors.Is(err, ErrNonPositiveWaveSpeed) {
		t.Fatalf("want ErrNonPositiveWaveSpeed, got %v", err)
	}
	if _, err := NewPipe(1000, 0.5, 1000, -0.1); !errors.Is(err, ErrNegativeFriction) {
		t.Fatalf("want ErrNegativeFriction, got %v", err)
	}
}

func TestCheckCourant(t *testing.T) {
	if !CheckCourant(0.001, 1.0, 1000, 1e-9) {
		t.Fatal("a*dt/dx=1 should pass")
	}
	if CheckCourant(0.002, 1.0, 1000, 1e-9) {
		t.Fatal("a*dt/dx=2 should fail")
	}
}

func TestHeadLossCoefficient(t *testing.T) {
	p, _ := NewPipe(1000, 0.5, 1000, 0.02)
	hl := p.HeadLossCoefficient()
	if hl <= 0 {
		t.Fatalf("head loss coefficient should be positive, got %v", hl)
	}
}

func TestConfigValidate(t *testing.T) {
	cfg := Config{
		Pipe:            mustPipe(),
		ReservoirHead:   50,
		InitialVelocity: 1.5,
		CloseTime:       0.1,
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("valid config should pass: %v", err)
	}
	bad := cfg
	bad.ReservoirHead = -1
	if err := bad.Validate(); err == nil {
		t.Fatal("negative reservoir head should fail")
	}
}

func mustPipe() Pipe {
	p, err := NewPipe(1000, 0.5, 1000, 0.02)
	if err != nil {
		panic(err)
	}
	return p
}
