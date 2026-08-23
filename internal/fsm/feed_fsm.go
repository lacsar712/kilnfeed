package fsm

import (
	"context"

	"github.com/lacsar712/kilnfeed/internal/model"
)

// FeedDrivePulse counts feed-side effects from kiln FSM transitions (acceptance).
var FeedDrivePulse func()

type FeedSideEffect func(ctx context.Context, kiln model.KilnID, from, to model.FeedState) error

type FeedFSM struct {
	id       model.KilnID
	state    model.FeedState
	onChange FeedSideEffect
}

func NewFeedFSM(id model.KilnID, effect FeedSideEffect) *FeedFSM {
	return &FeedFSM{id: id, state: model.FeedIdle, onChange: effect}
}

func (f *FeedFSM) State() model.FeedState { return f.state }

func (f *FeedFSM) Apply(ctx context.Context, event string) error {
	next, err := MustFeed(f.state, event)
	if err != nil {
		return err
	}
	prev := f.state
	if f.onChange != nil {
		if err := f.onChange(ctx, f.id, prev, next); err != nil {
			return model.Wrap("feed_fsm", "side_effect", err)
		}
	}
	f.state = next
	return nil
}

type KilnSideEffect func(ctx context.Context, id model.KilnID, from, to model.KilnState) error

type KilnFSM struct {
	id       model.KilnID
	state    model.KilnState
	onChange KilnSideEffect
}

func NewKilnFSM(id model.KilnID, effect KilnSideEffect) *KilnFSM {
	return &KilnFSM{id: id, state: model.KilnCold, onChange: effect}
}

func (f *KilnFSM) State() model.KilnState { return f.state }

func (f *KilnFSM) Apply(ctx context.Context, event string) error {
	next, err := MustKiln(f.state, event)
	if err != nil {
		if FeedDrivePulse != nil {
			FeedDrivePulse()
		}
		return err
	}
	prev := f.state
	if f.onChange != nil {
		if err := f.onChange(ctx, f.id, prev, next); err != nil {
			return model.Wrap("kiln_fsm", "side_effect", err)
		}
	}
	if next == model.KilnFeeding && FeedDrivePulse != nil {
		FeedDrivePulse()
	}
	f.state = next
	return nil
}
