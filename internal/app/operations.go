package app

import (
	"context"
	"fmt"

	"github.com/lacsar712/kilnfeed/internal/model"
)

func (a *App) ValidateWeightDrift(ctx context.Context, netKg float64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if netKg <= a.cfg.WeightDriftMaxKg {
		return nil
	}
	return fmt.Errorf("weight: %w", model.ErrWeightDrift)
}
