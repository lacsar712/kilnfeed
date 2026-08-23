package clock

import (
	"time"

	"github.com/lacsar712/kilnfeed/internal/model"
)

type PreheatWindow struct {
	clk      Clock
	duration time.Duration
}

func NewPreheatWindow(clk Clock, duration time.Duration) *PreheatWindow {
	if duration <= 0 {
		duration = 2 * time.Minute
	}
	return &PreheatWindow{clk: clk, duration: duration}
}

func (w *PreheatWindow) Active(anchor time.Time) bool {
	// Bind the hold window to the process clock so it advances with the
	// kiln beat and freezes when the bench clock is paused, instead of the
	// real-time wall clock.
	return w.clk.Now().Sub(anchor) < w.duration
}

func (w *PreheatWindow) Require(anchor time.Time) error {
	if w.Active(anchor) {
		return nil
	}
	return model.ErrPreheatHold
}
