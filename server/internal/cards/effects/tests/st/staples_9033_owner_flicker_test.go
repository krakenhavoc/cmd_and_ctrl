package testsst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// "Under its owner's control" is the owner's, not the player's whose ability
// blinks it (#9033): a creature taken from an opponent goes home.
func TestBlinksThatReturnUnderTheOwnersControlGiveAStolenCreatureBack(t *testing.T) {
	steal := func(t *testing.T, g *game.Game) uuid.UUID {
		t.Helper()
		bear := effectstest.PushVanillaCreature(g, g.Seats[1].ID, "Their Bear", 2, 2)
		effectstest.CastCatalogSpell(t, g, "Act of Treason", "Sorcery", effectstest.OracleByName("Act of Treason"), effectstest.B16TargetCard(bear))
		effectstest.PassPriorityAroundTable(t, g)
		if c, _ := g.LookupCardForEffect(bear); c.Controller != g.Seats[0].ID {
			t.Fatal("setup: the creature was not taken")
		}
		return bear
	}
	check := func(t *testing.T, g *game.Game, old uuid.UUID) {
		t.Helper()
		id := effectstest.FindBattlefieldByName(g, "Their Bear")
		if id == uuid.Nil || id == old {
			t.Fatalf("returned as %v (was %v), want a new object", id, old)
		}
		if c, _ := g.LookupCardForEffect(id); c.Controller != g.Seats[1].ID {
			t.Error("the stolen creature came back under its thief's control, want its owner's")
		}
	}

	t.Run("Teleportation Circle", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.PushCatalogPermanent(g, me.ID, "Teleportation Circle", "Enchantment", effectstest.OracleByName("Teleportation Circle"), false)
		bear := steal(t, g)
		effectstest.AdvanceToEndStepOf(t, g, 0)
		effectstest.PickCard(t, g, me.ID, bear)
		effectstest.PassPriorityAroundTable(t, g)
		check(t, g, bear)
	})
	t.Run("Wispweaver Angel", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		bear := steal(t, g)
		effectstest.CastHoldCreature(t, g, "Wispweaver Angel", "Creature — Angel", effectstest.OracleByName("Wispweaver Angel"), 4, 4)
		effectstest.B04WaitForPick(t, g, me.ID)
		effectstest.PickTriggerTarget(t, g, me.ID, bear)
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
		effectstest.PassPriorityAroundTable(t, g)
		check(t, g, bear)
	})
}
