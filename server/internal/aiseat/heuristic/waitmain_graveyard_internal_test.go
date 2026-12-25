package heuristic

import (
	"context"
	"testing"
)

// TestSkeletonCrewWaitsBesideAHeldCommit pins #8326's
// judged-25bc1c71-2225-s0 (data98, seed 9898102, round 13): at 3 life in
// its upkeep the bot no longer pays Skeleton Crew's {5}{B} from its
// graveyard, which left Commit at the 16/16 Genesis Hydra uncastable.
func TestSkeletonCrewWaitsBesideAHeldCommit(t *testing.T) {
	in := loadStrengthPosition(t, "judged-25bc1c71-2225-s0")
	pick := func(cfg Config) string {
		d, err := NewWithConfig(cfg).Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		return in.Moves[d.Index].Label
	}
	const crew = "Skeleton Crew: {5}{B}: Return this card from your graveyard to the battlefield tapped."
	if got := pick(DefaultConfig()); got == crew {
		t.Errorf("the bot paid Skeleton Crew in its upkeep beside a held Commit")
	}
	off := DefaultConfig()
	off.WaitForMainFromGraveyard = false
	if got := pick(off); got != crew {
		t.Errorf("switch off: chose %q; the test no longer shows the difference", got)
	}
}
