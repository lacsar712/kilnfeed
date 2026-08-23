package alarms

import (
	"context"
	"testing"
	"time"

	"github.com/lacsar712/kilnfeed/internal/clock"
	"github.com/lacsar712/kilnfeed/internal/model"
)

func TestEmitterRaise(t *testing.T) {
	reg := NewRegistry()
	reg.Register(model.AlarmCode("KILN_TRIP"), 3)
	clk := clock.NewProcessClock(time.Now(), time.Millisecond)
	em := NewEmitter(reg, clk, 4)
	if err := em.Raise(context.Background(), "KILN_TRIP", model.KilnID("k1"), 0); err != nil {
		t.Fatal(err)
	}
	if em.Count() != 1 {
		t.Fatal("expected one alarm")
	}
	recent := em.Recent()
	if recent[0].Severity != 3 {
		t.Fatalf("severity %d", recent[0].Severity)
	}
}

func TestEmitterBufferCap(t *testing.T) {
	clk := clock.NewProcessClock(time.Now(), time.Millisecond)
	em := NewEmitter(NewRegistry(), clk, 2)
	for i := 0; i < 5; i++ {
		_ = em.Raise(context.Background(), "TEST", model.KilnID("k"), 1)
	}
	if em.Count() != 2 {
		t.Fatalf("cap %d", em.Count())
	}
}
