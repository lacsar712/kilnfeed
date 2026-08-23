package kiln

import (
	"math"
	"sync"
	"time"

	"github.com/lacsar712/kilnfeed/internal/clock"
	"github.com/lacsar712/kilnfeed/internal/model"
)

type RotationMonitor struct {
	mu       sync.Mutex
	clk      clock.Clock
	rpm      float64
	samples  []float64
	lastAt   time.Time
	minRPM   float64
	stable   bool
}

func NewRotationMonitor(clk clock.Clock, minRPM float64) *RotationMonitor {
	return &RotationMonitor{clk: clk, minRPM: minRPM, samples: make([]float64, 0, 32)}
}

func (m *RotationMonitor) Observe(rpm float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.rpm = rpm
	m.lastAt = m.clk.Now()
	m.samples = append(m.samples, rpm)
	if len(m.samples) > 32 {
		m.samples = m.samples[1:]
	}
	m.stable = m.evaluateStable()
}

func (m *RotationMonitor) evaluateStable() bool {
	if len(m.samples) < 4 {
		return false
	}
	mean := 0.0
	for _, s := range m.samples {
		mean += s
	}
	mean /= float64(len(m.samples))
	var varSum float64
	for _, s := range m.samples {
		d := s - mean
		varSum += d * d
	}
	std := math.Sqrt(varSum / float64(len(m.samples)))
	return std < 0.05 && mean >= m.minRPM
}

func (m *RotationMonitor) RPM() float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.rpm
}

func (m *RotationMonitor) Stable() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.stable
}

func (m *RotationMonitor) LastAt() time.Time {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.lastAt
}

func (m *RotationMonitor) BelowMin() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.rpm < m.minRPM
}

func WarmupProgress(zones []model.ZoneReading, targetC float64) float64 {
	if len(zones) == 0 || targetC <= 0 {
		return 0
	}
	var sum float64
	for _, z := range zones {
		sum += z.C / targetC
	}
	p := sum / float64(len(zones))
	if p > 1 {
		return 1
	}
	return p
}
