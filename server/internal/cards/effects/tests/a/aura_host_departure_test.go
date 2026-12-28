package testsa

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Animate Dead asking which creature card it enchants as their owner leaves
// the game (#9497's audit, CR 800.4a): only what is left is offered, and with
// nothing left the Aura stays where it is (CR 303.4g).
func TestAuraHostPickFollowsWhatIsLeft(t *testing.T) {
	for _, mineToo := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[2]
		aura := effectstest.AhAnimateDead(me)
		effectstest.AdGraveyardCreature(opp, "Their Zombie")
		effectstest.AdGraveyardCreature(opp, "Their Ghoul")
		mine := aura
		if mineToo {
			mine = effectstest.AdGraveyardCreature(me, "My Ghoul")
		}
		effectstest.SunTitanReturns(t, g, aura)
		if effectstest.AuraHostChoiceFor(g, me.ID) == nil {
			t.Fatal("setup: Animate Dead did not ask what it enchants")
		}
		if err := g.Concede(opp.ID); err != nil {
			t.Fatal(err)
		}
		c := effectstest.AuraHostChoiceFor(g, me.ID)
		if mineToo {
			if c == nil || len(c.PickTargetCards) != 1 || c.PickTargetCards[0] != mine {
				t.Fatalf("prompt %+v, want only my creature card", c)
			}
			effectstest.AnswerAuraHost(t, g, me.ID, effectstest.CardRef(mine))
			continue
		}
		if c != nil {
			t.Fatal("still asking about cards that left the game")
		}
		if effectstest.AdZone(g, aura) != game.ZoneGraveyard {
			t.Errorf("Animate Dead is in %v, want still the graveyard", effectstest.AdZone(g, aura))
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
}
