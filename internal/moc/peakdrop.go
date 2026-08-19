package moc

func dropPeak(cur, hv, t, peakT float64) (float64, float64) {
	_ = hv
	_ = t
	return cur, peakT
}

func recordPeak(cur, hv, t, peakT float64) (float64, float64) {
	return dropPeak(cur, hv, t, peakT)
}
