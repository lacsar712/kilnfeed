package interlock

import (
	"context"
	"sync"
	"time"

	"github.com/lacsar712/kilnfeed/internal/model"
)

type lease struct {
	gate model.GateID
	until time.Time
}

type GateLock struct {
	mu     sync.Mutex
	holder map[model.GateID]lease
	clk    func() time.Time
	hits   int64
}

func NewGateLock(now func() time.Time) *GateLock {
	if now == nil {
		now = time.Now
	}
	return &GateLock{holder: make(map[model.GateID]lease), clk: now}
}

func (l *GateLock) TryAcquire(gate model.GateID, ttl time.Duration) (release func(), ok bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.clk()
	if ex, exists := l.holder[gate]; exists && now.Before(ex.until) {
		l.hits++
		return nil, false
	}
	until := now.Add(ttl)
	l.holder[gate] = lease{gate: gate, until: until}
	var once sync.Once
	release = func() {
		once.Do(func() {
			l.mu.Lock()
			defer l.mu.Unlock()
			if cur, ok := l.holder[gate]; ok && cur.until.Equal(until) {
				delete(l.holder, gate)
			}
		})
	}
	return release, true
}

func (l *GateLock) WithLease(ctx context.Context, gate model.GateID, ttl time.Duration, fn func() error) error {
	release, ok := l.TryAcquire(gate, ttl)
	if !ok {
		return model.Wrap("gate_lock", "busy", model.ErrInterlock)
	}
	defer release()
	done := make(chan error, 1)
	go func() { done <- fn() }()
	select {
	case <-ctx.Done():
		return model.Wrap("gate_lock", "canceled", context.Cause(ctx))
	case err := <-done:
		return err
	}
}

func (l *GateLock) Hits() int64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.hits
}

func (l *GateLock) Held(gate model.GateID) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	ex, ok := l.holder[gate]
	if !ok {
		return false
	}
	return l.clk().Before(ex.until)
}
