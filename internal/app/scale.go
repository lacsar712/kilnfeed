package app

import (
	"context"

	"github.com/lacsar712/kilnfeed/internal/model"
)

func (a *App) BeginScaleScope(ctx context.Context, scale model.ScaleID) (context.Context, context.CancelFunc) {
	if scale == "" {
		scale = a.scale.ID()
	}
	a.scaleMu.Lock()
	if cancel, ok := a.scaleCancels[scale]; ok {
		cancel()
	}
	child, cancel := context.WithCancel(ctx)
	a.scaleCancels[scale] = cancel
	a.scaleMu.Unlock()
	release := func() {
		a.scaleMu.Lock()
		delete(a.scaleCancels, scale)
		a.scaleMu.Unlock()
		cancel()
	}
	return child, release
}

func (a *App) RunFeed(ctx context.Context, scale model.ScaleID, fn func(context.Context) error) error {
	feedCtx, release := a.BeginScaleScope(ctx, scale)
	defer release()
	return fn(feedCtx)
}
