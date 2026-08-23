package stats

import (
	"sync"

	"github.com/lacsar712/kilnfeed/internal/clock"
	"github.com/lacsar712/kilnfeed/internal/model"
)

type Registry struct {
	mu   sync.RWMutex
	acc  map[model.KilnID]*Accumulator
	clk  clock.Clock
}

func NewRegistry(clk clock.Clock) *Registry {
	return &Registry{acc: make(map[model.KilnID]*Accumulator), clk: clk}
}

func (r *Registry) For(kiln model.KilnID) *Accumulator {
	r.mu.Lock()
	defer r.mu.Unlock()
	if a, ok := r.acc[kiln]; ok {
		return a
	}
	a := NewAccumulator(kiln, r.clk)
	r.acc[kiln] = a
	return a
}

func (r *Registry) SnapshotAll() []model.FeedStats {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]model.FeedStats, 0, len(r.acc))
	for _, a := range r.acc {
		out = append(out, a.Snapshot())
	}
	return out
}

func (r *Registry) Merge(dst, src model.FeedStats) model.FeedStats {
	out := dst
	out.TotalNetKg += src.TotalNetKg
	out.SampleCount += src.SampleCount
	out.TrimEvents += src.TrimEvents
	out.InterlockHits += src.InterlockHits
	if src.PeakRateTPH > out.PeakRateTPH {
		out.PeakRateTPH = src.PeakRateTPH
	}
	if src.WindowStart.Before(out.WindowStart) {
		out.WindowStart = src.WindowStart
	}
	if src.WindowEnd.After(out.WindowEnd) {
		out.WindowEnd = src.WindowEnd
	}
	return out
}

func Aggregate(stats []model.FeedStats) model.FeedStats {
	if len(stats) == 0 {
		return model.FeedStats{}
	}
	reg := NewRegistry(nil)
	merged := stats[0]
	for i := 1; i < len(stats); i++ {
		merged = reg.Merge(merged, stats[i])
	}
	return merged
}
