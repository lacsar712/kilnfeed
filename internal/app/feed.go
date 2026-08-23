package app

import (
	"context"
	"time"

	"github.com/lacsar712/kilnfeed/internal/clock"
	"github.com/lacsar712/kilnfeed/internal/feeder"
)

type FeedRamp struct {
	clk   clock.Clock
	tick  time.Duration
	steps int
}

func NewFeedRamp(clk clock.Clock, tick time.Duration, steps int) *FeedRamp {
	if steps <= 0 {
		steps = 40
	}
	return &FeedRamp{clk: clk, tick: tick, steps: steps}
}

func (r *FeedRamp) Ramp(ctx context.Context, coord *feeder.Coordinator, target float64) error {
	step := target / float64(r.steps)
	if step <= 0 {
		step = 0.5
	}
	cur := 0.0
	for cur < target {
		select {
		case <-ctx.Done():
			return context.Cause(ctx)
		default:
		}
		cur += step
		if cur > target {
			cur = target
		}
		coord.ObserveAllRates(cur)
		if pc, ok := r.clk.(*clock.ProcessClock); ok {
			pc.Step()
		}
		time.Sleep(2 * time.Millisecond)
	}
	return nil
}

func (a *App) RunFeedRamp(ctx context.Context, target float64) error {
	return a.feedRamp.Ramp(ctx, a.feedCoord, target)
}

func (a *App) TotalFeedRateTPH() float64 {
	return a.feedCoord.TotalRateTPH()
}
