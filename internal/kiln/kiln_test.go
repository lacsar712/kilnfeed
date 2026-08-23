package kiln

import (
	"context"
	"testing"
	"time"

	"github.com/lacsar712/kilnfeed/internal/clock"
	"github.com/lacsar712/kilnfeed/internal/model"
)

func TestControllerReadyForFeed(t *testing.T) {
	start := time.Date(2024, 4, 1, 0, 0, 0, 0, time.UTC)
	clk := clock.NewProcessClock(start, 10*time.Millisecond)
	kilnID := model.KilnID("kiln-test")
	ctrl := NewController(kilnID, clk, 0.5, 800)
	ctrl.SetRotationRPM(1.2)
	ctrl.Transition(context.Background(), model.KilnReady)
	z1, _ := model.ParseZoneID(kilnID, 0)
	z2, _ := model.ParseZoneID(kilnID, 1)
	ctrl.RecordZone(z1, 900)
	ctrl.RecordZone(z2, 910)
	if !ctrl.ReadyForFeed() {
		t.Fatal("expected ready for feed")
	}
	ctrl.SetRotationRPM(0.1)
	if ctrl.ReadyForFeed() {
		t.Fatal("low rpm should block feed")
	}
}

func TestRotationMonitorStable(t *testing.T) {
	clk := clock.NewProcessClock(time.Now(), time.Millisecond)
	mon := NewRotationMonitor(clk, 0.5)
	for i := 0; i < 8; i++ {
		mon.Observe(1.0)
	}
	if !mon.Stable() {
		t.Fatal("expected stable rotation")
	}
}

func TestZoneRegistryGradient(t *testing.T) {
	kilnID := model.KilnID("k1")
	z1, _ := model.ParseZoneID(kilnID, 0)
	z2, _ := model.ParseZoneID(kilnID, 1)
	reg := NewZoneRegistry([]model.ZoneID{z1, z2})
	reg.Update(model.ZoneReading{Zone: z1, C: 800})
	reg.Update(model.ZoneReading{Zone: z2, C: 900})
	if reg.Gradient() != 100 {
		t.Fatalf("gradient %v", reg.Gradient())
	}
	if !reg.AllAbove(750) {
		t.Fatal("all above threshold")
	}
}

func TestWarmupProgress(t *testing.T) {
	zones := []model.ZoneReading{{C: 400}, {C: 600}}
	p := WarmupProgress(zones, 800)
	if p < 0.5 || p > 0.7 {
		t.Fatalf("progress %v", p)
	}
}

func TestBuildDefaultZones(t *testing.T) {
	ids, err := BuildDefaultZones(model.KilnID("k"), 3)
	if err != nil || len(ids) != 3 {
		t.Fatalf("zones: %v %v", ids, err)
	}
}
