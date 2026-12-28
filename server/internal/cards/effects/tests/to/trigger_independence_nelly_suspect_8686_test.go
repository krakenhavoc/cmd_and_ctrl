package teststo

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// trigger_independence_nelly_suspect_8686_test.go — #8686 (from #8659's
// table, data122 seed 12220000 round 11): Nelly Borca's "suspect target
// creature. Then goad all suspected creatures" was a closure, so beside
// Giggling Skitterspike's attack damage the batch asked "The game can't yet
// compare Nelly Borca's trigger with the others". It is a declared step now
// (FootprintSuspectTargetsGoadSuspected): a write of its target and of every
// suspected creature, which the Skitterspike's damage to each opponent
// doesn't touch. Two items that suspect still tie
// (game/suspect_goad_footprint_8686_test.go).

// Nelly and the Skitterspike (power 3) attack; Nelly targets a creature of a
// third seat while a fourth seat's creature is suspected already.
func TestNellyBorcasAccusationBesideSkitterspikeDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	third := g.Seats[(g.Turn.ActiveSeat+2)%len(g.Seats)]
	fourth := g.Seats[(g.Turn.ActiveSeat+3)%len(g.Seats)]
	nelly := effectstest.B21Push(g, me.ID, "Nelly Borca, Impulsive Accuser", "Legendary Creature — Human Detective", nellyBorcaOracle, 2, 4)
	spike := pushSkitterspike8659(g, me.ID, 3)
	foe := effectstest.B21Push(g, third.ID, "Foe Bear", "Creature — Bear", "", 2, 2)
	already := effectstest.B21Push(g, fourth.ID, "Suspected Bear", "Creature — Bear", "", 2, 2)
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].InstanceID == already {
			g.Battlefield.Cards[i].Suspected = true
		}
	}
	oppLife, thirdLife := opp.Life, third.Life
	declareAt(t, g, map[uuid.UUID]uuid.UUID{nelly: opp.ID, spike: opp.ID})
	for i := 0; i < 4; i++ {
		if c := effectstest.TriggerOrderPrompt(g); c != nil {
			t.Fatalf("a trigger-order prompt opened: %q", c.TriggerOrderWhy)
		}
		if effectstest.LatestPickTarget(g, me.ID) == nil {
			break
		}
		effectstest.PickCard(t, g, me.ID, foe)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if opp.Life != oppLife-3 || third.Life != thirdLife-3 {
		t.Errorf("life %d and %d, want %d and %d", opp.Life, third.Life, oppLife-3, thirdLife-3)
	}
	for _, id := range []uuid.UUID{foe, already} {
		c, ok := effectstest.BattlefieldCard(g, id)
		if !ok || !c.Suspected || !slices.Contains(c.AllGoaders(), me.ID) {
			t.Errorf("%s: suspected %v, goads %v; want suspected and goaded by me", c.Name, c.Suspected, c.Goads)
		}
	}
}
