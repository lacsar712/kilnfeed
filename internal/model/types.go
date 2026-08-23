package model

import "time"

type KilnState string

const (
	KilnCold       KilnState = "cold"
	KilnWarming    KilnState = "warming"
	KilnReady      KilnState = "ready"
	KilnFeeding    KilnState = "feeding"
	KilnHold       KilnState = "hold"
	KilnTrip       KilnState = "trip"
	KilnShutdown   KilnState = "shutdown"
)

type FeedState string

const (
	FeedIdle       FeedState = "idle"
	FeedTaring     FeedState = "taring"
	FeedDosing     FeedState = "dosing"
	FeedRunning    FeedState = "running"
	FeedTrimming   FeedState = "trimming"
	FeedHold       FeedState = "hold"
	FeedFault      FeedState = "fault"
	FeedShutdown   FeedState = "shutdown"
)

type FeederKind string

const (
	FeederScrew FeederKind = "screw"
	FeederBelt  FeederKind = "belt"
)

type GatePosition string

const (
	GateClosed    GatePosition = "closed"
	GateOpen      GatePosition = "open"
	GateThrottled GatePosition = "throttled"
)

type RateSetpoint struct {
	TonnesPerHour float64
	TolerancePct  float64
}

func (r RateSetpoint) Within(actual float64) bool {
	if r.TonnesPerHour <= 0 {
		return actual <= 0
	}
	lo := r.TonnesPerHour * (1 - r.TolerancePct/100)
	hi := r.TonnesPerHour * (1 + r.TolerancePct/100)
	return actual >= lo && actual <= hi
}

type ScaleReading struct {
	Scale   ScaleID
	GrossKg float64
	NetKg   float64
	TareKg  float64
	Stable  bool
	At      time.Time
}

type FeederAssignment struct {
	Feeder   FeederID
	Kind     FeederKind
	Setpoint RateSetpoint
	Enabled  bool
	LastRate float64
}

type KilnSnapshot struct {
	ID           KilnID
	State        KilnState
	FeedState    FeedState
	Feeders      []FeederAssignment
	RotationRPM  float64
	ZoneTemps    []ZoneReading
	TotalFedKg   float64
	UpdatedAt    time.Time
}

type ZoneReading struct {
	Zone ZoneID
	C    float64
	At   time.Time
}

type FeedScheduleEntry struct {
	ID       ScheduleID
	Feeder   FeederID
	Start    time.Time
	End      time.Time
	Setpoint RateSetpoint
	HoldKg   float64
}

type FeedSchedule struct {
	ID      ScheduleID
	Entries []FeedScheduleEntry
	Version int64
}

func (s FeedSchedule) Clone() FeedSchedule {
	out := FeedSchedule{ID: s.ID, Version: s.Version}
	if len(s.Entries) == 0 {
		return out
	}
	out.Entries = make([]FeedScheduleEntry, len(s.Entries))
	copy(out.Entries, s.Entries)
	return out
}

type AlarmEvent struct {
	Code     AlarmCode
	Message  string
	Kiln     KilnID
	RaisedAt time.Time
	Severity int
}

type FeedStats struct {
	Kiln          KilnID
	WindowStart   time.Time
	WindowEnd     time.Time
	TotalNetKg    float64
	MeanRateTPH   float64
	PeakRateTPH   float64
	SampleCount   int64
	TrimEvents    int64
	InterlockHits int64
}

type DosingWindow struct {
	Start    time.Time
	Duration time.Duration
	TargetKg float64
}

func (w DosingWindow) End() time.Time {
	return w.Start.Add(w.Duration)
}

func (w DosingWindow) Contains(at time.Time) bool {
	return !at.Before(w.Start) && at.Before(w.End())
}

type FeederRoute struct {
	From     FeederID
	To       FeederID
	Gate     GateID
	Priority int
}
