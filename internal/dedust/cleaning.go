package dedust

type CleaningPolicy struct {
	Threshold float64
	Interval  int
}

func DefaultCleaningPolicy() CleaningPolicy {
	return CleaningPolicy{Threshold: 1.2, Interval: 3600}
}

func (p CleaningPolicy) ShouldClean(pressure float64) bool {
	return pressure >= p.Threshold
}
