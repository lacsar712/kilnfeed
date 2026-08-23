package app

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/lacsar712/kilnfeed/internal/clock"
	"github.com/lacsar712/kilnfeed/internal/config"
	"github.com/lacsar712/kilnfeed/internal/feeder"
	"github.com/lacsar712/kilnfeed/internal/fsm"
	"github.com/lacsar712/kilnfeed/internal/interlock"
	"github.com/lacsar712/kilnfeed/internal/kiln"
	"github.com/lacsar712/kilnfeed/internal/model"
	"github.com/lacsar712/kilnfeed/internal/stats"
	"github.com/lacsar712/kilnfeed/internal/store"
	"github.com/lacsar712/kilnfeed/internal/weigh"
)

type App struct {
	cfg       config.Config
	clk       clock.Clock
	mem       *store.Memory
	sched     *store.ScheduleStore
	kilnCtrl  *kiln.Controller
	kilnFSM   *fsm.KilnFSM
	feedFSM   *fsm.FeedFSM
	feedCoord *feeder.Coordinator
	scale     *weigh.Scale
	integ     *weigh.Integrator
	calib     *weigh.CalibrationSet
	guard     *interlock.Guard
	gateLock  *interlock.GateLock
	statsReg  *stats.Registry
	rotation      *kiln.RotationMonitor
	zones         *kiln.ZoneRegistry
	feedRamp      *FeedRamp
	preheatSched  *clock.PreheatScheduler
	preheatWindow *clock.PreheatWindow
	scaleLeases   *interlock.ScaleLeaseRegistry
	scaleMu       sync.Mutex
	scaleCancels  map[model.ScaleID]context.CancelFunc
}

func New(cfg config.Config) (*App, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	start := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	clk := clock.NewProcessClock(start, cfg.ProcessTick())
	mem := store.NewMemory()
	kilnID, err := model.ParseKilnID(cfg.KilnID)
	if err != nil {
		return nil, err
	}
	kctrl := kiln.NewController(kilnID, clk, cfg.MinRotationRPM, cfg.ZoneReadyCelsius)
	zoneIDs, err := kiln.BuildDefaultZones(kilnID, 3)
	if err != nil {
		return nil, err
	}
	zreg := kiln.NewZoneRegistry(zoneIDs)
	scaleID, err := model.ParseScaleID("scale-primary")
	if err != nil {
		return nil, err
	}
	scale := weigh.NewScale(scaleID, clk, cfg.TareStable())
	calib := weigh.NewCalibrationSet()
	calib.Register(scaleID)
	coord := feeder.NewCoordinator(clk)
	perFeeder := cfg.DefaultRateTPH / float64(cfg.FeederCount)
	sp := model.RateSetpoint{TonnesPerHour: perFeeder, TolerancePct: cfg.RateTolerancePct}
	for i := 0; i < cfg.FeederCount; i++ {
		if i%2 == 0 {
			fid, err := model.ParseFeederID(kilnID, fmt.Sprintf("screw-%02d", i))
			if err != nil {
				return nil, err
			}
			coord.RegisterScrew(feeder.NewScrewFeeder(fid, clk, sp))
		} else {
			fid, err := model.ParseFeederID(kilnID, fmt.Sprintf("belt-%02d", i))
			if err != nil {
				return nil, err
			}
			coord.RegisterBelt(feeder.NewBeltFeeder(fid, clk, sp))
		}
	}
	a := &App{
		cfg: cfg, clk: clk, mem: mem, sched: store.NewScheduleStore(mem),
		kilnCtrl: kctrl, feedCoord: coord, scale: scale, calib: calib,
		integ: weigh.NewIntegrator(clk, scale), guard: interlock.NewGuard(kctrl, scale),
		gateLock: interlock.NewGateLock(clk.Now), statsReg: stats.NewRegistry(clk),
		rotation: kiln.NewRotationMonitor(clk, cfg.MinRotationRPM), zones: zreg,
	}
	a.kilnFSM = fsm.NewKilnFSM(kilnID, a.onKilnTransition)
	a.feedFSM = fsm.NewFeedFSM(kilnID, a.onFeedTransition)
	a.scaleLeases = interlock.NewScaleLeaseRegistry(a.clk.Now)
	a.scaleCancels = make(map[model.ScaleID]context.CancelFunc)
	if pc, ok := a.clk.(*clock.ProcessClock); ok {
		a.preheatSched = clock.NewPreheatScheduler(*pc)
		a.preheatWindow = clock.NewPreheatWindow(a.clk, time.Duration(cfg.PreheatWindowMinutes)*time.Minute)
	}
	a.feedRamp = NewFeedRamp(a.clk, cfg.ProcessTick(), cfg.FeedRampSteps)
	a.persistSnapshot(kilnID)
	return a, nil
}

