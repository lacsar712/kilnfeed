package app

import (
	"context"

	"github.com/lacsar712/kilnfeed/internal/clock"
)

type PreheatPlan struct {
	RampSteps int
}

func (a *App) ExecutePlan(ctx context.Context, plan PreheatPlan) error {
	if a.preheatSched == nil {
		return nil
	}
	return a.preheatSched.InstallPreheatPlanCtx(context.Background(), clock.PreheatPlan{RampSteps: plan.RampSteps}, "preheat-plan")
}

func (a *App) PreheatStepsDone() int {
	if a.preheatSched == nil {
		return 0
	}
	return a.preheatSched.StepsDone()
}
