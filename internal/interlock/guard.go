package interlock

import (
	"context"

	"github.com/lacsar712/kilnfeed/internal/kiln"
	"github.com/lacsar712/kilnfeed/internal/model"
	"github.com/lacsar712/kilnfeed/internal/weigh"
)

type Guard struct {
	kiln  *kiln.Controller
	scale *weigh.Scale
}

func NewGuard(k *kiln.Controller, s *weigh.Scale) *Guard {
	return &Guard{kiln: k, scale: s}
}

func (g *Guard) AllowFeedStart(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return model.Wrap("guard", "canceled", err)
	}
	if !g.kiln.ReadyForFeed() {
		return model.Wrap("guard", "kiln_not_ready", model.ErrKilnNotReady)
	}
	if !g.scale.Stable() {
		return model.Wrap("guard", "scale_unstable", model.ErrScaleUnstable)
	}
	return nil
}

func (g *Guard) AllowRateChange(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return model.Wrap("guard", "canceled", err)
	}
	if !g.scale.Stable() {
		return model.Wrap("guard", "scale_unstable", model.ErrScaleUnstable)
	}
	return nil
}

func (g *Guard) AllowTrim(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return model.Wrap("guard", "canceled", err)
	}
	if g.kiln.State() == model.KilnTrip {
		return model.Wrap("guard", "kiln_trip", model.ErrInterlock)
	}
	return g.AllowRateChange(ctx)
}
