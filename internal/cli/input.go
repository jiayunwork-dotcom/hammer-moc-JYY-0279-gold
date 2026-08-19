package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"

	"hammer-moc/internal/moc"
	"hammer-moc/internal/pipe"
	"hammer-moc/internal/valve"
)

type Input struct {
	Length    float64 `json:"length"`
	Diameter  float64 `json:"diameter"`
	WaveSpeed float64 `json:"wave_speed"`
	Friction  float64 `json:"friction,omitempty"`
	ReservoirHead float64 `json:"reservoir_head"`
	InitialVelocity float64 `json:"initial_velocity"`
	CloseTime float64 `json:"close_time"`
	Segments  int     `json:"segments,omitempty"`
	MaxSteps  int     `json:"max_steps,omitempty"`
	InitialOpening float64 `json:"initial_opening,omitempty"`
}

var (
	ErrEmptyInput  = errors.New("cli: empty input")
	ErrInvalidJSON = errors.New("cli: invalid json")
)

var stdinOverride io.Reader

func ParseInput(r io.Reader) (Input, error) {
	var in Input
	dec := json.NewDecoder(r)
	if err := dec.Decode(&in); err != nil {
		if err == io.EOF {
			return in, ErrEmptyInput
		}
		return in, fmt.Errorf("%w: %v", ErrInvalidJSON, err)
	}
	return in, nil
}

func ReadFile(path string) (Input, error) {
	f, err := os.Open(path)
	if err != nil {
		return Input{}, err
	}
	defer f.Close()
	return ParseInput(f)
}

func ReadStdin() (Input, error) {
	if stdinOverride != nil {
		return ParseInput(stdinOverride)
	}
	return ParseInput(os.Stdin)
}

func (in Input) ToSimConfig() (moc.SimConfig, error) {
	p, err := pipe.NewPipe(in.Length, in.Diameter, in.WaveSpeed, in.Friction)
	if err != nil {
		return moc.SimConfig{}, err
	}
	opening := in.InitialOpening
	if opening == 0 {
		// steady-state orifice: V0^2 = tau * 2g*H  =>  tau = V0^2/(2g*H)
		if in.ReservoirHead > 0 {
			opening = in.InitialVelocity * in.InitialVelocity / (2 * p.Gravity * in.ReservoirHead)
		}
		if opening > 1 {
			opening = 1
		}
		if opening < 0.001 {
			opening = 0.001
		}
	}
	v, err := valve.WithOpening(in.CloseTime, opening)
	if err != nil {
		return moc.SimConfig{}, err
	}
	segments := in.Segments
	if segments < 2 {
		segments = 10
	}
	dx := in.Length / float64(segments)
	dt := dx / in.WaveSpeed
	maxSteps := in.MaxSteps
	if maxSteps <= 0 {
		// default: simulate ~3 wave periods (3 * 4L/a)
		periodSteps := int(math.Ceil(4 * p.Length / p.WaveSpeed / dt))
		maxSteps = 3 * periodSteps
	}
	return moc.SimConfig{
		Pipe:            p,
		Valve:           v,
		ReservoirHead:   in.ReservoirHead,
		InitialVelocity: in.InitialVelocity,
		DeltaX:          dx,
		DeltaT:          dt,
		MaxSteps:        maxSteps,
		Nodes:           segments + 1,
	}, nil
}

func (in Input) Validate() error {
	if in.ReservoirHead <= 0 {
		return errors.New("cli: reservoir head missing")
	}
	if in.InitialVelocity == 0 {
		return errors.New("cli: initial velocity missing")
	}
	return nil
}
