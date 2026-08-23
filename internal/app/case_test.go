package app

import (
	"context"
	"errors"
	"testing"

	"github.com/lacsar712/kilnfeed/internal/config"
	"github.com/lacsar712/kilnfeed/internal/model"
)

func TestCase(t *testing.T) {
	a, err := New(config.Default())
	if err != nil {
		t.Fatal(err)
	}
	err = a.ValidateWeightDrift(context.Background(), 120.0)
	if err == nil {
		t.Fatal("expected weight drift violation")
	}
	if !errors.Is(err, model.ErrWeightDrift) {
		t.Fatalf("expected ErrWeightDrift, got %v", err)
	}
}
