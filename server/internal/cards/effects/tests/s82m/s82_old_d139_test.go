package testss82m

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const oldD139WowzerOracle = "affbbc80-3224-4c4e-bc57-a31f966f929f"

func TestOldD139WowzerIsRegisteredFull(t *testing.T) {
	def, ok := effects.Lookup(oldD139WowzerOracle)
	if !ok || def.Name != "Wowzer, the Aspirational" || def.Completeness != effects.CompletenessFull || len(def.Caveats) != 0 {
		t.Fatalf("Wowzer: %+v ok=%v", def, ok)
	}
}

func TestOldD139WowzerWinsOnlyWhenEveryClauseHolds(t *testing.T) {
	all := []string{"Blood", "Clue", "Food", "Map", "Powerstone", "Treasure"}
	for _, tc := range []struct {
		name    string
		skip    string
		energy  int
		monarch bool
		city    bool
		init    bool
		wins    bool
	}{
		{"everything", "", 1, true, true, true, true},
		{"no energy", "", 0, true, true, true, false},
		{"not the monarch", "", 1, false, true, true, false},
		{"no city's blessing", "", 1, true, false, true, false},
		{"no initiative", "", 1, true, true, false, false},
		{"no Blood", "Blood", 1, true, true, true, false},
		{"no Clue", "Clue", 1, true, true, true, false},
		{"no Food", "Food", 1, true, true, true, false},
		{"no Map", "Map", 1, true, true, true, false},
		{"no Powerstone", "Powerstone", 1, true, true, true, false},
		{"no Treasure", "Treasure", 1, true, true, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			wowzer := effectstest.PushCatalogPermanent(g, me.ID, "Wowzer, the Aspirational", "Legendary Snow Creature — Wurm", oldD139WowzerOracle, false)
			for _, sub := range all {
				if sub != tc.skip {
					effectstest.B12Push(g, me.ID, sub+" token", "Artifact — "+sub, "", 0, 0)
				}
			}
			me.Energy = tc.energy
			me.CitysBlessing = tc.city
			if tc.monarch {
				g.Monarch = me.ID
			}
			if tc.init {
				g.Initiative = me.ID
			}
			effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
			if err := g.DeclareAttacker(wowzer, opp.ID); err != nil {
				t.Fatalf("DeclareAttacker: %v", err)
			}
			effectstest.LockInAttacks(t, g)
			effectstest.PassPriorityAroundTable(t, g)
			seat, ok := g.WinnerSeat()
			if won := ok && seat == 0; won != tc.wins {
				t.Errorf("won = %v, want %v", won, tc.wins)
			}
		})
	}
}
