package fsm

import (
	"context"
	"testing"

	"github.com/lacsar712/kilnfeed/internal/model"
)

func TestFeedFSMSequence(t *testing.T) {
	id := model.KilnID("k1")
	fsm := NewFeedFSM(id, nil)
	ctx := context.Background()
	if err := fsm.Apply(ctx, "tare"); err != nil {
		t.Fatal(err)
	}
	if fsm.State() != model.FeedTaring {
		t.Fatalf("state %s", fsm.State())
	}
	if err := fsm.Apply(ctx, "stable"); err != nil {
		t.Fatal(err)
	}
	if err := fsm.Apply(ctx, "dose_ok"); err != nil {
		t.Fatal(err)
	}
	if fsm.State() != model.FeedRunning {
		t.Fatal("expected running")
	}
}

func TestKilnFSMWarmReady(t *testing.T) {
	id := model.KilnID("k1")
	fsm := NewKilnFSM(id, nil)
	ctx := context.Background()
	if err := fsm.Apply(ctx, "warm"); err != nil {
		t.Fatal(err)
	}
	if err := fsm.Apply(ctx, "ready"); err != nil {
		t.Fatal(err)
	}
	if fsm.State() != model.KilnReady {
		t.Fatal("expected ready")
	}
}

func TestIllegalTransition(t *testing.T) {
	fsm := NewFeedFSM(model.KilnID("k"), nil)
	if err := fsm.Apply(context.Background(), "dose_ok"); err == nil {
		t.Fatal("expected illegal transition")
	}
}

func TestFeedEvents(t *testing.T) {
	ev := FeedEvents(model.FeedIdle)
	if len(ev) == 0 {
		t.Fatal("expected events from idle")
	}
}
