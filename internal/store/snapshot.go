package store

import (
	"time"

	"github.com/lacsar712/kilnfeed/internal/model"
)

type SnapshotBuilder struct {
	id         model.KilnID
	state      model.KilnState
	feedState  model.FeedState
	feeders    []model.FeederAssignment
	rotation   float64
	totalFedKg float64
}

func NewSnapshotBuilder(id model.KilnID) *SnapshotBuilder {
	return &SnapshotBuilder{id: id, state: model.KilnCold, feedState: model.FeedIdle}
}

func (b *SnapshotBuilder) KilnState(s model.KilnState) *SnapshotBuilder {
	b.state = s
	return b
}

func (b *SnapshotBuilder) FeedState(s model.FeedState) *SnapshotBuilder {
	b.feedState = s
	return b
}

func (b *SnapshotBuilder) Feeder(a model.FeederAssignment) *SnapshotBuilder {
	b.feeders = append(b.feeders, a)
	return b
}

func (b *SnapshotBuilder) Rotation(rpm float64) *SnapshotBuilder {
	b.rotation = rpm
	return b
}

func (b *SnapshotBuilder) TotalFed(kg float64) *SnapshotBuilder {
	b.totalFedKg = kg
	return b
}

func (b *SnapshotBuilder) Build(at time.Time) model.KilnSnapshot {
	feeders := make([]model.FeederAssignment, len(b.feeders))
	copy(feeders, b.feeders)
	return model.KilnSnapshot{
		ID:          b.id,
		State:       b.state,
		FeedState:   b.feedState,
		Feeders:     feeders,
		RotationRPM: b.rotation,
		TotalFedKg:  b.totalFedKg,
		UpdatedAt:   at,
	}
}

func DiffFeeders(before, after model.KilnSnapshot) []model.FeederID {
	index := make(map[model.FeederID]model.FeederAssignment)
	for _, f := range before.Feeders {
		index[f.Feeder] = f
	}
	var changed []model.FeederID
	for _, f := range after.Feeders {
		prev, ok := index[f.Feeder]
		if !ok || prev.LastRate != f.LastRate || prev.Enabled != f.Enabled {
			changed = append(changed, f.Feeder)
		}
	}
	return changed
}

func CloneSnapshot(s model.KilnSnapshot) model.KilnSnapshot {
	out := s
	if len(s.Feeders) > 0 {
		out.Feeders = make([]model.FeederAssignment, len(s.Feeders))
		copy(out.Feeders, s.Feeders)
	}
	if len(s.ZoneTemps) > 0 {
		out.ZoneTemps = make([]model.ZoneReading, len(s.ZoneTemps))
		copy(out.ZoneTemps, s.ZoneTemps)
	}
	return out
}

type RampStep struct {
	Step int
	Rate float64
}

type FeedSnapshot struct {
	Kiln      model.KilnID
	RampSteps []RampStep
}

func CloneFeedSnapshot(s FeedSnapshot) FeedSnapshot {
	out := FeedSnapshot{Kiln: s.Kiln}
	if len(s.RampSteps) > 0 {
		out.RampSteps = make([]RampStep, len(s.RampSteps))
		copy(out.RampSteps, s.RampSteps)
	}
	return out
}
