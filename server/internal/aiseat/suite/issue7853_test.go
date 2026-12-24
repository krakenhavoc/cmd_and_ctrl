package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// issue7853_test.go pins #7853 (judged59): under its own wipe, Viscera
// Seer sacrificed itself while other doomed creatures were still on
// offer, which ends the scries they would have bought.
//
//   - `judged-86748a3c-1810-s3` (seed 7990305, lcc-blood-rites): The Night
//     of the Doctor's chapter I on the stack, Skeleton Pirate and Cordial
//     Vampire still offered.
//   - `judged-de7c7c3f-2062-s1` (seed 7990303, lcc-blood-rites): its own
//     Fumigate on the stack, a Vampire Demon still offered.
func TestVisceraSeerSacrificesItselfLast(t *testing.T) {
	want := map[string]bool{"judged-86748a3c-1810-s3": true, "judged-de7c7c3f-2062-s1": true}
	var pos []Position
	for _, p := range loadStrength(t) {
		if want[p.ID] {
			pos = append(pos, p)
		}
	}
	if len(pos) != len(want) {
		t.Fatalf("found %d of the %d positions in %s", len(pos), len(want), strengthDir)
	}
	run := func(cfg heuristic.Config) []Result {
		return Run(context.Background(), pos, heuristic.NewWithConfig(cfg), RunOptions{}).Results
	}
	for _, r := range run(heuristic.DefaultConfig()) {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q (%s); want another doomed creature before the outlet", r.ID, r.Label, r.Reason)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.OutletSacrificesLast = false
	for _, r := range run(cfg) {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with OutletSacrificesLast off the bot still chose %q; the switch is not what fixes it", r.ID, r.Label)
		}
	}
}
