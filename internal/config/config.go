package config

import "time"

type Config struct {
	KilnID              string
	FeederCount         int
	DefaultRateTPH      float64
	RateTolerancePct    float64
	DosingWindowMinutes int
	TareStableSeconds   int
	MinRotationRPM      float64
	ZoneReadyCelsius    float64
	AlarmBufferSize     int
	ProcessTickMs       int
	StatsWindowMinutes  int
	GateLeaseSeconds    int
	FeedRampSteps         int
	PreheatPlanSteps      int
	PreheatWindowMinutes  int
	WeightDriftMaxKg      float64
}

func Default() Config {
	return Config{
		KilnID:              "kiln-a1",
		FeederCount:         4,
		DefaultRateTPH:      8.5,
		RateTolerancePct:    4,
		DosingWindowMinutes: 2,
		TareStableSeconds:   3,
		MinRotationRPM:      0.8,
		ZoneReadyCelsius:    850,
		AlarmBufferSize:     64,
		ProcessTickMs:       10,
		StatsWindowMinutes:  15,
		GateLeaseSeconds:    30,
		FeedRampSteps:         40,
		PreheatPlanSteps:      80,
		PreheatWindowMinutes:  2,
		WeightDriftMaxKg:      50,
	}
}

func (c Config) Validate() error {
	if c.FeederCount <= 0 {
		return errConfig("feeder_count must be positive")
	}
	if c.DefaultRateTPH < 0 {
		return errConfig("default_rate_tph invalid")
	}
	if c.MinRotationRPM < 0 {
		return errConfig("min_rotation_rpm invalid")
	}
	return nil
}

func (c Config) ProcessTick() time.Duration {
	if c.ProcessTickMs <= 0 {
		return 100 * time.Millisecond
	}
	return time.Duration(c.ProcessTickMs) * time.Millisecond
}

func (c Config) DosingWindow() time.Duration {
	if c.DosingWindowMinutes <= 0 {
		return 2 * time.Minute
	}
	return time.Duration(c.DosingWindowMinutes) * time.Minute
}

func (c Config) TareStable() time.Duration {
	if c.TareStableSeconds <= 0 {
		return 3 * time.Second
	}
	return time.Duration(c.TareStableSeconds) * time.Second
}

func (c Config) StatsWindow() time.Duration {
	if c.StatsWindowMinutes <= 0 {
		return 15 * time.Minute
	}
	return time.Duration(c.StatsWindowMinutes) * time.Minute
}

func (c Config) GateLease() time.Duration {
	if c.GateLeaseSeconds <= 0 {
		return 30 * time.Second
	}
	return time.Duration(c.GateLeaseSeconds) * time.Second
}
