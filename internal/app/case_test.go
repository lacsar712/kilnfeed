package app

import (
	"context"
	"testing"
	"time"

	"github.com/lacsar712/kilnfeed/internal/config"
)

func TestCase(t *testing.T) {
	cfg := config.Default()
	cfg.PreheatPlanSteps = 80
	a, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = a.ExecutePlan(ctx, PreheatPlan{RampSteps: cfg.PreheatPlanSteps})
	}()
	time.Sleep(5 * time.Millisecond)
	cancel()
	<-done
	if a.PreheatStepsDone() >= cfg.PreheatPlanSteps {
		t.Fatalf("preheat plan finished after cancel: %d steps", a.PreheatStepsDone())
	}
}
