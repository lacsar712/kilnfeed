package store

import (
	"testing"

	"github.com/lacsar712/kilnfeed/internal/model"
)

func TestCase(t *testing.T) {
	orig := FeedSnapshot{
		Kiln: model.KilnID("kiln-a1"),
		RampSteps: []RampStep{
			{Step: 1, Rate: 4.2},
		},
	}
	clone := CloneFeedSnapshot(orig)
	clone.RampSteps[0].Rate = 99.0
	if orig.RampSteps[0].Rate == 99.0 {
		t.Fatal("clone mutated original RampSteps backing array")
	}
}
