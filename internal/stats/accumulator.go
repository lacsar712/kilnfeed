package stats

import (
	"sync"
	"time"

	"github.com/lacsar712/kilnfeed/internal/clock"
	"github.com/lacsar712/kilnfeed/internal/model"
)

type Accumulator struct {
	mu            sync.Mutex
	clk           clock.Clock
	kiln          model.KilnID
	windowStart   time.Time
	totalNetKg    float64
	peakRateTPH   float64
	sampleCount   int64
	trimEvents    int64
	interlockHits int64
}

func NewAccumulator(kiln model.KilnID, clk clock.Clock) *Accumulator {
	return &Accumulator{kiln: kiln, clk: clk, windowStart: clk.Now()}
}

func (a *Accumulator) RecordSample(netKgDelta float64, rateTPH float64) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.totalNetKg += netKgDelta
	a.sampleCount++
	if rateTPH > a.peakRateTPH {
		a.peakRateTPH = rateTPH
	}
}

func (a *Accumulator) RecordTrim() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.trimEvents++
}

func (a *Accumulator) RecordInterlockHit() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.interlockHits++
}

func (a *Accumulator) ResetWindow() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.windowStart = a.clk.Now()
	a.totalNetKg = 0
	a.peakRateTPH = 0
	a.sampleCount = 0
	a.trimEvents = 0
	a.interlockHits = 0
}

func (a *Accumulator) Snapshot() model.FeedStats {
	a.mu.Lock()
	defer a.mu.Unlock()
	now := a.clk.Now()
	elapsed := now.Sub(a.windowStart)
	var mean float64
	if elapsed > 0 {
		hours := elapsed.Hours()
		if hours > 0 {
			mean = a.totalNetKg / 1000 / hours
		}
	}
	return model.FeedStats{
		Kiln:          a.kiln,
		WindowStart:   a.windowStart,
		WindowEnd:     now,
		TotalNetKg:    a.totalNetKg,
		MeanRateTPH:   mean,
		PeakRateTPH:   a.peakRateTPH,
		SampleCount:   a.sampleCount,
		TrimEvents:    a.trimEvents,
		InterlockHits: a.interlockHits,
	}
}

func (a *Accumulator) WindowDuration() time.Duration {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.clk.Now().Sub(a.windowStart)
}

func (a *Accumulator) SampleCount() int64 {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.sampleCount
}
