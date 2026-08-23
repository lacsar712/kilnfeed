package stats

import (
	"testing"
	"time"

	"github.com/lacsar712/kilnfeed/internal/clock"
	"github.com/lacsar712/kilnfeed/internal/model"
)

func TestAccumulatorSnapshot(t *testing.T) {
	start := time.Date(2024, 8, 1, 0, 0, 0, 0, time.UTC)
	clk := clock.NewProcessClock(start, time.Millisecond)
	acc := NewAccumulator(model.KilnID("k1"), clk)
	acc.RecordSample(100, 5)
	acc.RecordSample(50, 8)
	acc.RecordTrim()
	snap := acc.Snapshot()
	if snap.TotalNetKg != 150 || snap.TrimEvents != 1 {
		t.Fatalf("snap %+v", snap)
	}
	if snap.PeakRateTPH != 8 {
		t.Fatalf("peak %v", snap.PeakRateTPH)
	}
}

func TestRegistryFor(t *testing.T) {
	clk := clock.NewProcessClock(time.Now(), time.Millisecond)
	reg := NewRegistry(clk)
	a1 := reg.For(model.KilnID("k1"))
	a2 := reg.For(model.KilnID("k1"))
	if a1 != a2 {
		t.Fatal("expected same accumulator")
	}
	a1.RecordSample(10, 2)
	all := reg.SnapshotAll()
	if len(all) != 1 {
		t.Fatal("expected one snapshot")
	}
}

func TestAggregate(t *testing.T) {
	s1 := model.FeedStats{TotalNetKg: 100, PeakRateTPH: 5, SampleCount: 2}
	s2 := model.FeedStats{TotalNetKg: 200, PeakRateTPH: 7, SampleCount: 3}
	agg := Aggregate([]model.FeedStats{s1, s2})
	if agg.TotalNetKg != 300 || agg.PeakRateTPH != 7 {
		t.Fatalf("agg %+v", agg)
	}
}
