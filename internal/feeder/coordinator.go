package feeder

import (
	"context"
	"sync"

	"github.com/lacsar712/kilnfeed/internal/clock"
	"github.com/lacsar712/kilnfeed/internal/model"
)

type Coordinator struct {
	mu      sync.RWMutex
	clk     clock.Clock
	screws  []*ScrewFeeder
	belts   []*BeltFeeder
	primary model.FeederID
}

func NewCoordinator(clk clock.Clock) *Coordinator {
	return &Coordinator{clk: clk}
}

func (c *Coordinator) RegisterScrew(f *ScrewFeeder) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.screws = append(c.screws, f)
	if c.primary == "" {
		c.primary = f.ID()
	}
}

func (c *Coordinator) RegisterBelt(f *BeltFeeder) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.belts = append(c.belts, f)
}

func (c *Coordinator) Primary() model.FeederID {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.primary
}

func (c *Coordinator) StartAll(ctx context.Context) error {
	c.mu.RLock()
	screws := append([]*ScrewFeeder(nil), c.screws...)
	belts := append([]*BeltFeeder(nil), c.belts...)
	c.mu.RUnlock()
	for _, s := range screws {
		if err := s.Start(ctx); err != nil {
			return err
		}
	}
	for _, b := range belts {
		if err := b.Start(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (c *Coordinator) StopAll() {
	c.mu.RLock()
	screws := append([]*ScrewFeeder(nil), c.screws...)
	belts := append([]*BeltFeeder(nil), c.belts...)
	c.mu.RUnlock()
	for _, s := range screws {
		s.Stop()
	}
	for _, b := range belts {
		b.Stop()
	}
}

func (c *Coordinator) ValidateAll() error {
	c.mu.RLock()
	screws := append([]*ScrewFeeder(nil), c.screws...)
	belts := append([]*BeltFeeder(nil), c.belts...)
	c.mu.RUnlock()
	for _, s := range screws {
		if err := s.ValidateRate(); err != nil {
			return err
		}
	}
	for _, b := range belts {
		if err := b.ValidateRate(); err != nil {
			return err
		}
	}
	return nil
}

func (c *Coordinator) Assignments() []model.FeederAssignment {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]model.FeederAssignment, 0, len(c.screws)+len(c.belts))
	for _, s := range c.screws {
		out = append(out, s.Assignment())
	}
	for _, b := range c.belts {
		out = append(out, b.Assignment())
	}
	return out
}

func (c *Coordinator) TotalRateTPH() float64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	var sum float64
	for _, s := range c.screws {
		a := s.Assignment()
		sum += a.LastRate
	}
	for _, b := range c.belts {
		a := b.Assignment()
		sum += a.LastRate
	}
	return sum
}

func (c *Coordinator) TrimPrimary(pct float64) bool {
	c.mu.RLock()
	primary := c.primary
	belts := append([]*BeltFeeder(nil), c.belts...)
	c.mu.RUnlock()
	for _, b := range belts {
		if b.ID() == primary {
			b.Trim(pct)
			return true
		}
	}
	return false
}

func (c *Coordinator) ObserveAllRates(ratePerFeeder float64) {
	c.mu.RLock()
	screws := append([]*ScrewFeeder(nil), c.screws...)
	belts := append([]*BeltFeeder(nil), c.belts...)
	c.mu.RUnlock()
	for _, s := range screws {
		s.ObserveRate(ratePerFeeder)
	}
	for _, b := range belts {
		b.ObserveRate(ratePerFeeder)
	}
}

func (c *Coordinator) SetSetpointAll(sp model.RateSetpoint) {
	c.mu.RLock()
	screws := append([]*ScrewFeeder(nil), c.screws...)
	belts := append([]*BeltFeeder(nil), c.belts...)
	c.mu.RUnlock()
	for _, s := range screws {
		s.SetSetpoint(sp)
	}
	for _, b := range belts {
		b.SetSetpoint(sp)
	}
}

func (c *Coordinator) Screws() []*ScrewFeeder {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return append([]*ScrewFeeder(nil), c.screws...)
}

func (c *Coordinator) Belts() []*BeltFeeder {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return append([]*BeltFeeder(nil), c.belts...)
}
