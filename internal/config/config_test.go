package config

import "testing"

func TestDefaultValid(t *testing.T) {
	cfg := Default()
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestLoadEnv(t *testing.T) {
	t.Setenv("KILNFEED_KILN_ID", "kiln-test")
	t.Setenv("KILNFEED_FEEDER_COUNT", "6")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.KilnID != "kiln-test" || cfg.FeederCount != 6 {
		t.Fatalf("unexpected cfg: %+v", cfg)
	}
}

func TestDurations(t *testing.T) {
	cfg := Default()
	if cfg.ProcessTick() <= 0 {
		t.Fatal("process tick")
	}
	if cfg.DosingWindow() <= 0 {
		t.Fatal("dosing window")
	}
}
