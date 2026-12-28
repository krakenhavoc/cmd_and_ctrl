package testsso

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// mutated_dies_trigger_test.go — CR 702.140e, 603.10a: a mutated permanent has
// every ability of the cards under it, so "when this creature dies" on one of
// them triggers, read off the permanent as it last was.

func mutatedOver(t *testing.T, g *game.Game, me *game.Player, name, oracle string) (host, top uuid.UUID) {
	t.Helper()
	host = effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, OracleID: oracle, TypeLine: "Creature — Beast", ManaCost: "{2}{G}",
		Power: 3, Toughness: 3, Owner: me.ID, Controller: me.ID,
	})
	return host, mutateOnto(t, g, me, splitTop, false, host)
}

func TestADiesTriggerUnderAMutatedPermanentFires(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AuraSeedLibrary(me, 5)
	host, _ := mutatedOver(t, g, me, "Filigree Familiar", "b544f690-e4bf-4a5b-984d-9256518fd574")
	hand := me.Hand.Size()
	castAt(t, g, "Murder", "Instant", returnMurderOracle, host)
	answerOrderPrompts(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size() - hand; got != 1 {
		t.Errorf("drew %d as the creature on Filigree Familiar died, want 1", got)
	}
}

// CR 730.3c: "return it" finds both cards.
func TestADiesReturnUnderAMutatedPermanentFindsBothCards(t *testing.T) {
	for _, c := range []struct {
		name, oracle string
		zone         game.ZoneKind
	}{
		{"Mortus Strider", "15af3bd0-022b-472e-b21e-29b925b7692b", game.ZoneHand},
		{"Infernal Vessel", "0e13c283-f462-441f-a8a5-0c75a59ff1d9", game.ZoneBattlefield},
	} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		host, top := mutatedOver(t, g, me, c.name, c.oracle)
		castAt(t, g, "Murder", "Instant", returnMurderOracle, host)
		answerOrderPrompts(t, g, me.ID)
		effectstest.PassPriorityAroundTable(t, g)
		for _, id := range []uuid.UUID{host, top} {
			if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != c.zone {
				t.Errorf("%s: a card of the mutated permanent is not in the %s", c.name, c.zone)
			}
		}
	}
}

// An ability-removing effect takes the merged abilities too.
func TestAMutatedPermanentThatLostItsAbilitiesHasNoDiesTrigger(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AuraSeedLibrary(me, 5)
	host, _ := mutatedOver(t, g, me, "Filigree Familiar", "b544f690-e4bf-4a5b-984d-9256518fd574")
	castAt(t, g, "Kenrith's Transformation", "Enchantment — Aura", "a492a323-df8a-40fd-bff0-50091baa7700", host)
	hand := me.Hand.Size()
	castAt(t, g, "Murder", "Instant", returnMurderOracle, host)
	answerOrderPrompts(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size() - hand; got != 0 {
		t.Errorf("drew %d with its abilities gone, want 0", got)
	}
}
