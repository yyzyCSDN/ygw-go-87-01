package dedust

import "sync"

type Baghouse struct {
	mu        sync.Mutex
	bags      int
	cycles    int
	clogged   float64
	threshold float64
}

func NewBaghouse(bags int) *Baghouse {
	return &Baghouse{
		bags:      bags,
		threshold: 1.2,
	}
}

func (b *Baghouse) Filter(particles float64) float64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.bags <= 0 {
		return particles
	}
	b.clogged += particles * 0.001
	removed := particles * 0.98
	if removed < 0 {
		removed = 0
	}
	return removed
}

func (b *Baghouse) PressureDrop() float64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return 0.4 + b.clogged
}

func (b *Baghouse) NeedsCleaning() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.PressureDropLocked() >= b.threshold
}

func (b *Baghouse) Clean() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.cycles++
	b.clogged = 0
	return b.cycles
}

func (b *Baghouse) PressureDropLocked() float64 {
	return 0.4 + b.clogged
}

func (b *Baghouse) Cycles() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.cycles
}

func (b *Baghouse) Capacity() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.bags
}

func (b *Baghouse) Utilization() float64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.bags <= 0 {
		return 0
	}
	return b.clogged / b.threshold
}
