package weigh

import (
	"testing"
	"time"

	"github.com/lacsar712/kilnfeed/internal/clock"
	"github.com/lacsar712/kilnfeed/internal/model"
)

func TestScaleStability(t *testing.T) {
	start := time.Date(2024, 5, 1, 0, 0, 0, 0, time.UTC)
	clk := clock.NewProcessClock(start, 100*time.Millisecond)
	scaleID := model.ScaleID("scale-1")
	s := NewScale(scaleID, clk, 300*time.Millisecond)
	for i := 0; i < 8; i++ {
		s.ObserveGross(1000)
		clk.Advance(100 * time.Millisecond)
	}
	if !s.Stable() {
		t.Fatal("expected stable")
	}
	r := s.Reading()
	if r.NetKg != 1000 {
		t.Fatalf("net %v", r.NetKg)
	}
}

func TestCalibrationSpan(t *testing.T) {
	c := NewCalibration(model.ScaleID("s1"))
	c.ApplyZero(100)
	if err := c.ApplySpan(1100, 1000); err != nil {
		t.Fatal(err)
	}
	got := c.Correct(1100)
	if got < 999 || got > 1001 {
		t.Fatalf("correct %v", got)
	}
}

func TestIntegratorWindow(t *testing.T) {
	start := time.Date(2024, 5, 1, 0, 0, 0, 0, time.UTC)
	clk := clock.NewProcessClock(start, 50*time.Millisecond)
	scale := NewScale(model.ScaleID("s1"), clk, time.Millisecond)
	integ := NewIntegrator(clk, scale)
	w := model.DosingWindow{Start: start, Duration: time.Minute, TargetKg: 50}
	integ.ArmWindow(w)
	scale.ObserveGross(0)
	scale.ObserveGross(25)
	clk.Advance(time.Second)
	scale.ObserveGross(60)
	integ.Sample()
	if integ.WindowKg() < 50 {
		t.Fatalf("window kg %v", integ.WindowKg())
	}
	if !integ.WindowTargetMet() {
		t.Fatal("target should be met")
	}
}
