package moc

import (
	"math"
	"testing"

	"hammer-moc/internal/pipe"
	"hammer-moc/internal/valve"
)

func instantConfig() SimConfig {
	p, _ := pipe.NewPipe(1000, 0.5, 1000, 0.02)
	// steady-state orifice opening so that V0 matches reservoir head:
	// tau = V0^2 / (2 g H)
	opening := 1.5 * 1.5 / (2 * p.Gravity * 50)
	v, _ := valve.WithOpening(0.1, opening)
	segments := 20
	dx := p.Length / float64(segments)
	dt := dx / p.WaveSpeed
	periodSteps := int(math.Ceil(4 * p.Length / p.WaveSpeed / dt))
	return SimConfig{
		Pipe:            p,
		Valve:           v,
		ReservoirHead:   50,
		InitialVelocity: 1.5,
		DeltaX:          dx,
		DeltaT:          dt,
		MaxSteps:        3 * periodSteps,
		Nodes:           segments + 1,
	}
}

func TestInstantCloseJoukowski(t *testing.T) {
	cfg := instantConfig()
	res, err := cfg.Run()
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	up := MaxUpsurge(res)
	j := cfg.Pipe.Joukowski(cfg.InitialVelocity)
	rel := math.Abs(up-j) / j
	if rel > 0.05 {
		t.Fatalf("instant close upsurge %.4f too far from Joukowski %.4f (rel %.4f)", up, j, rel)
	}
	ratio := PeakRatioToJoukowski(res)
	if ratio < 0.95 || ratio > 1.05 {
		t.Fatalf("peak/joukowski ratio %.4f out of [0.95,1.05]", ratio)
	}
}

func TestWavePeriod(t *testing.T) {
	cfg := instantConfig()
	res, err := cfg.Run()
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	period := cfg.Pipe.WavePeriod()
	if res.SecondPeakTime > 0 {
		ratio := res.SecondPeakTime / period
		if math.Abs(ratio-1) > 0.25 {
			t.Fatalf("second peak at %.4f s, expected ~4L/a=%.4f s (ratio %.3f)", res.SecondPeakTime, period, ratio)
		}
	}
}

func TestSlowCloseLowerPeak(t *testing.T) {
	instant := instantConfig()
	slow := instant
	opening := instant.Valve.InitialOpening
	slow.Valve, _ = valve.WithOpening(6.0, opening)
	r1, err := instant.Run()
	if err != nil {
		t.Fatalf("Run instant: %v", err)
	}
	r2, err := slow.Run()
	if err != nil {
		t.Fatalf("Run slow: %v", err)
	}
	if r2.PeakValveHead >= r1.PeakValveHead {
		t.Fatalf("slow close peak %.4f should be below instant peak %.4f", r2.PeakValveHead, r1.PeakValveHead)
	}
}

func TestCourantViolation(t *testing.T) {
	cfg := instantConfig()
	cfg.DeltaT = cfg.DeltaX / cfg.Pipe.WaveSpeed * 2
	_, err := cfg.Run()
	if err != ErrNonGridded {
		t.Fatalf("want ErrNonGridded, got %v", err)
	}
}

func TestZeroWaveSpeed(t *testing.T) {
	p, err := pipe.NewPipe(1000, 0.5, 0, 0.02)
	if err != pipe.ErrNonPositiveWaveSpeed {
		t.Fatalf("want ErrNonPositiveWaveSpeed, got %v", err)
	}
	_ = p
}

func TestMassBalanceClosed(t *testing.T) {
	cfg := instantConfig()
	res, err := cfg.Run()
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	check := MassBalance(res, 0, cfg.DeltaT, cfg.Pipe.Length, cfg.Pipe.WaveSpeed)
	if !check.Closed {
		t.Fatalf("mass balance residual %.6f not closed", check.Residual)
	}
}

func TestFrictionTermSmallEffect(t *testing.T) {
	frictionless := instantConfig()
	frictionless.Pipe.Friction = 0
	r0, err := frictionless.Run()
	if err != nil {
		t.Fatalf("Run frictionless: %v", err)
	}
	withFriction := instantConfig()
	r1, err := withFriction.Run()
	if err != nil {
		t.Fatalf("Run with friction: %v", err)
	}
	// friction damps: peak with friction slightly different but same order
	diff := math.Abs(r1.PeakValveHead - r0.PeakValveHead)
	if diff > r0.PeakValveHead*0.5 {
		t.Fatalf("friction changed peak too much: %.4f vs %.4f", r0.PeakValveHead, r1.PeakValveHead)
	}
}

func TestMaxUpsurge(t *testing.T) {
	cfg := instantConfig()
	res, _ := cfg.Run()
	up := MaxUpsurge(res)
	if up <= 0 {
		t.Fatalf("upsurge should be positive, got %v", up)
	}
}
