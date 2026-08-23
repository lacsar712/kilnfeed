package app

import (
	"context"
	"fmt"
	"testing"

	"github.com/lacsar712/kilnfeed/internal/config"
	"github.com/lacsar712/kilnfeed/internal/model"
)

func TestCase(t *testing.T) {
	a, err := New(config.Default())
	if err != nil {
		t.Fatal(err)
	}
	scale := model.ScaleID("scale-primary")
	CalibrateProbe = func(ctx context.Context) error {
		return fmt.Errorf("scale probe fault")
	}
	if err := a.CalibrateScale(context.Background(), scale, "operator-a"); err == nil {
		t.Fatal("expected calibration probe failure")
	}
	CalibrateProbe = nil
	if err := a.CalibrateScale(context.Background(), scale, "operator-b"); err != nil {
		t.Fatalf("second calibration blocked by leaked scale lease: %v", err)
	}
}
