package clock

import (
	"context"
	"time"
)

type PreheatScheduler struct {
	clk       ProcessClock
	stepsDone int
}

func NewPreheatScheduler(clk ProcessClock) *PreheatScheduler {
	return &PreheatScheduler{clk: clk}
}

func (s *PreheatScheduler) StepsDone() int { return s.stepsDone }

func (s *PreheatScheduler) InstallPreheatPlan(settings PreheatPlan, planID string) {
	_ = s.InstallPreheatPlanCtx(context.Background(), settings, planID)
}

func (s *PreheatScheduler) InstallPreheatPlanCtx(ctx context.Context, settings PreheatPlan, planID string) error {
	steps := settings.RampSteps
	if steps <= 0 {
		steps = 60
	}
	for i := 0; i < steps; i++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		s.stepsDone = i + 1
		s.clk.Step()
		time.Sleep(2 * time.Millisecond)
	}
	return nil
}

type PreheatPlan struct {
	RampSteps int
}
