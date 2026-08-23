package weigh

import (
	"sync"
	"time"

	"github.com/lacsar712/kilnfeed/internal/clock"
	"github.com/lacsar712/kilnfeed/internal/model"
)

type Integrator struct {
	mu         sync.Mutex
	clk        clock.Clock
	scale      *Scale
	lastNet    float64
	lastAt     time.Time
	totalKg    float64
	window     model.DosingWindow
	windowKg   float64
}

func NewIntegrator(clk clock.Clock, scale *Scale) *Integrator {
	return &Integrator{clk: clk, scale: scale}
}

func (i *Integrator) ArmWindow(window model.DosingWindow) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.window = window
	i.windowKg = 0
	i.lastNet = i.scale.NetKg()
	i.lastAt = i.clk.Now()
}

func (i *Integrator) Sample() (deltaKg float64, inWindow bool) {
	i.mu.Lock()
	defer i.mu.Unlock()
	now := i.clk.Now()
	net := i.scale.NetKg()
	delta := net - i.lastNet
	if delta < 0 {
		delta = 0
	}
	i.lastNet = net
	i.lastAt = now
	i.totalKg += delta
	if i.window.Contains(now) {
		i.windowKg += delta
		return delta, true
	}
	return delta, false
}

func (i *Integrator) TotalKg() float64 {
	i.mu.Lock()
	defer i.mu.Unlock()
	return i.totalKg
}

func (i *Integrator) WindowKg() float64 {
	i.mu.Lock()
	defer i.mu.Unlock()
	return i.windowKg
}

func (i *Integrator) WindowTargetMet() bool {
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.window.TargetKg <= 0 {
		return false
	}
	return i.windowKg >= i.window.TargetKg
}

func (i *Integrator) RateTPH(since time.Time) float64 {
	i.mu.Lock()
	defer i.mu.Unlock()
	elapsed := i.clk.Now().Sub(since)
	if elapsed <= 0 {
		return 0
	}
	hours := elapsed.Hours()
	if hours <= 0 {
		return 0
	}
	return i.totalKg / 1000 / hours
}

func (i *Integrator) Reset() {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.totalKg = 0
	i.windowKg = 0
	i.lastNet = i.scale.NetKg()
	i.lastAt = i.clk.Now()
}
