package testsi

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// A copy of a spell copies the alternative cost paid for it (CR 707.10), so a
// Double Major on an Overlord cast for its impending cost makes a token that
// enters with its time counters and isn't a creature (CR 702.176a). One that
// enters as an Essence of the Wild has no such text (CR 614.12).
func TestTheTokenOfACopiedImpendingSpellIsImpendingToo(t *testing.T) {
	const overlord, essence = "4669e8c7-fc37-4b97-9cb7-8d29b43d9176", "9d105f83-583d-438b-8f26-b39e818ed295"
	for _, tc := range []struct {
		altCost      string
		underEssence bool
		counters     int
		creature     bool
	}{
		{"impending", false, 4, false},
		{"", false, 0, true},
		{"impending", true, 0, true},
	} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		if tc.underEssence {
			effectstest.B12Push(g, me.ID, "Essence of the Wild", "Creature — Avatar", essence, 6, 6)
		}
		id := effectstest.HandCardFull(me, "Overlord of the Hauntwoods", "Enchantment Creature — Avatar Horror", "{3}{G}{G}", overlord, []string{"G"})
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{AlternativeCost: tc.altCost}); err != nil {
			t.Fatalf("cast: %v", err)
		}
		if _, err := effectstest.CastWithOptionalCosts(t, g, "Double Major", "Instant", effectstest.OracleDoubleMajor,
			[]game.TargetRef{{Kind: game.TargetCard, ID: id}}, nil, nil); err != nil {
			t.Fatalf("cast Double Major: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		g = effectstest.RestoreRoundTrip(t, g, true)
		effectstest.PassPriorityAroundTable(t, g)
		found := false
		for _, c := range g.Battlefield.Cards {
			if !c.IsToken() || c.IsLand() {
				continue
			}
			found = true
			if got := c.Counters[game.CounterTime]; got != tc.counters || c.IsCreature() != tc.creature {
				t.Errorf("cost %q, under Essence %v: the token %s has %d time counters and is a creature: %v, want %d and %v",
					tc.altCost, tc.underEssence, c.Name, got, c.IsCreature(), tc.counters, tc.creature)
			}
		}
		if !found {
			t.Errorf("cost %q, under Essence %v: no token of the copied spell", tc.altCost, tc.underEssence)
		}
	}
}
