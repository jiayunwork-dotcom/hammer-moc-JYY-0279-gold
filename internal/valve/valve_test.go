package valve

import (
	"errors"
	"math"
	"testing"
)

func TestLinearOpening(t *testing.T) {
	v, _ := New(2.0)
	if math.Abs(v.OpeningAt(0)-1) > 1e-12 {
		t.Fatalf("opening at t=0 want 1, got %v", v.OpeningAt(0))
	}
	if math.Abs(v.OpeningAt(1.0)-0.5) > 1e-12 {
		t.Fatalf("opening at t=1 want 0.5, got %v", v.OpeningAt(1))
	}
	if math.Abs(v.OpeningAt(2.0)-0) > 1e-12 {
		t.Fatalf("opening at t=2 want 0, got %v", v.OpeningAt(2))
	}
	if math.Abs(v.OpeningAt(5.0)-0) > 1e-12 {
		t.Fatalf("opening after close want 0, got %v", v.OpeningAt(5))
	}
}

func TestInstantClose(t *testing.T) {
	v, _ := New(0)
	if v.OpeningAt(0) != 1 {
		t.Fatalf("instant close: opening at t=0 want 1, got %v", v.OpeningAt(0))
	}
	if v.OpeningAt(0.001) != 0 {
		t.Fatalf("instant close: opening after 0 want 0, got %v", v.OpeningAt(0.001))
	}
}

func TestTwoStageOpening(t *testing.T) {
	v, _ := New(4.0)
	if math.Abs(v.OpeningTwoStage(0)-1) > 1e-9 {
		t.Fatalf("two-stage opening at 0 want 1, got %v", v.OpeningTwoStage(0))
	}
	if math.Abs(v.OpeningTwoStage(2.0)-0.2) > 1e-9 {
		t.Fatalf("two-stage opening at half want 0.2, got %v", v.OpeningTwoStage(2))
	}
	if v.OpeningTwoStage(4.0) != 0 {
		t.Fatalf("two-stage opening at close want 0, got %v", v.OpeningTwoStage(4))
	}
}

func TestDischargeCoefficient(t *testing.T) {
	v, _ := New(1.0)
	if math.Abs(v.DischargeCoefficient(1)-1) > 1e-9 {
		t.Fatalf("Cd at full open want 1, got %v", v.DischargeCoefficient(1))
	}
	if math.Abs(v.DischargeCoefficient(0.25)-0.5) > 1e-9 {
		t.Fatalf("Cd at 0.25 want 0.5, got %v", v.DischargeCoefficient(0.25))
	}
	if v.DischargeCoefficient(0) != 0 {
		t.Fatalf("Cd at closed want 0, got %v", v.DischargeCoefficient(0))
	}
}

func TestValveErrors(t *testing.T) {
	if _, err := New(-1); !errors.Is(err, ErrNegativeCloseTime) {
		t.Fatalf("want ErrNegativeCloseTime, got %v", err)
	}
}

func TestIsClosed(t *testing.T) {
	v, _ := New(1.0)
	if v.IsClosed(0.5) {
		t.Fatal("valve should be open at t=0.5")
	}
	if !v.IsClosed(1.5) {
		t.Fatal("valve should be closed at t=1.5")
	}
}

func TestClosureRate(t *testing.T) {
	v, _ := New(2.0)
	if math.Abs(v.ClosureRate(1.0, 2.0)-0.5) > 1e-12 {
		t.Fatalf("closure rate want 0.5, got %v", v.ClosureRate(1.0, 2.0))
	}
}
