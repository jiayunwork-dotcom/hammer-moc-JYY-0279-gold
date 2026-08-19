package pipe

import (
	"math"
	"testing"
)

func TestMaterialWaveSpeeds(t *testing.T) {
	if SteelWater().WaveSpeed <= 900 {
		t.Fatalf("steel wave speed too low: %v", SteelWater().WaveSpeed)
	}
	if PVCWater().WaveSpeed >= SteelWater().WaveSpeed {
		t.Fatal("PVC slower than steel expected")
	}
}

func TestWaveSpeedFormula(t *testing.T) {
	a := WaveSpeedJoukowski(2.2e9, 1000, 0.01, 0.5, 200e9)
	if a <= 0 || a > 2000 {
		t.Fatalf("wave speed out of range: %v", a)
	}
}

func TestPressureHeadRoundTrip(t *testing.T) {
	h := 50.0
	p := PressureFromHead(h, 1000)
	if math.Abs(HeadFromPressure(p, 1000)-h) > 1e-9 {
		t.Fatalf("round trip failed: %v", h)
	}
}

func TestPeriodMultiples(t *testing.T) {
	ms := PeriodMultiples(4, 3)
	if len(ms) != 3 || ms[0] != 4 || ms[2] != 12 {
		t.Fatalf("multiples wrong: %v", ms)
	}
}

func TestSteadyVelocity(t *testing.T) {
	v := SteadyVelocity(10, 0, 9.81)
	want := math.Sqrt(2 * 9.81 * 10)
	if math.Abs(v-want) > 1e-6 {
		t.Fatalf("steady velocity want %v, got %v", want, v)
	}
}

func TestFlowFromVelocity(t *testing.T) {
	q := FlowFromVelocity(1.5, 0.5)
	if q <= 0 {
		t.Fatalf("flow should be positive: %v", q)
	}
}

func TestVelocityFromFlow(t *testing.T) {
	q := FlowFromVelocity(1.5, 0.5)
	v := VelocityFromFlow(q, 0.5)
	if math.Abs(v-1.5) > 1e-9 {
		t.Fatalf("round trip failed: %v", v)
	}
}

func TestHeadLossTotal(t *testing.T) {
	hl := HeadLossTotal(0.02, 1000, 0.5, 1.5, 9.81)
	if hl <= 0 {
		t.Fatalf("head loss should be positive: %v", hl)
	}
}

func TestClamp(t *testing.T) {
	if Clamp(5, 0, 1) != 1 {
		t.Fatal("clamp high failed")
	}
	if Clamp(-1, 0, 1) != 0 {
		t.Fatal("clamp low failed")
	}
	if Clamp(0.5, 0, 1) != 0.5 {
		t.Fatal("clamp mid failed")
	}
}

func TestFroude(t *testing.T) {
	f := FroudeNumber(1.5, 0.5)
	if f <= 0 {
		t.Fatalf("froude should be positive: %v", f)
	}
}
