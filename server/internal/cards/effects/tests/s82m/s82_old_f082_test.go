package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f082_test.go — gap7 batch f082 (#6479). Each test plays the real
// catalog entry and asserts what its text says.

const (
	f082Despondent   = "37d93951-eecf-4114-a968-92457ce667a7"
	f082Enraged      = "b727b99b-7d33-4c94-9897-f35aa0ed58fe"
	f082Novellamenta = "2cb37c66-bba4-4f90-9134-6b738462457e"
	f082SlySpy       = "965e8e6a-f503-4208-bb0a-03905841b26f"
	f082Minotaur     = "a37624f9-8763-444b-95f2-f3a8dc63152b"
)

func TestF082EveryCardIsRegisteredFull(t *testing.T) {
	for _, id := range []string{f082Despondent, f082Enraged, f082Novellamenta, f082SlySpy, f082Minotaur} {
		s, ok := effects.Lookup(id)
		if !ok {
			t.Errorf("%s is not registered", id)
			continue
		}
		if s.Completeness != effects.CompletenessFull {
			t.Errorf("%s is %v, want Full", s.Name, s.Completeness)
		}
	}
}

func TestF082NovellamentalFliesAndBlocksOnlyFlyers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := effectstest.SeatsForCombat(g)
	nova := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Novellamental",
		TypeLine: "Creature — Elemental", OracleID: f082Novellamenta, Power: 2, Toughness: 1, Owner: them.ID, Controller: them.ID})
	if !effectstest.HasEffectiveKeyword(t, g, nova, "flying") {
		t.Fatal("Novellamental has flying")
	}
	ground := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Ground attacker",
		TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	flyer := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Flying attacker",
		TypeLine: "Creature — Bird", Power: 1, Toughness: 1, Keywords: []string{"flying"}, Owner: me.ID, Controller: me.ID})
	effectstest.AttackIntoBlocks(t, g, them.ID, ground, flyer)
	if effectstest.BlockRefusal(t, g, nova, ground) == "" {
		t.Error("Novellamental blocked a creature without flying")
	}
	if got := effectstest.BlockRefusal(t, g, nova, flyer); got != "" {
		t.Errorf("Novellamental was refused a flyer: %q", got)
	}
}

func TestF082TargetMinotaurHasProwess(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	id := effectstest.PushCatalogPermanent(g, g.Seats[0].ID, "Target Minotaur", "Creature — Minotaur Warrior", f082Minotaur, false)
	if !effectstest.HasEffectiveKeyword(t, g, id, "prowess") {
		t.Error("Target Minotaur has prowess")
	}
}

func TestF082SlySpyTakesTheTopCardAndLosesLifeEqualToItsManaValue(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	spy := effectstest.PushCatalogPermanent(g, me.ID, "Sly Spy", "Creature — Human Spy", f082SlySpy, false)
	top := uuid.New()
	opp.Library.PushTop(game.Card{InstanceID: top, Name: "Costly Card", TypeLine: "Creature — Bear", ManaCost: "{3}{R}",
		Power: 2, Toughness: 2, Owner: opp.ID, Controller: opp.ID})
	life, handBefore := me.Life, me.Hand.Size()
	oppHandBefore := opp.Hand.Size()

	effectstest.DealCombatDamageToPlayer(g, spy, opp.ID, 2)
	effectstest.PassPriorityAroundTable(t, g)

	if me.Life != life-4 {
		t.Errorf("you lose life equal to the mana value (4): %d → %d", life, me.Life)
	}
	if got := effectstest.ZoneOf(g, top); got != game.ZoneHand {
		t.Fatalf("the revealed card is in %v, want a hand", got)
	}
	// CR 400.3: a card never goes to a hand other than its owner's.
	if opp.Hand.Size() != oppHandBefore+1 || me.Hand.Size() != handBefore {
		t.Errorf("the card goes to its owner's hand: owner %d→%d, you %d→%d", oppHandBefore, opp.Hand.Size(), handBefore, me.Hand.Size())
	}
}

func TestF082SlySpyEmptyLibraryCostsNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	spy := effectstest.PushCatalogPermanent(g, me.ID, "Sly Spy", "Creature — Human Spy", f082SlySpy, false)
	for opp.Library.Size() > 0 {
		_, _ = opp.Library.PopTop()
	}
	life := me.Life
	effectstest.DealCombatDamageToPlayer(g, spy, opp.ID, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life {
		t.Errorf("an empty library reveals nothing: %d → %d", life, me.Life)
	}
}
