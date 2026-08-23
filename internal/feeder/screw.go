package feeder

import (
	"context"
	"sync"

	"github.com/lacsar712/kilnfeed/internal/clock"
	"github.com/lacsar712/kilnfeed/internal/model"
)

type ScrewFeeder struct {
	mu       sync.RWMutex
	id       model.FeederID
	clk      clock.Clock
	setpoint model.RateSetpoint
	rateTPH  float64
	enabled  bool
	running  bool
	revCount int64
}

func NewScrewFeeder(id model.FeederID, clk clock.Clock, sp model.RateSetpoint) *ScrewFeeder {
	return &ScrewFeeder{id: id, clk: clk, setpoint: sp, enabled: true}
}

func (f *ScrewFeeder) ID() model.FeederID { return f.id }

func (f *ScrewFeeder) SetSetpoint(sp model.RateSetpoint) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.setpoint = sp
}

func (f *ScrewFeeder) Start(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return model.Wrap("screw_feeder", "canceled", err)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.enabled {
		return model.Wrap("screw_feeder", "disabled", model.ErrConflict)
	}
	f.running = true
	return nil
}

func (f *ScrewFeeder) Stop() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.running = false
	f.rateTPH = 0
}

func (f *ScrewFeeder) ObserveRate(tph float64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.rateTPH = tph
	if f.running {
		f.revCount++
	}
}

func (f *ScrewFeeder) ValidateRate() error {
	f.mu.RLock()
	defer f.mu.RUnlock()
	if !f.running {
		return nil
	}
	if !f.setpoint.Within(f.rateTPH) {
		return model.Wrap("screw_feeder", "rate", model.ErrRateSetpoint)
	}
	return nil
}

func (f *ScrewFeeder) Assignment() model.FeederAssignment {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return model.FeederAssignment{
		Feeder:   f.id,
		Kind:     model.FeederScrew,
		Setpoint: f.setpoint,
		Enabled:  f.enabled,
		LastRate: f.rateTPH,
	}
}

func (f *ScrewFeeder) Running() bool {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.running
}

func (f *ScrewFeeder) RevCount() int64 {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.revCount
}
