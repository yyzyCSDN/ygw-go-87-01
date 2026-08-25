package denox

func (d *Denox) RemovalEfficiency() float64 {
	d.mu.Lock()
	defer d.mu.Unlock()
	rate := d.dose.Rate
	if rate <= 0 {
		return 0
	}
	efficiency := 1 - (0.2 / rate)
	if efficiency < 0 {
		return 0
	}
	return efficiency
}

func (d *Denox) AmmoniaConsumption(nox float64) float64 {
	return nox * d.RemovalEfficiency() * 0.35
}
