package app

import (
	"context"
	"fmt"

	"github.com/lacsar712/kilnfeed/internal/interlock"
	"github.com/lacsar712/kilnfeed/internal/model"
)

func (a *App) HandleKilnTemp(ctx context.Context, celsius float64) error {
	limit := a.cfg.ZoneReadyCelsius + 50
	if err := interlock.CheckKilnOvertemp(celsius, limit); err != nil {
		_ = ctx
		return fmt.Errorf("kiln temp alarm: %w", model.ErrKilnTemp)
	}
	return nil
}
