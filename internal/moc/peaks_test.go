package moc

import (
	"math"
	"testing"

	"hammer-moc/internal/pipe"
)

func pipeForTest() pipe.Pipe {
	p, _ := pipe.NewPipe(1000, 0.5, 1000, 0)
	return p
}

func TestFirstPeak(t *testing.T) {
	cfg := instantConfig()
	res, _ := cfg.Run()
	p := FirstPeak(res)
	if p.Head <= 0 {
		t.Fatalf("first peak invalid: %+v", p)
	}
	if p.Periods <= 0 {
		t.Fatalf("peak periods invalid: %v", p.Periods)
	}
}

func TestOvershootRatio(t *testing.T) {
	cfg := instantConfig()
	res, _ := cfg.Run()
	r := OvershootRatio(res)
	if r <= 1 {
		t.Fatalf("overshoot ratio should exceed 1, got %v", r)
	}
}

func TestVelocityEnvelope(t *testing.T) {
	cfg := instantConfig()
	res, _ := cfg.Run()
	mx, mn := VelocityEnvelope(res)
	if mx < 0 || mn > 0 {
		t.Fatalf("velocity envelope wrong: %v %v", mx, mn)
	}
}

func TestHeadEnvelopeWidth(t *testing.T) {
	cfg := instantConfig()
	res, _ := cfg.Run()
	w := HeadEnvelopeWidth(res)
	if w <= 0 {
		t.Fatalf("envelope width should be positive: %v", w)
	}
}

func TestTimeInPeriods(t *testing.T) {
	if TimeInPeriods(8, 4) != 2 {
		t.Fatal("time in periods wrong")
	}
}

func TestHeadMean(t *testing.T) {
	cfg := instantConfig()
	res, _ := cfg.Run()
	m := HeadMean(res)
	if math.IsNaN(m) {
		t.Fatal("head mean NaN")
	}
}

func TestUndershoot(t *testing.T) {
	cfg := instantConfig()
	res, _ := cfg.Run()
	u := Undershoot(res)
	if math.IsNaN(u) {
		t.Fatal("undershoot NaN")
	}
}

func TestValveHeadAt(t *testing.T) {
	cfg := instantConfig()
	res, _ := cfg.Run()
	h, ok := res.ValveHeadAt(3)
	if !ok || h <= 0 {
		t.Fatalf("ValveHeadAt invalid: %v %v", h, ok)
	}
	_, ok = res.ValveHeadAt(-1)
	if ok {
		t.Fatal("negative index should fail")
	}
}

func TestMaxPositiveNegativeVelocity(t *testing.T) {
	cfg := instantConfig()
	res, _ := cfg.Run()
	if MaxPositiveVelocity(res) <= 0 {
		t.Fatal("max positive velocity should be positive")
	}
	if MaxNegativeVelocity(res) >= 0 {
		t.Fatal("max negative velocity should be negative")
	}
}

func TestReservoirCheck(t *testing.T) {
	if !ReservoirCheck(pipeForTest(), 10) {
		t.Fatal("positive head should pass")
	}
}
