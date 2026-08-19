package cli

import (
	"strings"
	"testing"
)

func TestReadFileJSON(t *testing.T) {
	in, err := ReadFile("../../example/instant.json")
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if in.Length != 1000 || in.WaveSpeed != 1000 {
		t.Fatalf("parse wrong: %+v", in)
	}
}

func TestReadStdin(t *testing.T) {
	input := `{"length":500,"diameter":0.4,"wave_speed":1200,"reservoir_head":30,"initial_velocity":1.0,"close_time":0.05}`
	old := stdinOverride
	stdinOverride = strings.NewReader(input)
	defer func() { stdinOverride = old }()

	in, err := ReadStdin()
	if err != nil {
		t.Fatalf("ReadStdin: %v", err)
	}
	if in.Length != 500 || in.InitialVelocity != 1.0 {
		t.Fatalf("parse wrong: %+v", in)
	}
}

func TestEmptyInputRejected(t *testing.T) {
	old := stdinOverride
	stdinOverride = strings.NewReader("")
	defer func() { stdinOverride = old }()

	_, err := ReadStdin()
	if err != ErrEmptyInput {
		t.Fatalf("want ErrEmptyInput, got %v", err)
	}
}

func TestInvalidJSONRejected(t *testing.T) {
	old := stdinOverride
	stdinOverride = strings.NewReader("{not json")
	defer func() { stdinOverride = old }()

	_, err := ReadStdin()
	if err == nil {
		t.Fatal("invalid json should error")
	}
}

func TestToSimConfigGridded(t *testing.T) {
	in := Input{
		Length:          1000,
		Diameter:        0.5,
		WaveSpeed:       1000,
		Friction:        0.02,
		ReservoirHead:   50,
		InitialVelocity: 1.5,
		CloseTime:       0.1,
		Segments:        20,
	}
	cfg, err := in.ToSimConfig()
	if err != nil {
		t.Fatalf("ToSimConfig: %v", err)
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("cfg invalid: %v", err)
	}
	if cfg.Nodes != 21 {
		t.Fatalf("nodes want 21, got %d", cfg.Nodes)
	}
}

func TestToSimConfigAutoOpening(t *testing.T) {
	in := Input{
		Length:          1000,
		Diameter:        0.5,
		WaveSpeed:       1000,
		ReservoirHead:   50,
		InitialVelocity: 1.5,
		CloseTime:       0.1,
	}
	cfg, err := in.ToSimConfig()
	if err != nil {
		t.Fatalf("ToSimConfig: %v", err)
	}
	if cfg.Valve.InitialOpening <= 0 || cfg.Valve.InitialOpening > 1 {
		t.Fatalf("auto opening out of range: %v", cfg.Valve.InitialOpening)
	}
}

func TestValidateMissingHead(t *testing.T) {
	in := Input{Length: 1000, Diameter: 0.5, WaveSpeed: 1000, InitialVelocity: 1.5, CloseTime: 0.1}
	if err := in.Validate(); err == nil {
		t.Fatal("missing reservoir head should fail")
	}
}
