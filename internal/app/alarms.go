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
		if cerr := ctx.Err(); cerr != nil {
			return model.Wrap("app", "canceled", cerr)
		}
		return fmt.Errorf("kiln temp alarm: zone exceeded at %.1fC: %w", celsius, err)
	}
	return nil
}
