package testsex

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Elder Brain: "You may play lands and cast spells from among the exiled
// cards for as long as they remain exiled" is part of the attack trigger's
// effect, so it belongs to that trigger's controller and lasts after the
// Elder Brain has left the battlefield or changed controllers.

const elderBrainOutlivesOracle = "e537bd23-7368-459b-badf-b7b7c112c88a"

func elderBrainOutlivesAttack(t *testing.T) (g *game.Game, me *game.Player, brain, theirs, land uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me = g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	brain = effectstest.PushDiesCreatureForTest(g, me.ID, "Elder Brain", elderBrainOutlivesOracle, "Creature — Horror", 6, 6)
	theirs = effectstest.CcHandCard(opp, "Their Bear", "Creature — Bear", "{1}{G}")
	land = effectstest.CcHandCard(opp, "Their Forest", "Basic Land — Forest", "")
	effectstest.SeedLibrary(opp, "A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K")
	effectstest.DeclareAttack(t, g, opp.ID, brain)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(theirs) || !g.Exile.Contains(land) {
		t.Fatal("the attacked player's hand was not exiled")
	}
	return g, me, brain, theirs, land
}

func TestElderBrainsExiledCardsStayPlayableAfterItDies(t *testing.T) {
	g, me, brain, theirs, land := elderBrainOutlivesAttack(t)
	effectstest.KillCreature(t, g, me.ID, brain)
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	effectstest.FloatMana(t, g, me, "{B}{B}")
	if err := g.CastSpell(me.ID, theirs, game.CastSpellParams{FromZone: "exile", Strict: true}); err != nil {
		t.Errorf("cast an exiled card with mana of the wrong color after the Elder Brain died: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if err := g.CastSpell(me.ID, land, game.CastSpellParams{FromZone: "exile"}); err != nil {
		t.Errorf("play an exiled land after the Elder Brain died: %v", err)
	}
}

func TestElderBrainsPermissionDoesNotFollowItsController(t *testing.T) {
	g, me, brain, theirs, _ := elderBrainOutlivesAttack(t)
	thief := g.Seats[(g.Turn.ActiveSeat+2)%len(g.Seats)]
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == brain {
				g.Battlefield.Cards[i].Controller = thief.ID
			}
		}
	})
	if perm := effectstest.PermissionFor(g, me.ID, theirs); perm == nil {
		t.Error("the player who attacked with the Elder Brain lost the exiled cards with it")
	}
	g.ReadSnapshot(func() {
		if perm := g.CastPermissionOnCardByIDForEffect(theirs); perm != nil && perm.Player == thief.ID {
			t.Error("the Elder Brain's new controller may play the cards")
		}
	})
}
