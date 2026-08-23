package interlock

import (
	"context"
	"testing"
	"time"

	"github.com/lacsar712/kilnfeed/internal/clock"
	"github.com/lacsar712/kilnfeed/internal/kiln"
	"github.com/lacsar712/kilnfeed/internal/model"
	"github.com/lacsar712/kilnfeed/internal/weigh"
)

func TestGateLockLease(t *testing.T) {
	now := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	lock := NewGateLock(func() time.Time { return now })
	gate := model.GateID("gate-1")
	release, ok := lock.TryAcquire(gate, time.Minute)
	if !ok {
		t.Fatal("expected acquire")
	}
	_, ok2 := lock.TryAcquire(gate, time.Minute)
	if ok2 {
		t.Fatal("expected busy")
	}
	if lock.Hits() != 1 {
		t.Fatal("expected hit count")
	}
	release()
	_, ok3 := lock.TryAcquire(gate, time.Minute)
	if !ok3 {
		t.Fatal("expected re-acquire after release")
	}
}

func TestGuardFeedStart(t *testing.T) {
	start := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	clk := clock.NewProcessClock(start, 50*time.Millisecond)
	kilnID := model.KilnID("k")
	ctrl := kiln.NewController(kilnID, clk, 0.5, 800)
	ctrl.SetRotationRPM(1.0)
	ctrl.Transition(context.Background(), model.KilnReady)
	z, _ := model.ParseZoneID(kilnID, 0)
	ctrl.RecordZone(z, 900)
	scale := weigh.NewScale(model.ScaleID("s1"), clk, 100*time.Millisecond)
	for i := 0; i < 5; i++ {
		scale.ObserveGross(500)
		clk.Advance(50 * time.Millisecond)
	}
	g := NewGuard(ctrl, scale)
	if err := g.AllowFeedStart(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestGuardKilnNotReady(t *testing.T) {
	clk := clock.NewProcessClock(time.Now(), time.Millisecond)
	ctrl := kiln.NewController(model.KilnID("k"), clk, 0.5, 800)
	scale := weigh.NewScale(model.ScaleID("s1"), clk, time.Millisecond)
	scale.ObserveGross(100)
	g := NewGuard(ctrl, scale)
	if err := g.AllowFeedStart(context.Background()); err == nil {
		t.Fatal("expected kiln not ready")
	}
}
