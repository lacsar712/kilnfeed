package fsm

import (
	"fmt"

	"github.com/lacsar712/kilnfeed/internal/model"
)

type Transition struct {
	From  model.FeedState
	To    model.FeedState
	Event string
}

var feedTransitions = []Transition{
	{model.FeedIdle, model.FeedTaring, "tare"},
	{model.FeedTaring, model.FeedDosing, "stable"},
	{model.FeedDosing, model.FeedRunning, "dose_ok"},
	{model.FeedRunning, model.FeedTrimming, "trim"},
	{model.FeedTrimming, model.FeedRunning, "trim_done"},
	{model.FeedRunning, model.FeedHold, "hold"},
	{model.FeedHold, model.FeedRunning, "release"},
	{model.FeedRunning, model.FeedIdle, "stop"},
	{model.FeedDosing, model.FeedFault, "fault"},
	{model.FeedRunning, model.FeedFault, "fault"},
	{model.FeedHold, model.FeedFault, "fault"},
	{model.FeedFault, model.FeedShutdown, "shutdown"},
	{model.FeedIdle, model.FeedShutdown, "shutdown"},
}

func AllowedFeed(from model.FeedState, event string) (model.FeedState, bool) {
	for _, t := range feedTransitions {
		if t.From == from && t.Event == event {
			return t.To, true
		}
	}
	return from, false
}

func MustFeed(from model.FeedState, event string) (model.FeedState, error) {
	to, ok := AllowedFeed(from, event)
	if !ok {
		return from, model.Wrap("feed_fsm", "illegal_transition", fmt.Errorf("%s -> %s", from, event))
	}
	return to, nil
}

type KilnTransition struct {
	From  model.KilnState
	To    model.KilnState
	Event string
}

var kilnTransitions = []KilnTransition{
	{model.KilnCold, model.KilnWarming, "warm"},
	{model.KilnWarming, model.KilnReady, "ready"},
	{model.KilnReady, model.KilnFeeding, "feed_start"},
	{model.KilnFeeding, model.KilnHold, "hold"},
	{model.KilnHold, model.KilnFeeding, "release"},
	{model.KilnFeeding, model.KilnReady, "feed_stop"},
	{model.KilnWarming, model.KilnTrip, "trip"},
	{model.KilnFeeding, model.KilnTrip, "trip"},
	{model.KilnTrip, model.KilnShutdown, "shutdown"},
	{model.KilnCold, model.KilnShutdown, "shutdown"},
}

func AllowedKiln(from model.KilnState, event string) (model.KilnState, bool) {
	for _, t := range kilnTransitions {
		if t.From == from && t.Event == event {
			return t.To, true
		}
	}
	return from, false
}

func MustKiln(from model.KilnState, event string) (model.KilnState, error) {
	to, ok := AllowedKiln(from, event)
	if !ok {
		return from, model.Wrap("kiln_fsm", "illegal_transition", fmt.Errorf("%s -> %s", from, event))
	}
	return to, nil
}

func FeedEvents(from model.FeedState) []string {
	var out []string
	for _, t := range feedTransitions {
		if t.From == from {
			out = append(out, t.Event)
		}
	}
	return out
}

func KilnEvents(from model.KilnState) []string {
	var out []string
	for _, t := range kilnTransitions {
		if t.From == from {
			out = append(out, t.Event)
		}
	}
	return out
}
