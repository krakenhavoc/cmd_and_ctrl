package testss82v

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// sacrifice_not_yours_test.go: "sacrifice it" does nothing to a permanent
// its instruction's player no longer controls. "A player can't sacrifice
// something that isn't a permanent, or something that's a permanent they
// don't control" (CR 701.21a).

const (
	notYoursGraftedExoskeleton = "f4350c4e-7e53-4401-b889-14bed27bee9c"
	notYoursUnderworldBreach   = "27e0948b-9916-473b-8d8c-a51bdfbc7457"
	notYoursSlaveOfBolas       = "07190a8b-2a59-45b3-9fbf-505161698a9c"
)

func notYoursEquip(t *testing.T, g *game.Game, equipment, host uuid.UUID) {
	t.Helper()
	me := g.Seats[0]
	if err := g.ActivateCatalogAbility(me.ID, equipment, 0, game.ActivateAbilityParams{
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: host}}}); err != nil {
		t.Fatalf("equip: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
}

// An opponent takes the creature that wears your Grafted Exoskeleton. The
// Equipment stays on it and stays yours; moving it to another creature must
// not sacrifice the opponent's creature. While you control the creature, it
// is sacrificed.
func TestGraftedExoskeletonMovedOffACreatureSomeoneElseControls(t *testing.T) {
	for _, stolen := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		first := effectstest.CtrlPushCreature(g, me.ID, "First")
		second := effectstest.CtrlPushCreature(g, me.ID, "Second")
		exo := effectstest.PushCatalogPermanent(g, me.ID, "Grafted Exoskeleton", "Artifact — Equipment", notYoursGraftedExoskeleton, false)
		effectstest.AdvanceToMain(t, g)
		notYoursEquip(t, g, exo, first)
		if stolen {
			effectstest.StealForTest(t, g, first, opp.ID)
		}
		notYoursEquip(t, g, exo, second)
		if got := effectstest.BattlefieldHas(g, first); got != stolen {
			t.Errorf("stolen=%v: the creature the Exoskeleton left is on the battlefield: %v, want %v", stolen, got, stolen)
		}
	}
}

// Slave of Bolas's creature that went back to its owner before the end step.
func TestSlaveOfBolasDoesNotSacrificeACreatureItsOwnerTookBack(t *testing.T) {
	for _, back := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		bear := effectstest.CtrlPushCreature(g, opp.ID, "Bear")
		effectstest.CastCatalogSpell(t, g, "Slave of Bolas", "Sorcery", notYoursSlaveOfBolas,
			[]game.TargetRef{{Kind: game.TargetCard, ID: bear}})
		effectstest.PassPriorityAroundTable(t, g)
		if got := effectstest.ControllerOf(t, g, bear); got != me.ID {
			t.Fatalf("the creature was not taken: controller %v", got)
		}
		if back {
			effectstest.StealForTest(t, g, bear, opp.ID)
		}
		effectstest.AdvanceToEndStep(t, g)
		effectstest.PassPriorityAroundTable(t, g)
		if got := effectstest.BattlefieldHas(g, bear); got != back {
			t.Errorf("taken back=%v: the creature is on the battlefield: %v, want %v", back, got, back)
		}
	}
}

// The shared seam (SacrificePermanent on the ability's own source): the
// enchantment changes hands while its "sacrifice this" is on the stack.
func TestSacrificeThisDoesNothingOnceAnotherPlayerControlsIt(t *testing.T) {
	for _, stolen := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		breach := effectstest.PushCatalogPermanent(g, me.ID, "Underworld Breach", "Enchantment", notYoursUnderworldBreach, false)
		effectstest.AdvanceToEndStep(t, g)
		if stolen {
			effectstest.StealForTest(t, g, breach, opp.ID)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if got := effectstest.BattlefieldHas(g, breach); got != stolen {
			t.Errorf("stolen=%v: the enchantment is on the battlefield: %v, want %v", stolen, got, stolen)
		}
	}
}
