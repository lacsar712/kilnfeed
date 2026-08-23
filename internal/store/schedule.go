package store

import (
	"sort"
	"time"

	"github.com/lacsar712/kilnfeed/internal/model"
)

type ScheduleStore struct{ mem *Memory }

func NewScheduleStore(mem *Memory) *ScheduleStore { return &ScheduleStore{mem: mem} }

func (ss *ScheduleStore) Save(s model.FeedSchedule) {
	s.Version++
	ss.mem.PutSchedule(s.Clone())
}

func (ss *ScheduleStore) ActiveEntry(s model.FeedSchedule, at time.Time) (model.FeedScheduleEntry, bool) {
	clone := s.Clone()
	if len(clone.Entries) == 0 {
		return model.FeedScheduleEntry{}, false
	}
	entries := append([]model.FeedScheduleEntry(nil), clone.Entries...)
	sort.Slice(entries, func(i, j int) bool { return entries[i].Start.Before(entries[j].Start) })
	for _, e := range entries {
		if !at.Before(e.Start) && at.Before(e.End) {
			return e, true
		}
	}
	return model.FeedScheduleEntry{}, false
}

func (ss *ScheduleStore) SnapshotClone(id model.ScheduleID) (model.FeedSchedule, error) {
	s, ok := ss.mem.GetSchedule(id)
	if !ok {
		return model.FeedSchedule{}, model.Wrap("schedule", "not_found", model.ErrNotFound)
	}
	return s.Clone(), nil
}

func MergeSchedules(dst model.FeedSchedule, extra []model.FeedScheduleEntry) model.FeedSchedule {
	out := dst.Clone()
	out.Entries = append(out.Entries, extra...)
	sort.Slice(out.Entries, func(i, j int) bool { return out.Entries[i].Start.Before(out.Entries[j].Start) })
	return out
}

func (ss *ScheduleStore) EntriesInRange(s model.FeedSchedule, from, to time.Time) []model.FeedScheduleEntry {
	clone := s.Clone()
	var out []model.FeedScheduleEntry
	for _, e := range clone.Entries {
		if e.End.After(from) && e.Start.Before(to) {
			out = append(out, e)
		}
	}
	return out
}
