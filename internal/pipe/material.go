package pipe

import "math"

type Material struct {
	Name      string
	WaveSpeed float64
}

func SteelWater() Material {
	return Material{Name: "steel-water", WaveSpeed: 1200}
}

func DuctileIronWater() Material {
	return Material{Name: "ductile-iron-water", WaveSpeed: 1000}
}

func PVCWater() Material {
	return Material{Name: "pvc-water", WaveSpeed: 400}
}

func HDPEWater() Material {
	return Material{Name: "hdpe-water", WaveSpeed: 300}
}

func WaveSpeedJoukowski(bulkModulus, density, wallThickness, diameter, youngModulus float64) float64 {
	if density <= 0 {
		return 0
	}
	den := 1 + bulkModulus/wallThickness*diameter/youngModulus
	if den <= 0 {
		return 0
	}
	return math.Sqrt(bulkModulus / density / den)
}

func BulkModulusWater() float64 {
	return 2.2e9
}

func DensityWater() float64 {
	return 1000
}

func PressureFromHead(h, density float64) float64 {
	return h * density * 9.81
}

func HeadFromPressure(p, density float64) float64 {
	if density <= 0 {
		return 0
	}
	return p / (density * 9.81)
}

func VelocityHead(v float64) float64 {
	return v * v / (2 * 9.81)
}

func MachNumber(v, waveSpeed float64) float64 {
	if waveSpeed <= 0 {
		return 0
	}
	return v / waveSpeed
}

func FroudeNumber(v, diameter float64) float64 {
	if diameter <= 0 {
		return 0
	}
	return v / math.Sqrt(9.81*diameter)
}

func PeriodMultiples(period float64, n int) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = float64(i+1) * period
	}
	return out
}

func TimeInPeriods(t, period float64) float64 {
	if period <= 0 {
		return 0
	}
	return t / period
}

func CycleCount(t, period float64) int {
	if period <= 0 {
		return 0
	}
	return int(t / period)
}

func Frequency(period float64) float64 {
	if period <= 0 {
		return 0
	}
	return 1 / period
}
