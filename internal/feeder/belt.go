package feeder

import (
	"context"
	"sync"

	"github.com/lacsar712/kilnfeed/internal/clock"
	"github.com/lacsar712/kilnfeed/internal/model"
)

type BeltFeeder struct {
	mu       sync.RWMutex
	id       model.FeederID
	clk      clock.Clock
	setpoint model.RateSetpoint
	rateTPH  float64
	enabled  bool
	running  bool
	beltPct  float64
}

func NewBeltFeeder(id model.FeederID, clk clock.Clock, sp model.RateSetpoint) *BeltFeeder {
	return &BeltFeeder{id: id, clk: clk, setpoint: sp, enabled: true, beltPct: 0}
}

func (f *BeltFeeder) ID() model.FeederID { return f.id }

func (f *BeltFeeder) SetSetpoint(sp model.RateSetpoint) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.setpoint = sp
}

func (f *BeltFeeder) Start(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return model.Wrap("belt_feeder", "canceled", err)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.enabled {
		return model.Wrap("belt_feeder", "disabled", model.ErrConflict)
	}
	f.running = true
	f.beltPct = 100
	return nil
}

func (f *BeltFeeder) Stop() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.running = false
	f.rateTPH = 0
	f.beltPct = 0
}

func (f *BeltFeeder) Trim(pct float64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	f.beltPct = pct
}

func (f *BeltFeeder) ObserveRate(tph float64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.rateTPH = tph
}

func (f *BeltFeeder) ValidateRate() error {
	f.mu.RLock()
	defer f.mu.RUnlock()
	if !f.running {
		return nil
	}
	if !f.setpoint.Within(f.rateTPH) {
		return model.Wrap("belt_feeder", "rate", model.ErrRateSetpoint)
	}
	return nil
}

func (f *BeltFeeder) Assignment() model.FeederAssignment {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return model.FeederAssignment{
		Feeder:   f.id,
		Kind:     model.FeederBelt,
		Setpoint: f.setpoint,
		Enabled:  f.enabled,
		LastRate: f.rateTPH,
	}
}

func (f *BeltFeeder) BeltPct() float64 {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.beltPct
}
