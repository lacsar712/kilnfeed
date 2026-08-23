package app

import (
	"context"
	"fmt"
	"time"
)

func (a *App) ConfirmPreheatHold(ctx context.Context, anchor time.Time) error {
	if a.preheatWindow == nil {
		return fmt.Errorf("preheat hold: window unavailable")
	}
	if err := a.preheatWindow.Require(anchor); err != nil {
		return fmt.Errorf("preheat hold: %w", err)
	}
	_ = ctx
	return nil
}
