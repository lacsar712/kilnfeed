package weigh

import (
	"sync"
	"time"

	"github.com/lacsar712/kilnfeed/internal/clock"
	"github.com/lacsar712/kilnfeed/internal/model"
)

type Scale struct {
	mu         sync.RWMutex
	id         model.ScaleID
	clk        clock.Clock
	grossKg    float64
	tareKg     float64
	stable     bool
	stableSince time.Time
	stableNeed  time.Duration
	lastAt     time.Time
	history    []float64
}

func NewScale(id model.ScaleID, clk clock.Clock, stableNeed time.Duration) *Scale {
	return &Scale{
		id: id, clk: clk, stableNeed: stableNeed,
		history: make([]float64, 0, 16),
	}
}

func (s *Scale) ID() model.ScaleID { return s.id }

func (s *Scale) ObserveGross(kg float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.clk.Now()
	s.grossKg = kg
	s.lastAt = now
	s.history = append(s.history, kg)
	if len(s.history) > 16 {
		s.history = s.history[1:]
	}
	s.evaluateStability(now)
}

func (s *Scale) evaluateStability(now time.Time) {
	if len(s.history) < 3 {
		s.stable = false
		return
	}
	span := s.history[len(s.history)-1] - s.history[0]
	if span > 2 {
		s.stable = false
		s.stableSince = time.Time{}
		return
	}
	if s.stableSince.IsZero() {
		s.stableSince = now
	}
	s.stable = now.Sub(s.stableSince) >= s.stableNeed
}

func (s *Scale) SetTare(kg float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tareKg = kg
}

func (s *Scale) Tare() float64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.tareKg
}

func (s *Scale) NetKg() float64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.grossKg - s.tareKg
}

func (s *Scale) Stable() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.stable
}

func (s *Scale) Reading() model.ScaleReading {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return model.ScaleReading{
		Scale:   s.id,
		GrossKg: s.grossKg,
		NetKg:   s.grossKg - s.tareKg,
		TareKg:  s.tareKg,
		Stable:  s.stable,
		At:      s.lastAt,
	}
}

func (s *Scale) ResetStability() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stable = false
	s.stableSince = time.Time{}
	s.history = s.history[:0]
}
