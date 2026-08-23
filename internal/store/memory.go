package store

import (
	"sync"

	"github.com/lacsar712/kilnfeed/internal/model"
)

type Memory struct {
	mu        sync.RWMutex
	kilns     map[model.KilnID]model.KilnSnapshot
	schedules map[model.ScheduleID]model.FeedSchedule
	stats     map[model.KilnID]model.FeedStats
}

func NewMemory() *Memory {
	return &Memory{
		kilns:     make(map[model.KilnID]model.KilnSnapshot),
		schedules: make(map[model.ScheduleID]model.FeedSchedule),
		stats:     make(map[model.KilnID]model.FeedStats),
	}
}

func (m *Memory) PutKiln(snap model.KilnSnapshot) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.kilns[snap.ID] = snap
}

func (m *Memory) GetKiln(id model.KilnID) (model.KilnSnapshot, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	s, ok := m.kilns[id]
	return s, ok
}

func (m *Memory) PutSchedule(s model.FeedSchedule) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.schedules[s.ID] = s
}

func (m *Memory) GetSchedule(id model.ScheduleID) (model.FeedSchedule, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	s, ok := m.schedules[id]
	return s, ok
}

func (m *Memory) PutStats(st model.FeedStats) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.stats[st.Kiln] = st
}

func (m *Memory) GetStats(id model.KilnID) (model.FeedStats, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	st, ok := m.stats[id]
	return st, ok
}

func (m *Memory) ListKilns() []model.KilnSnapshot {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]model.KilnSnapshot, 0, len(m.kilns))
	for _, v := range m.kilns {
		out = append(out, v)
	}
	return out
}