func (a *App) onKilnTransition(ctx context.Context, id model.KilnID, from, to model.KilnState) error {
	if to == model.KilnTrip {
		a.feedCoord.StopAll()
	}
	return nil
}

func (a *App) onFeedTransition(ctx context.Context, id model.KilnID, from, to model.FeedState) error {
	if to == model.FeedFault {
		a.feedCoord.StopAll()
	}
	return nil
}

func (a *App) persistSnapshot(id model.KilnID) {
	b := store.NewSnapshotBuilder(id).
		KilnState(a.kilnFSM.State()).
		FeedState(a.feedFSM.State()).
		Rotation(a.kilnCtrl.RotationRPM()).
		TotalFed(a.kilnCtrl.TotalFedKg())
	for _, f := range a.feedCoord.Assignments() {
		b.Feeder(f)
	}
	a.mem.PutKiln(b.Build(a.clk.Now()))
	st := a.statsReg.For(id).Snapshot()
	a.mem.PutStats(st)
}

func (a *App) ApplyScheduleSnapshot(ctx context.Context, id model.ScheduleID) error {
	snap, err := a.sched.SnapshotClone(id)
	if err != nil {
		return err
	}
	now := a.clk.Now()
	entry, ok := a.sched.ActiveEntry(snap, now)
	if !ok {
		return model.Wrap("app", "schedule", model.ErrScheduleEmpty)
	}
	for _, screw := range a.feedCoord.Screws() {
		if screw.ID() == entry.Feeder {
			screw.SetSetpoint(entry.Setpoint)
		}
	}
	for _, belt := range a.feedCoord.Belts() {
		if belt.ID() == entry.Feeder {
			belt.SetSetpoint(entry.Setpoint)
		}
	}
	window := model.DosingWindow{Start: now, Duration: a.cfg.DosingWindow(), TargetKg: entry.HoldKg}
	a.integ.ArmWindow(window)
	return nil
}

func (a *App) WarmKiln(ctx context.Context) error {
	for i, zid := range a.zonesAll() {
		temp := a.cfg.ZoneReadyCelsius + float64(i)*10
		a.kilnCtrl.RecordZone(zid, temp-50)
		a.zones.Update(model.ZoneReading{Zone: zid, C: temp-50, At: a.clk.Now()})
	}
	if err := a.kilnFSM.Apply(ctx, "warm"); err != nil {
		return err
	}
	if err := a.kilnCtrl.Transition(ctx, model.KilnWarming); err != nil {
		return err
	}
	for _, zid := range a.zonesAll() {
		temp := a.cfg.ZoneReadyCelsius + 20
		a.kilnCtrl.RecordZone(zid, temp)
		a.zones.Update(model.ZoneReading{Zone: zid, C: temp, At: a.clk.Now()})
	}
	a.kilnCtrl.SetRotationRPM(a.cfg.MinRotationRPM + 0.5)
	a.rotation.Observe(a.kilnCtrl.RotationRPM())
	if err := a.kilnFSM.Apply(ctx, "ready"); err != nil {
		return err
	}
	return a.kilnCtrl.Transition(ctx, model.KilnReady)
}

func (a *App) zonesAll() []model.ZoneID {
	readings := a.zones.All()
	if len(readings) == 0 {
		return nil
	}
	out := make([]model.ZoneID, len(readings))
	for i, r := range readings {
		out[i] = r.Zone
	}
	return out
}

