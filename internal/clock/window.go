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
	return WindowElapsed(w.clk, anchor, w.duration)
}

func (w *PreheatWindow) Require(anchor time.Time) error {
	if w.Active(anchor) {
		return nil
	}
	return model.ErrPreheatHold
}
