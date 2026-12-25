package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestPredatorsHourAfterCombat8229 is judged78's Predators' Hour (seed
// 7878101, seat 1, round 11). Its frozen views predate the TeamPump the
// card now declares, so the cast in the second main phase after a combat
// with no attack (judged-3641e16c-1895-s1) stays a known miss as captured:
// the flat +0.10 is leftover mana there. Stamped with the purpose a live
// view now carries, the bot keeps the card, since menace and the granted
// combat-damage exile have no combat left this turn. The same stamp on the
// first main phase of that turn (judged-3641e16c-1883-s1), where the blind
// judge casts it and attacks with Olivia, casts it: the team pump prices
// the attack it adds, where the frozen view's +0.10 passed.
func TestPredatorsHourAfterCombat8229(t *testing.T) {
	byID := map[string]Position{}
	for _, p := range loadStrength(t) {
		byID[p.ID] = p
	}
	ctx := context.Background()
	answers := []string{"value"}
	for _, tc := range []struct{ id, frozen string }{
		{"judged-3641e16c-1895-s1", "Cast Predators' Hour"},
		{"judged-3641e16c-1883-s1", "Pass priority"},
	} {
		pos, ok := byID[tc.id]
		if !ok {
			t.Fatalf("%s is not in %s", tc.id, strengthDir)
		}
		for _, r := range Run(ctx, []Position{pos}, heuristic.New(), RunOptions{}).Results {
			if r.Label != tc.frozen {
				t.Errorf("%s frozen view: chose %q (%s), want the captured %q", tc.id, r.Label, r.Reason, tc.frozen)
			}
		}
		stamped := stampHand(t, pos, "Predators' Hour", func(c *protocol.CardView) {
			c.Purpose = &protocol.PurposeView{TeamPump: &protocol.PumpView{Keywords: []string{"menace"}}, Answers: &answers}
		})
		for _, r := range Run(ctx, []Position{stamped}, heuristic.New(), RunOptions{}).Results {
			if r.Outcome != OutcomeAgree {
				t.Errorf("%s stamped view: chose %q (%s), want the judge's move", tc.id, r.Label, r.Reason)
			}
		}
	}
}
