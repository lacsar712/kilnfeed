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
	if CalibrateProbe != nil {
		if err := CalibrateProbe(ctx); err != nil {
			a.scaleLeases.ReleaseHolder(scale, holder)
			return fmt.Errorf("calibrate: %w", err)
		}
	}
	a.scaleLeases.ReleaseHolder(scale, holder)
	return nil
}
