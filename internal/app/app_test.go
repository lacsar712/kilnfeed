package app

import (
	"context"
	"testing"

	"github.com/lacsar712/kilnfeed/internal/config"
	"github.com/lacsar712/kilnfeed/internal/model"
)

func TestAppRunOnce(t *testing.T) {
	cfg := config.Default()
	application, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := application.RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	line := application.StatusLine()
	if line == "" {
		t.Fatal("empty status")
	}
	st := application.Stats()
	if st.SampleCount < 1 {
		t.Fatalf("expected samples %+v", st)
	}
}

func TestAppNewInvalid(t *testing.T) {
	cfg := config.Default()
	cfg.FeederCount = 0
	if _, err := New(cfg); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestWarmKiln(t *testing.T) {
	cfg := config.Default()
	application, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := application.WarmKiln(context.Background()); err != nil {
		t.Fatal(err)
	}
	if application.kilnFSM.State() != model.KilnReady {
		t.Fatalf("state %s", application.kilnFSM.State())
	}
}

func TestKilnSnapshot(t *testing.T) {
	cfg := config.Default()
	application, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	snap := application.KilnSnapshot()
	if snap.ID.String() != cfg.KilnID {
		t.Fatalf("snap id %s", snap.ID)
	}
}
