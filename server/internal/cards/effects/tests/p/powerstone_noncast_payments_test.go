package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// powerstone_noncast_payments_test.go — tap40 (#8090). A Powerstone's
// mana "can't be spent to cast a nonartifact spell", and nothing else is
// forbidden: turning a permanent face up, foretelling a card and paying a
// cumulative upkeep cast no spell, so the mana pays them. Before, the
// clause admitted only an activation and an artifact cast, so a
// Powerstone's {C}, tapped by hand, sat in the pool while the special
// action was refused as unpaid.

const (
	tap40StratusDancerOracle = "5b6a821c-51e4-44dc-8353-f4d10eab7fcb"
	tap40SawItComingOracle   = "90edaf33-d0ab-47e0-8f6a-6fba38286e6e"
)

// tap40TapPowerstone puts a Powerstone token on the battlefield for the
// active seat and taps it for mana, as a player's click does.
func tap40TapPowerstone(t *testing.T, g *game.Game, me *game.Player) {
	t.Helper()
	stone := effectstest.PushToken(g, me.ID, effects.PowerstoneToken())
	if err := g.ActivateManaAbility(me.ID, stone, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("tap the Powerstone: %v", err)
	}
	if got := me.ManaPool.Total(); got != 1 {
		t.Fatalf("pool holds %d mana after the Powerstone, want 1", got)
	}
}

// Stratus Dancer's megamorph {1}{U}: the Powerstone's {C} and a {U}.
func TestPowerstoneManaPaysToTurnAPermanentFaceUp(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	dancer := effectstest.CastWithAltCost(t, g, "Stratus Dancer", "Creature — Djinn Monk", tap40StratusDancerOracle, "megamorph")
	effectstest.PassPriorityAroundTable(t, g)
	tap40TapPowerstone(t, g, me)
	g.WithWriteLock(func() { me.ManaPool.AddMana(effectstest.ManaTokens("U")...) })
	if err := g.PerformSpecialAction(me.ID, dancer, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true}); err != nil {
		t.Fatalf("turn Stratus Dancer face up with a Powerstone's {C} and {U}: %v", err)
	}
	if c := effectstest.FindBattlefieldCardByID(g, dancer); c == nil || c.FaceDown {
		t.Error("Stratus Dancer is still face down")
	}
	if got := me.ManaPool.Total(); got != 0 {
		t.Errorf("pool holds %d mana after the megamorph cost, want 0", got)
	}
}

// Saw It Coming's foretell {2}: the Powerstone's {C} and one more.
func TestPowerstoneManaPaysToForetellACard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	card := effectstest.HandCardForTest(me, "Saw It Coming", "Instant", tap40SawItComingOracle)
	tap40TapPowerstone(t, g, me)
	g.WithWriteLock(func() { me.ManaPool.AddMana(effectstest.ManaTokens("C")...) })
	if err := g.PerformSpecialAction(me.ID, card, game.SpecialActionForetell, game.SpecialActionParams{Strict: true}); err != nil {
		t.Fatalf("foretell Saw It Coming with a Powerstone's {C}: %v", err)
	}
	if me.Hand.Contains(card) {
		t.Error("Saw It Coming is still in hand")
	}
}

// Guard: the clause itself is unchanged for a cast. A nonartifact spell
// still can't spend the Powerstone's {C}.
func TestPowerstoneManaStillRefusesANonartifactSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	tap40TapPowerstone(t, g, me)
	bear := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: bear, Name: "Bear Cub", TypeLine: "Creature — Bear", ManaCost: "{1}", Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, bear, game.CastSpellParams{Strict: true}); err == nil {
		t.Error("a nonartifact creature spell was paid with a Powerstone's {C}")
	}
}
