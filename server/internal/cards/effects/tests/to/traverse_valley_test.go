package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// traverse_valley_test.go — S9-12: "Kicker—Forage. Seek a nonbasic land
// card. If this spell was kicked, put that card onto the battlefield
// tapped."

const traverseValleyOracle = "6fe8ffff-29bc-451f-805f-ddf599e0d76d"

type valleyTable struct {
	g      *game.Game
	me     *game.Player
	dunes  uuid.UUID // the one nonbasic land in the library
	forest uuid.UUID // a basic land in the library
}

func valleySetup(t *testing.T) valleyTable {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	w := valleyTable{g: g, me: me}
	me.Library.Cards = nil
	w.forest = uuid.New()
	me.Library.PushTop(game.Card{InstanceID: w.forest, Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
	w.dunes = uuid.New()
	me.Library.PushTop(game.Card{InstanceID: w.dunes, Name: "Shifting Dunes", TypeLine: "Land — Desert", Owner: me.ID, Controller: me.ID})
	effectstest.AdvanceToMain(t, g)
	return w
}

func (w valleyTable) cast(t *testing.T, params game.CastSpellParams) error {
	t.Helper()
	effectstest.FloatMana(t, w.g, w.me, "{G}")
	params.Strict = true
	_, err := effectstest.AvB13Cast(t, w.g, game.Card{Name: "Traverse Valley", TypeLine: "Sorcery", ManaCost: "{G}", OracleID: traverseValleyOracle}, params)
	return err
}

func TestTraverseValleyUnkickedSeeksIntoTheHand(t *testing.T) {
	w := valleySetup(t)
	if err := w.cast(t, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, w.g)
	if !w.me.Hand.Contains(w.dunes) {
		t.Error("the nonbasic land should have been sought into the hand")
	}
	if w.me.Hand.Contains(w.forest) {
		t.Error("a basic land is not a nonbasic land card")
	}
}

func TestTraverseValleyKickedByExilingThreeCardsPutsTheLandOntoTheBattlefieldTapped(t *testing.T) {
	w := valleySetup(t)
	fuel := effectstest.FgGraveyard(w.me, 3)
	if err := w.cast(t, game.CastSpellParams{OptionalCosts: []int{0}, ExileIDs: fuel}); err != nil {
		t.Fatalf("kicked by exiling three cards: %v", err)
	}
	if effectstest.FgForages(w.g, w.me.ID) != 1 {
		t.Error("paying the kicker by exiling three cards is a forage")
	}
	effectstest.PassPriorityAroundTable(t, w.g)
	c, ok := effectstest.BattlefieldCard(w.g, w.dunes)
	if !ok || !c.Tapped {
		t.Fatal("the kicked seek should put the nonbasic land onto the battlefield tapped")
	}
	for _, id := range fuel {
		if !w.g.Exile.Contains(id) {
			t.Error("the three graveyard cards should be exiled")
		}
	}
}

func TestTraverseValleyKickedBySacrificingAFood(t *testing.T) {
	w := valleySetup(t)
	food := effectstest.FgFoodToken(t, w.g, w.me.ID)
	if err := w.cast(t, game.CastSpellParams{OptionalCosts: []int{1}, SacrificeIDs: []uuid.UUID{food}}); err != nil {
		t.Fatalf("kicked by sacrificing a Food: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, w.g)
	if !w.g.Battlefield.Contains(w.dunes) {
		t.Error("the kicked seek should put the land onto the battlefield")
	}
}

func TestTraverseValleyRefusesForagingBothWays(t *testing.T) {
	w := valleySetup(t)
	fuel := effectstest.FgGraveyard(w.me, 3)
	food := effectstest.FgFoodToken(t, w.g, w.me.ID)
	if err := w.cast(t, game.CastSpellParams{OptionalCosts: []int{0, 1}, ExileIDs: fuel, SacrificeIDs: []uuid.UUID{food}}); err == nil {
		t.Fatal("Kicker—Forage was paid both ways at once")
	}
}
