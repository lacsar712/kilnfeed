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
	err = a.HandleKilnTemp(context.Background(), 950.0)
	if err == nil {
		t.Fatal("expected kiln temperature error")
	}
	if !errors.Is(err, model.ErrKilnTemp) {
		t.Fatalf("expected ErrKilnTemp, got %v", err)
	}
}
