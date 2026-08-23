package alarms

import (
	"context"
	"sync"

	"github.com/lacsar712/kilnfeed/internal/clock"
	"github.com/lacsar712/kilnfeed/internal/model"
)

type Registry struct {
	mu     sync.RWMutex
	byCode map[model.AlarmCode]int
}

func NewRegistry() *Registry {
	return &Registry{byCode: make(map[model.AlarmCode]int)}
}

func (r *Registry) Severity(code model.AlarmCode) int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if s, ok := r.byCode[code]; ok {
		return s
	}
	return 1
}

func (r *Registry) Register(code model.AlarmCode, severity int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.byCode[code] = severity
}

type Emitter struct {
	mu     sync.Mutex
	reg    *Registry
	clk    clock.Clock
	buf    []model.AlarmEvent
	cap    int
}

func NewEmitter(reg *Registry, clk clock.Clock, cap int) *Emitter {
	if cap <= 0 {
		cap = 32
	}
	return &Emitter{reg: reg, clk: clk, cap: cap}
}

func (e *Emitter) Raise(ctx context.Context, code string, kiln model.KilnID, severity int) error {
	if err := ctx.Err(); err != nil {
		return model.Wrap("alarms", "canceled", err)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	ac := model.AlarmCode(code)
	if severity <= 0 {
		severity = e.reg.Severity(ac)
	}
	ev := model.AlarmEvent{
		Code:     ac,
		Message:  code,
		Kiln:     kiln,
		RaisedAt: e.clk.Now(),
		Severity: severity,
	}
	if len(e.buf) >= e.cap {
		e.buf = e.buf[1:]
	}
	e.buf = append(e.buf, ev)
	return nil
}

func (e *Emitter) Recent() []model.AlarmEvent {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := make([]model.AlarmEvent, len(e.buf))
	copy(out, e.buf)
	return out
}

func (e *Emitter) Count() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return len(e.buf)
}
