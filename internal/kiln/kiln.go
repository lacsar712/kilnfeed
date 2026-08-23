package kiln

import (
	"context"
	"sync"

	"github.com/lacsar712/kilnfeed/internal/clock"
	"github.com/lacsar712/kilnfeed/internal/model"
)

type Controller struct {
	mu            sync.RWMutex
	id            model.KilnID
	state         model.KilnState
	clk           clock.Clock
	rotationRPM   float64
	minRPM        float64
	readyTempC    float64
	zones         map[model.ZoneID]model.ZoneReading
	totalFedKg    float64
	onTransition  func(ctx context.Context, id model.KilnID, from, to model.KilnState) error
}

func NewController(id model.KilnID, clk clock.Clock, minRPM, readyTempC float64) *Controller {
	return &Controller{
		id: id, clk: clk, state: model.KilnCold,
		minRPM: minRPM, readyTempC: readyTempC,
		zones: make(map[model.ZoneID]model.ZoneReading),
	}
}

func (c *Controller) ID() model.KilnID       { return c.id }
func (c *Controller) State() model.KilnState { return c.state }
func (c *Controller) RotationRPM() float64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.rotationRPM
}

func (c *Controller) SetTransitionHook(fn func(ctx context.Context, id model.KilnID, from, to model.KilnState) error) {
	c.onTransition = fn
}

func (c *Controller) SetRotationRPM(rpm float64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.rotationRPM = rpm
}

func (c *Controller) RecordZone(zone model.ZoneID, tempC float64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.zones[zone] = model.ZoneReading{Zone: zone, C: tempC, At: c.clk.Now()}
}

func (c *Controller) ZoneReadings() []model.ZoneReading {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]model.ZoneReading, 0, len(c.zones))
	for _, z := range c.zones {
		out = append(out, z)
	}
	return out
}

func (c *Controller) MaxZoneTemp() float64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	var max float64
	for _, z := range c.zones {
		if z.C > max {
			max = z.C
		}
	}
	return max
}

func (c *Controller) ReadyForFeed() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.rotationRPM < c.minRPM {
		return false
	}
	if c.state != model.KilnReady && c.state != model.KilnFeeding {
		return false
	}
	for _, z := range c.zones {
		if z.C < c.readyTempC {
			return false
		}
	}
	return true
}

func (c *Controller) Transition(ctx context.Context, to model.KilnState) error {
	c.mu.Lock()
	prev := c.state
	if c.onTransition != nil {
		if err := c.onTransition(ctx, c.id, prev, to); err != nil {
			c.mu.Unlock()
			return model.Wrap("kiln", "transition_hook", err)
		}
	}
	c.state = to
	c.mu.Unlock()
	return nil
}

func (c *Controller) AccumulateFed(kg float64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.totalFedKg += kg
}

func (c *Controller) TotalFedKg() float64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.totalFedKg
}

func (c *Controller) Snapshot(feedState model.FeedState, feeders []model.FeederAssignment) model.KilnSnapshot {
	c.mu.RLock()
	defer c.mu.RUnlock()
	zones := make([]model.ZoneReading, 0, len(c.zones))
	for _, z := range c.zones {
		zones = append(zones, z)
	}
	fcopy := make([]model.FeederAssignment, len(feeders))
	copy(fcopy, feeders)
	return model.KilnSnapshot{
		ID:          c.id,
		State:       c.state,
		FeedState:   feedState,
		Feeders:     fcopy,
		RotationRPM: c.rotationRPM,
		ZoneTemps:   zones,
		TotalFedKg:  c.totalFedKg,
		UpdatedAt:   c.clk.Now(),
	}
}
