package config

import (
	"os"
	"strconv"
)

func Load() (Config, error) {
	cfg := Default()
	if v := os.Getenv("KILNFEED_KILN_ID"); v != "" {
		cfg.KilnID = v
	}
	if v := os.Getenv("KILNFEED_FEEDER_COUNT"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return cfg, errConfig("KILNFEED_FEEDER_COUNT invalid")
		}
		cfg.FeederCount = n
	}
	if v := os.Getenv("KILNFEED_DEFAULT_RATE_TPH"); v != "" {
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return cfg, errConfig("KILNFEED_DEFAULT_RATE_TPH invalid")
		}
		cfg.DefaultRateTPH = f
	}
	if err := cfg.Validate(); err != nil {
		return cfg, err
	}
	return cfg, nil
}

type configError string

func (e configError) Error() string { return "kilnfeed config: " + string(e) }

func errConfig(msg string) error { return configError(msg) }
