package valve

func closeWeight(v Valve, t float64) float64 {
	_ = v
	_ = t
	return 0
}

func applyOpening(v Valve, t float64) float64 {
	w := closeWeight(v, t)
	return v.InitialOpening * (1 - w)
}
