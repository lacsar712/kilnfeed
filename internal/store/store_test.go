package store

import (
	"testing"
	"time"

	"github.com/lacsar712/kilnfeed/internal/model"
)

func TestMemoryKilnRoundTrip(t *testing.T) {
	mem := NewMemory()
	snap := model.KilnSnapshot{
		ID:    model.KilnID("k1"),
		State: model.KilnReady,
	}
	mem.PutKiln(snap)
	got, ok := mem.GetKiln(snap.ID)
	if !ok || got.State != model.KilnReady {
		t.Fatal("round trip failed")
	}
}

func TestScheduleActiveEntry(t *testing.T) {
	mem := NewMemory()
	ss := NewScheduleStore(mem)
	start := time.Date(2024, 7, 1, 10, 0, 0, 0, time.UTC)
	s := model.FeedSchedule{
		ID: "sched-1",
		Entries: []model.FeedScheduleEntry{
			{Start: start, End: start.Add(time.Hour), Feeder: "f1"},
		},
	}
	ss.Save(s)
	entry, ok := ss.ActiveEntry(s, start.Add(30*time.Minute))
	if !ok || entry.Feeder != "f1" {
		t.Fatal("active entry mismatch")
	}
}

func TestSnapshotBuilder(t *testing.T) {
	b := NewSnapshotBuilder(model.KilnID("k"))
	b.KilnState(model.KilnFeeding).FeedState(model.FeedRunning).Rotation(1.2)
	snap := b.Build(time.Now())
	if snap.State != model.KilnFeeding || snap.RotationRPM != 1.2 {
		t.Fatal("builder mismatch")
	}
}

func TestCloneSnapshot(t *testing.T) {
	s := model.KilnSnapshot{
		Feeders: []model.FeederAssignment{{Feeder: "f1", LastRate: 5}},
	}
	c := CloneSnapshot(s)
	s.Feeders[0].LastRate = 99
	if c.Feeders[0].LastRate == 99 {
		t.Fatal("clone should be independent")
	}
}
