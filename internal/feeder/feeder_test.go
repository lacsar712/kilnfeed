package feeder

import (
	"context"
	"testing"
	"time"

	"github.com/lacsar712/kilnfeed/internal/clock"
	"github.com/lacsar712/kilnfeed/internal/model"
)

func TestScrewFeederLifecycle(t *testing.T) {
	clk := clock.NewProcessClock(time.Now(), time.Millisecond)
	id, _ := model.ParseFeederID(model.KilnID("k"), "screw-1")
	sp := model.RateSetpoint{TonnesPerHour: 5, TolerancePct: 10}
	f := NewScrewFeeder(id, clk, sp)
	if err := f.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	f.ObserveRate(5)
	if err := f.ValidateRate(); err != nil {
		t.Fatal(err)
	}
	f.Stop()
	if f.Running() {
		t.Fatal("should be stopped")
	}
}

func TestBeltTrim(t *testing.T) {
	clk := clock.NewProcessClock(time.Now(), time.Millisecond)
	id, _ := model.ParseFeederID(model.KilnID("k"), "belt-1")
	f := NewBeltFeeder(id, clk, model.RateSetpoint{TonnesPerHour: 8, TolerancePct: 5})
	if err := f.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	f.Trim(60)
	if f.BeltPct() != 60 {
		t.Fatalf("belt pct %v", f.BeltPct())
	}
}

func TestCoordinatorStartAll(t *testing.T) {
	clk := clock.NewProcessClock(time.Now(), time.Millisecond)
	co := NewCoordinator(clk)
	kiln := model.KilnID("k")
	sid, _ := model.ParseFeederID(kiln, "screw-1")
	bid, _ := model.ParseFeederID(kiln, "belt-1")
	sp := model.RateSetpoint{TonnesPerHour: 6, TolerancePct: 8}
	co.RegisterScrew(NewScrewFeeder(sid, clk, sp))
	co.RegisterBelt(NewBeltFeeder(bid, clk, sp))
	if err := co.StartAll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(co.Assignments()) != 2 {
		t.Fatal("expected 2 feeders")
	}
	co.TrimPrimary(75)
}
