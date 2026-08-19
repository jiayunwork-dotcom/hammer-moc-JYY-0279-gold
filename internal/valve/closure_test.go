package valve

import (
	"errors"
	"math"
	"testing"
)

func TestOpeningSequence(t *testing.T) {
	v, _ := New(2.0)
	seq := v.OpeningSequence(5)
	if len(seq) != 5 {
		t.Fatalf("want 5 points, got %d", len(seq))
	}
	if seq[0].Opening != 1 || seq[4].Opening != 0 {
		t.Fatalf("endpoints wrong: %+v", seq)
	}
}

func TestClosingSpeed(t *testing.T) {
	v, _ := New(2.0)
	if math.Abs(v.ClosingSpeed()-0.5) > 1e-12 {
		t.Fatalf("closing speed want 0.5, got %v", v.ClosingSpeed())
	}
}

func TestTwoStageCurve(t *testing.T) {
	c := TwoStageCurve(4.0)
	if !c.MonotonicDecreasing() {
		t.Fatal("two-stage curve should be monotonic")
	}
	if !c.EndsClosed() {
		t.Fatal("two-stage curve should end closed")
	}
}

func TestLinearCurve(t *testing.T) {
	c := LinearCurve(2.0)
	if !c.MonotonicDecreasing() || !c.EndsClosed() {
		t.Fatal("linear curve properties wrong")
	}
}

func TestStateAt(t *testing.T) {
	v, _ := New(2.0)
	st := v.StateAt(1.0, 1.5, 9.81)
	if math.Abs(st.Opening-0.5) > 1e-12 {
		t.Fatalf("opening want 0.5, got %v", st.Opening)
	}
	if math.Abs(st.Velocity-0.75) > 1e-12 {
		t.Fatalf("velocity want 0.75, got %v", st.Velocity)
	}
}

func TestCheckOpening(t *testing.T) {
	v, _ := New(1.0)
	if err := v.CheckOpening(0.5); err != nil {
		t.Fatalf("valid opening should pass: %v", err)
	}
	if err := v.CheckOpening(1.5); !errors.Is(err, ErrInvalidOpening) {
		t.Fatalf("opening>1 should fail, got %v", err)
	}
}

func TestIntegralOpening(t *testing.T) {
	v, _ := New(2.0)
	integral := v.IntegralOpening(2.0)
	// integral of 1-t/2 from 0 to 2 = [t - t^2/4] = 2 - 1 = 1
	if math.Abs(integral-1.0) > 1e-6 {
		t.Fatalf("integral want 1.0, got %v", integral)
	}
}

func TestOpenDuration(t *testing.T) {
	v, _ := New(2.0)
	d := v.OpenDurationUntil(10, 0.5)
	if math.Abs(d-1.0) > 1e-9 {
		t.Fatalf("duration above 0.5 want 1.0, got %v", d)
	}
}

func TestOpeningDerivative(t *testing.T) {
	v, _ := New(2.0)
	if math.Abs(v.OpeningDerivative(0.5)+0.5) > 1e-12 {
		t.Fatalf("derivative want -0.5, got %v", v.OpeningDerivative(0.5))
	}
}

func TestFractionClosed(t *testing.T) {
	v, _ := New(2.0)
	if math.Abs(v.FractionClosed(1.0)-0.5) > 1e-12 {
		t.Fatalf("fraction closed want 0.5, got %v", v.FractionClosed(1))
	}
}
