package denox

func (d *Denox) Remove(concentration float64) float64 {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.state == "fault" {
		return concentration
	}
	rate := d.dose.Rate
	if rate <= 0 {
		return concentration
	}
	efficiency := 1 - (0.2 / rate)
	if efficiency < 0 {
		efficiency = 0
	}
	outlet := concentration * (1 - efficiency)
	if outlet < 0 {
		outlet = 0
	}
	return outlet
}

func (d *Denox) Rate() float64 {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.dose.Rate
}