func (a *App) RunOnce(ctx context.Context) error {
	if err := a.WarmKiln(ctx); err != nil {
		return err
	}
	gateID, _ := model.ParseGateID("gate-main")
	if err := a.gateLock.WithLease(ctx, gateID, a.cfg.GateLease(), func() error {
		a.scale.ResetStability()
		for i := 0; i < 6; i++ {
			a.scale.ObserveGross(0)
			if pc, ok := a.clk.(*clock.ProcessClock); ok {
				pc.Advance(a.cfg.TareStable() / 6)
			}
		}
		if pc, ok := a.clk.(*clock.ProcessClock); ok {
			pc.Advance(a.cfg.TareStable())
		}
		a.scale.ObserveGross(0)
		a.scale.SetTare(a.scale.Reading().GrossKg)
		if err := a.feedFSM.Apply(ctx, "tare"); err != nil {
			return err
		}
		if err := a.feedFSM.Apply(ctx, "stable"); err != nil {
			return err
		}
		window := model.DosingWindow{
			Start:    a.clk.Now(),
			Duration: a.cfg.DosingWindow(),
			TargetKg: a.cfg.DefaultRateTPH * 100,
		}
		a.integ.ArmWindow(window)
		if err := a.guard.AllowFeedStart(ctx); err != nil {
			return err
		}
		if err := a.kilnFSM.Apply(ctx, "feed_start"); err != nil {
			return err
		}
		if err := a.kilnCtrl.Transition(ctx, model.KilnFeeding); err != nil {
			return err
		}
		if err := a.feedFSM.Apply(ctx, "dose_ok"); err != nil {
			return err
		}
		if err := a.feedCoord.StartAll(ctx); err != nil {
			return err
		}
		n := len(a.feedCoord.Assignments())
		if n > 0 {
			a.feedCoord.ObserveAllRates(a.cfg.DefaultRateTPH / float64(n))
		}
		if err := a.feedCoord.ValidateAll(); err != nil {
			return err
		}
		for step := 0; step < 5; step++ {
			a.scale.ObserveGross(float64(step+1) * 20)
			delta, _ := a.integ.Sample()
			acc := a.statsReg.For(model.KilnID(a.cfg.KilnID))
			acc.RecordSample(delta, a.integ.RateTPH(window.Start))
			a.kilnCtrl.AccumulateFed(delta)
		}
		if err := a.feedFSM.Apply(ctx, "trim"); err != nil {
			return err
		}
		a.statsReg.For(model.KilnID(a.cfg.KilnID)).RecordTrim()
		a.feedCoord.TrimPrimary(80)
		if err := a.feedFSM.Apply(ctx, "trim_done"); err != nil {
			return err
		}
		if pc, ok := a.clk.(*clock.ProcessClock); ok {
			pc.Advance(a.cfg.DosingWindow())
		}
		if err := a.feedFSM.Apply(ctx, "hold"); err != nil {
			return err
		}
		if err := a.feedFSM.Apply(ctx, "release"); err != nil {
			return err
		}
		a.feedCoord.StopAll()
		if err := a.kilnFSM.Apply(ctx, "feed_stop"); err != nil {
			return err
		}
		if err := a.feedFSM.Apply(ctx, "stop"); err != nil {
			return err
		}
		return nil
	}); err != nil {
		if model.Is(err, model.ErrInterlock) {
			a.statsReg.For(model.KilnID(a.cfg.KilnID)).RecordInterlockHit()
		}
		return err
	}
	a.persistSnapshot(model.KilnID(a.cfg.KilnID))
	return nil
}

func (a *App) StatusLine() string {
	st := a.statsReg.For(model.KilnID(a.cfg.KilnID)).Snapshot()
	return fmt.Sprintf(
		"kiln=%s kiln_state=%s feed_state=%s rpm=%.2f fed_kg=%.1f mean_tph=%.2f samples=%d",
		a.cfg.KilnID, a.kilnFSM.State(), a.feedFSM.State(),
		a.kilnCtrl.RotationRPM(), a.kilnCtrl.TotalFedKg(),
		st.MeanRateTPH, st.SampleCount,
	)
}

func (a *App) Stats() model.FeedStats {
	return a.statsReg.For(model.KilnID(a.cfg.KilnID)).Snapshot()
}

func (a *App) KilnSnapshot() model.KilnSnapshot {
	id := model.KilnID(a.cfg.KilnID)
	snap, ok := a.mem.GetKiln(id)
	if !ok {
		return a.kilnCtrl.Snapshot(a.feedFSM.State(), a.feedCoord.Assignments())
	}
	return snap
}
