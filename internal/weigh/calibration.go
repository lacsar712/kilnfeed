package weigh

import (
	"sync"

	"github.com/lacsar712/kilnfeed/internal/model"
)

type Calibration struct {
	mu       sync.RWMutex
	scale    model.ScaleID
	zeroKg   float64
	spanKg   float64
	factor   float64
	valid    bool
}

func NewCalibration(scale model.ScaleID) *Calibration {
	return &Calibration{scale: scale, factor: 1.0, valid: true}
}

func (c *Calibration) ApplyZero(rawKg float64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.zeroKg = rawKg
}

func (c *Calibration) ApplySpan(rawKg, knownKg float64) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if knownKg <= 0 {
		return model.Wrap("calibration", "span", model.ErrInvalidID)
	}
	delta := rawKg - c.zeroKg
	if delta <= 0 {
		return model.Wrap("calibration", "span_delta", model.ErrConflict)
	}
	c.spanKg = rawKg
	c.factor = knownKg / delta
	c.valid = true
	return nil
}

func (c *Calibration) Correct(rawKg float64) float64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if !c.valid {
		return rawKg
	}
	return (rawKg - c.zeroKg) * c.factor
}

func (c *Calibration) Factor() float64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.factor
}

func (c *Calibration) Valid() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.valid
}

type CalibrationSet struct {
	mu   sync.RWMutex
	sets map[model.ScaleID]*Calibration
}

func NewCalibrationSet() *CalibrationSet {
	return &CalibrationSet{sets: make(map[model.ScaleID]*Calibration)}
}

func (cs *CalibrationSet) Register(scale model.ScaleID) *Calibration {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	c := NewCalibration(scale)
	cs.sets[scale] = c
	return c
}

func (cs *CalibrationSet) Get(scale model.ScaleID) (*Calibration, bool) {
	cs.mu.RLock()
	defer cs.mu.RUnlock()
	c, ok := cs.sets[scale]
	return c, ok
}
