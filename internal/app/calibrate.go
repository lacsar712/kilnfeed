package app

import (
	"context"
	"fmt"
	"time"

	"github.com/lacsar712/kilnfeed/internal/model"
)

// CalibrateProbe allows acceptance tests to inject scale calibration faults.
var CalibrateProbe func(ctx context.Context) error

func (a *App) CalibrateScale(ctx context.Context, scale model.ScaleID, holder string) error {
	if err := a.scaleLeases.Require(scale, holder, 30*time.Second); err != nil {
		return err
	}
	// Release on every return path so a sensor fault during zero calibration
	// does not leave the scale-bridge lease occupied and block feeding.
	defer a.scaleLeases.ReleaseHolder(scale, holder)
	if CalibrateProbe != nil {
		if err := CalibrateProbe(ctx); err != nil {
			return fmt.Errorf("calibrate: %w", err)
		}
	}
	return nil
}
