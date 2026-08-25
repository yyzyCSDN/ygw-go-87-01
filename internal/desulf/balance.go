package desulf

func (d *Desulf) RemovalEfficiency() float64 {
	d.mu.Lock()
	defer d.mu.Unlock()
	rate := d.dose.Rate
	if rate <= 0 {
		return 0
	}
	efficiency := 1 - (0.15 / rate)
	if efficiency < 0 {
		return 0
	}
	return efficiency
}

func (d *Desulf) SlurryConsumption(so2 float64) float64 {
	return so2 * d.RemovalEfficiency() * 0.8
}
