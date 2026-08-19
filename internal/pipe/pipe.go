package pipe

import (
	"errors"
	"math"
)

var (
	ErrNonPositiveLength = errors.New("pipe: length must be positive")
	ErrNonPositiveWaveSpeed = errors.New("pipe: wave speed must be positive")
	ErrNonPositiveDiameter = errors.New("pipe: diameter must be positive")
	ErrMissingReservoir = errors.New("pipe: reservoir head missing")
	ErrNegativeFriction = errors.New("pipe: friction must be non-negative")
	ErrNoInitialVelocity = errors.New("pipe: initial velocity missing")
)

type Pipe struct {
	Length    float64
	Diameter  float64
	WaveSpeed float64
	Friction  float64
	Gravity   float64
}

type Config struct {
	Pipe          Pipe
	ReservoirHead float64
	InitialVelocity float64
	CloseTime     float64
	DeltaX        float64
	MaxSteps      int
}

func DefaultGravity() float64 {
	return 9.81
}

func NewPipe(length, diameter, waveSpeed, friction float64) (Pipe, error) {
	if length <= 0 {
		return Pipe{}, ErrNonPositiveLength
	}
	if diameter <= 0 {
		return Pipe{}, ErrNonPositiveDiameter
	}
	if waveSpeed <= 0 {
		return Pipe{}, ErrNonPositiveWaveSpeed
	}
	if friction < 0 {
		return Pipe{}, ErrNegativeFriction
	}
	return Pipe{
		Length:    length,
		Diameter:  diameter,
		WaveSpeed: waveSpeed,
		Friction:  friction,
		Gravity:   DefaultGravity(),
	}, nil
}

func (p Pipe) TravelTime() float64 {
	return p.Length / p.WaveSpeed
}

func (p Pipe) WavePeriod() float64 {
	return 4 * p.TravelTime()
}

func (p Pipe) Joukowski(deltaV float64) float64 {
	return p.WaveSpeed * deltaV / p.Gravity
}

func (p Pipe) HeadLossCoefficient() float64 {
	return p.Friction * p.Length / (2 * p.Gravity * p.Diameter)
}

func (c Config) Validate() error {
	if c.ReservoirHead < 0 {
		return ErrMissingReservoir
	}
	if c.InitialVelocity == 0 && c.Pipe.Friction > 0 {
		return ErrNoInitialVelocity
	}
	if c.CloseTime < 0 {
		return errors.New("pipe: close time must be non-negative")
	}
	return nil
}

func (c Config) Nodes(nx int) int {
	if nx < 2 {
		return 2
	}
	return nx
}

func (c Config) CourantRatio(dt, dx float64) float64 {
	if dx <= 0 {
		return 0
	}
	return c.Pipe.WaveSpeed * dt / dx
}

func CheckCourant(dt, dx, waveSpeed float64, tol float64) bool {
	r := waveSpeed * dt / dx
	return math.Abs(r-1) < tol
}

func PeriodsToSimulate(tc, wavePeriod float64) float64 {
	if tc >= wavePeriod {
		return 2
	}
	return 2
}

func MinStepsForPeriod(period, dt float64) int {
	if dt <= 0 {
		return 0
	}
	return int(math.Ceil(period/dt)) + 1
}
