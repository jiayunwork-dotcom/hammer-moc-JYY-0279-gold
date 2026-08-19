package moc

import (
	"math"
	"testing"
)

func TestEnvelopeHeads(t *testing.T) {
	cfg := instantConfig()
	res, err := cfg.Run()
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	maxH, minH := EnvelopeHeads(res)
	if len(maxH) != len(res.States[0].H) {
		t.Fatalf("envelope length wrong: %d", len(maxH))
	}
	for i := range maxH {
		if maxH[i] < minH[i] {
			t.Fatalf("max below min at node %d", i)
		}
	}
}

func TestMaxHeadAlongPipe(t *testing.T) {
	cfg := instantConfig()
	res, _ := cfg.Run()
	m := MaxHeadAlongPipe(res)
	if m <= 0 || math.IsNaN(m) {
		t.Fatalf("max head invalid: %v", m)
	}
}

func TestSnapshotAt(t *testing.T) {
	cfg := instantConfig()
	res, _ := cfg.Run()
	p := SnapshotAt(res, 5, cfg.DeltaX)
	if len(p.Heads) != len(res.States[5].H) {
		t.Fatalf("snapshot length wrong")
	}
	if p.Time != res.Time[5] {
		t.Fatalf("snapshot time wrong: %v vs %v", p.Time, res.Time[5])
	}
}

func TestSteadyStateNotReachedEarly(t *testing.T) {
	cfg := instantConfig()
	res, _ := cfg.Run()
	// early snapshots should not be "steady" during transients
	if SteadyStateReached(res, 1e-6) {
		t.Fatal("transient state should not report steady")
	}
}

func TestSimulationDuration(t *testing.T) {
	cfg := instantConfig()
	res, _ := cfg.Run()
	d := SimulationDuration(res)
	if d <= 0 {
		t.Fatalf("duration should be positive: %v", d)
	}
}

func TestPositions(t *testing.T) {
	pos := Positions(50, 5)
	if len(pos) != 5 || pos[1] != 50 || pos[4] != 200 {
		t.Fatalf("positions wrong: %v", pos)
	}
}

func TestMinHeadAlongPipe(t *testing.T) {
	cfg := instantConfig()
	res, _ := cfg.Run()
	m := MinHeadAlongPipe(res)
	if math.IsNaN(m) {
		t.Fatal("min head NaN")
	}
}

func TestPeriodFromPeaks(t *testing.T) {
	cfg := instantConfig()
	res, _ := cfg.Run()
	period := PeriodFromPeaks(res, cfg.DeltaT)
	if period > 0 {
		ratio := period / cfg.Pipe.WavePeriod()
		if math.Abs(ratio-1) > 0.5 {
			t.Fatalf("measured period %.3f vs 4L/a %.3f", period, cfg.Pipe.WavePeriod())
		}
	}
}

func TestHeadAtTime(t *testing.T) {
	cfg := instantConfig()
	res, _ := cfg.Run()
	h, ok := HeadAtTime(res, 1.0)
	if !ok || h <= 0 {
		t.Fatalf("HeadAtTime invalid: %v %v", h, ok)
	}
	_, ok = HeadAtTime(res, 99999)
	if ok {
		t.Fatal("out of range should report false")
	}
}
