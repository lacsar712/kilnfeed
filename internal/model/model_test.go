package model

import "testing"

func TestRateSetpointWithin(t *testing.T) {
	sp := RateSetpoint{TonnesPerHour: 10, TolerancePct: 5}
	if !sp.Within(10) {
		t.Fatal("expected within at nominal")
	}
	if !sp.Within(9.6) {
		t.Fatal("expected within at lower bound")
	}
	if sp.Within(8) {
		t.Fatal("expected outside tolerance")
	}
}

func TestFeedScheduleClone(t *testing.T) {
	s := FeedSchedule{
		ID: "sched-1",
		Entries: []FeedScheduleEntry{
			{ID: "e1", Feeder: "f1"},
		},
		Version: 2,
	}
	c := s.Clone()
	if len(c.Entries) != 1 || c.Entries[0].ID != "e1" {
		t.Fatal("clone mismatch")
	}
	s.Entries[0].ID = "mutated"
	if c.Entries[0].ID == "mutated" {
		t.Fatal("clone should be deep for entries slice")
	}
}

func TestParseIDs(t *testing.T) {
	k, err := ParseKilnID("kiln-a")
	if err != nil || k != "kiln-a" {
		t.Fatalf("kiln id: %v", err)
	}
	f, err := ParseFeederID(k, "screw-1")
	if err != nil || f.String() != "kiln-a-screw-1" {
		t.Fatalf("feeder id: %v %s", err, f)
	}
}
