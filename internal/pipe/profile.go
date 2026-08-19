package pipe

import "math"

type Profile struct {
	X       float64
	Head    float64
	Velocity float64
}

func LineProfile(length, h0, v0 float64, n int) []Profile {
	if n < 2 {
		n = 2
	}
	out := make([]Profile, n)
	for i := 0; i < n; i++ {
		out[i] = Profile{
			X:        float64(i) * length / float64(n-1),
			Head:     h0,
			Velocity: v0,
		}
	}
	return out
}

func (p Pipe) InitialProfile(n int) []Profile {
	return LineProfile(p.Length, 0, 0, n)
}

func MaxHeadProfile(profiles []Profile) float64 {
	mx := math.Inf(-1)
	for _, p := range profiles {
		if p.Head > mx {
			mx = p.Head
		}
	}
	return mx
}

func MaxVelProfile(profiles []Profile) float64 {
	mx := math.Inf(-1)
	for _, p := range profiles {
		if math.Abs(p.Velocity) > mx {
			mx = math.Abs(p.Velocity)
		}
	}
	return mx
}

func ProfileAt(profiles []Profile, x float64) (Profile, bool) {
	for _, p := range profiles {
		if math.Abs(p.X-x) < 1e-9 {
			return p, true
		}
	}
	return Profile{}, false
}

func SliceProfiles(profiles []Profile, lo, hi float64) []Profile {
	out := []Profile{}
	for _, p := range profiles {
		if p.X >= lo && p.X <= hi {
			out = append(out, p)
		}
	}
	return out
}

func CountProfiles(profiles []Profile) int {
	return len(profiles)
}
