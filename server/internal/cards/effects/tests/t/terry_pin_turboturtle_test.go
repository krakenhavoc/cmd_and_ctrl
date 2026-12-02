package testst

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	terryPinOracle = "25797228-948e-450b-ad4b-2e33c3a69b73"
	terryPinIgnus  = "eca27964-accc-46cc-8aff-a06183e61e9c"
)

func TestTerryPinIsFullWithNoCaveats(t *testing.T) {
	spec, ok := effects.Lookup(terryPinOracle)
	if !ok {
		t.Fatal("Terry Pin, Turboturtle is not registered")
	}
	if spec.Name != "Terry Pin, Turboturtle" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

// "You may ignore the words 'Activate only as a sorcery'": equip (CR 702.6a
// expands to those words) is activated in an end step.
func TestTerryPinOpensEquipInAnEndStep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.PushCreatureToBattlefieldForTest(g, me.ID, "Bear")
	sword := effectstest.PushCatalogPermanent(g, me.ID, "Bonesplitter", "Artifact — Equipment", effectstest.BonesplitterTimingOracle, false)
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.FillPool(me, 4)
	equip := func() error {
		return g.ActivateCatalogAbility(me.ID, sword, 0, game.ActivateAbilityParams{
			Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}},
		})
	}
	if err := equip(); err != game.ErrSorcerySpeedRequired {
		t.Fatalf("setup: equip in an end step without Terry Pin: got %v", err)
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Terry Pin, Turboturtle", "Legendary Creature — Turtle Athlete", terryPinOracle, false)
	if err := equip(); err != nil {
		t.Fatalf("equip in an end step with Terry Pin: %v", err)
	}
}

// On an opponent's turn too, with a spell on the stack: the words are the
// ability's whole window, and they are ignored.
func TestTerryPinOpensEquipOnAnOpponentsTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[g.Turn.ActiveSeat]
	me := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	bear := effectstest.PushCreatureToBattlefieldForTest(g, me.ID, "Bear")
	sword := effectstest.PushCatalogPermanent(g, me.ID, "Bonesplitter", "Artifact — Equipment", effectstest.BonesplitterTimingOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Terry Pin, Turboturtle", "Legendary Creature — Turtle Athlete", terryPinOracle, false)
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityOnce(t, g)
	if g.Seats[g.Turn.PriorityHolder].ID != me.ID || g.Seats[g.Turn.ActiveSeat].ID != opp.ID {
		t.Fatal("setup: I do not hold priority on an opponent's turn")
	}
	effectstest.FillPool(me, 4)
	if err := g.ActivateCatalogAbility(me.ID, sword, 0, game.ActivateAbilityParams{
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}},
	}); err != nil {
		t.Fatalf("equip on an opponent's turn with Terry Pin: %v", err)
	}
}

// "You": an opponent's Equipment keeps its window.
func TestTerryPinDoesNotOpenAnOpponentsAbilities(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	theirBear := effectstest.PushCreatureToBattlefieldForTest(g, opp.ID, "Their Bear")
	theirSword := effectstest.PushCatalogPermanent(g, opp.ID, "Bonesplitter", "Artifact — Equipment", effectstest.BonesplitterTimingOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Terry Pin, Turboturtle", "Legendary Creature — Turtle Athlete", terryPinOracle, false)
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.FillPool(opp, 4)
	err := g.ActivateCatalogAbility(opp.ID, theirSword, 0, game.ActivateAbilityParams{
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: theirBear}},
	})
	if err != game.ErrSorcerySpeedRequired {
		t.Errorf("an opponent's Terry Pin opened their equip: got %v", err)
	}
}

// A mana ability that prints the words (Grinning Ignus) is opened too.
func TestTerryPinOpensGrinningIgnus(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	me := g.Seats[g.Turn.ActiveSeat]
	ignus := effectstest.B12Push(g, me.ID, "Grinning Ignus", "Creature — Elemental", terryPinIgnus, 2, 2)
	effectstest.FloatMana(t, g, me, "{R}")
	if err := g.ActivateManaAbility(me.ID, ignus, 0, game.ManaAbilityParams{}); err == nil {
		t.Fatal("setup: Grinning Ignus activated in the beginning of combat step")
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Terry Pin, Turboturtle", "Legendary Creature — Turtle Athlete", terryPinOracle, false)
	if err := g.ActivateManaAbility(me.ID, ignus, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("Grinning Ignus with Terry Pin in the beginning of combat step: %v", err)
	}
	if !me.Hand.Contains(ignus) {
		t.Error("the Ignus was not returned to its owner's hand")
	}
}
