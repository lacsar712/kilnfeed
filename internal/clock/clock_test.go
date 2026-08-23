package clock

import (
	"context"
	"testing"
	"time"
)

func TestProcessClockAdvance(t *testing.T) {
	start := time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC)
	clk := NewProcessClock(start, 10*time.Millisecond)
	if clk.Now() != start {
		t.Fatal("start mismatch")
	}
	adv := clk.Advance(time.Minute)
	if adv.Sub(start) != time.Minute {
		t.Fatal("advance mismatch")
	}
}

func TestWindowElapsed(t *testing.T) {
	start := time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC)
	clk := NewProcessClock(start, time.Millisecond)
	if !WindowElapsed(clk, start, time.Minute) {
		t.Fatal("window should include start instant")
	}
	clk.Advance(30 * time.Second)
	if !WindowElapsed(clk, start, time.Minute) {
		t.Fatal("window should be active mid-window")
	}
	clk.Advance(31 * time.Second)
	if !WindowClosed(clk, start, time.Minute) {
		t.Fatal("window should be closed")
	}
}

func TestWaitUntilContext(t *testing.T) {
	start := time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC)
	clk := NewProcessClock(start, 5*time.Millisecond)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	target := start.Add(20 * time.Millisecond)
	go func() {
		for i := 0; i < 10; i++ {
			clk.Advance(5 * time.Millisecond)
			time.Sleep(time.Millisecond)
		}
	}()
	if err := WaitUntilContext(ctx, clk, target); err != nil {
		t.Fatal(err)
	}
	if clk.Now().Before(target) {
		t.Fatal("should have advanced to target")
	}
}
