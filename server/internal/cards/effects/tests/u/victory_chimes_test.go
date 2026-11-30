package testsu

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// victory_chimes_test.go — #5458 (S82): "Untap this artifact during each
// other player's untap step. {T}: A player of your choice adds {C}."

const victoryChimesOracle = "be8b36ce-52c1-4ca0-9141-4c9a80dca3ea"

// The clause it was skipped for: the {C} goes to the chosen player's pool
// (CR 106.4) as the ability resolves (CR 605.3b), with no prompt.
func TestVictoryChimesGivesTheChosenPlayerColorless(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	chimes := effectstest.PushPermanentForTest(g, me.ID, "Victory Chimes", victoryChimesOracle, "Artifact")
	if err := g.ActivateManaAbility(me.ID, chimes, 0, game.ManaAbilityParams{ChosenPlayer: opp.ID}); err != nil {
		t.Fatalf("activate for the opponent: %v", err)
	}
	if opp.ManaPool.CountColor("C") != 1 || opp.ManaPool.Total() != 1 || me.ManaPool.Total() != 0 {
		t.Errorf("pools: me %v opp %v, want one {C} in the opponent's", me.ManaPool, opp.ManaPool)
	}
	if len(g.PendingChoices) != 0 {
		t.Errorf("a printed {C} asked something: %+v", g.PendingChoices)
	}
	if !effectstest.B16Tapped(t, g, chimes) {
		t.Error("Victory Chimes did not tap")
	}
	// Tapped, it cannot be activated again.
	if err := g.ActivateManaAbility(me.ID, chimes, 0, game.ManaAbilityParams{ChosenPlayer: me.ID}); err == nil {
		t.Error("a tapped Victory Chimes was activated")
	}

	// It untaps during another player's untap step, and then taps for me.
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	if effectstest.B16Tapped(t, g, chimes) {
		t.Fatal("Victory Chimes did not untap during the next player's untap step")
	}
	if err := g.ActivateManaAbility(me.ID, chimes, 0, game.ManaAbilityParams{ChosenPlayer: me.ID}); err != nil {
		t.Fatalf("activate for myself: %v", err)
	}
	if me.ManaPool.CountColor("C") != 1 {
		t.Errorf("my pool = %v, want one {C}", me.ManaPool)
	}
}
