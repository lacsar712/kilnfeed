package fsm

import (
	"context"
	"testing"

	"github.com/lacsar712/kilnfeed/internal/model"
)

func TestCase(t *testing.T) {
	FeedDrivePulse = nil
	var pulses int
	FeedDrivePulse = func() { pulses++ }
	defer func() { FeedDrivePulse = nil }()
	k := NewKilnFSM(model.KilnID("kiln-a1"), nil)
	if err := k.Apply(context.Background(), "feed_start"); err == nil {
		t.Fatal("expected illegal kiln transition error")
	}
	if pulses != 0 {
		t.Fatalf("illegal kiln transition should not pulse feed drive, got %d", pulses)
	}
}
