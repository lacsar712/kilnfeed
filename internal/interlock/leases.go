package interlock

import (
	"sync"
	"time"

	"github.com/lacsar712/kilnfeed/internal/model"
)

type scaleLease struct {
	holder string
	until  time.Time
}

type ScaleLeaseRegistry struct {
	mu   sync.Mutex
	now  func() time.Time
	held map[model.ScaleID]scaleLease
}

func NewScaleLeaseRegistry(now func() time.Time) *ScaleLeaseRegistry {
	if now == nil {
		now = time.Now
	}
	return &ScaleLeaseRegistry{now: now, held: make(map[model.ScaleID]scaleLease)}
}

func (r *ScaleLeaseRegistry) Require(scale model.ScaleID, holder string, ttl time.Duration) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := r.now()
	if ex, ok := r.held[scale]; ok && now.Before(ex.until) && ex.holder != holder {
		return model.Wrap("scale_lease", "busy", model.ErrInterlock)
	}
	r.held[scale] = scaleLease{holder: holder, until: now.Add(ttl)}
	return nil
}

func (r *ScaleLeaseRegistry) ReleaseHolder(scale model.ScaleID, holder string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if ex, ok := r.held[scale]; ok && ex.holder == holder {
		delete(r.held, scale)
	}
}

func (r *ScaleLeaseRegistry) HeldByOther(scale model.ScaleID, holder string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	ex, ok := r.held[scale]
	if !ok {
		return false
	}
	return r.now().Before(ex.until) && ex.holder != holder
}
