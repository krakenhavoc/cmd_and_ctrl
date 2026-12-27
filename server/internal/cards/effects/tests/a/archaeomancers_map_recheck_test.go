package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Archaeomancer's Map: "Whenever a land an opponent controls enters, if that
// player controls more lands than you, you may put a land card from your hand
// onto the battlefield." The "if" is checked again as the ability resolves
// (CR 603.4), about the player whose land it was.

const archaeomancersMapOracle = "ef833546-f755-4ac5-867a-3926984e68a0"

// mapTable gives seat 1 `maps` Maps, one land on the battlefield and two in
// hand, and seat 0 one land; seat 0 then plays a second.
func mapTable(t *testing.T, maps int) (g *game.Game, active, me *game.Player, played uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	active, me = g.Seats[0], g.Seats[1]
	for i := 0; i < maps; i++ {
		effectstest.PushCatalogPermanent(g, me.ID, "Archaeomancer's Map", "Artifact", archaeomancersMapOracle, false)
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Plains", "Basic Land — Plains", "", false)
	effectstest.PushCatalogPermanent(g, active.ID, "Island", "Basic Land — Island", "", false)
	for i := 0; i < 2; i++ {
		effectstest.PutInHand(me, game.Card{Name: "Plains", TypeLine: "Basic Land — Plains"})
	}
	played = effectstest.B31PlayLand(t, g, "Island", "Basic Land — Island", "")
	return g, active, me, played
}

// putTheOfferedLand takes every land the Map offers and reports how many
// offers there were.
func putTheOfferedLands(t *testing.T, g *game.Game) int {
	t.Helper()
	offers := 0
	for i := 0; i < 10; i++ {
		effectstest.PassPriorityAroundTable(t, g)
		var open *game.PendingChoice
		for _, c := range g.PendingChoices {
			if c != nil {
				open = c
				break
			}
		}
		if open == nil {
			return offers
		}
		if open.Kind == game.PendingChoiceTriggerOrder {
			effectstest.AnswerTriggerOrderInOfferedOrder(t, g)
			continue
		}
		offers++
		if err := g.ResolveChooseCards(open.ID, open.Chooser, open.ChooseCards[:1]); err != nil {
			t.Fatalf("ResolveChooseCards (%s): %v", open.Kind, err)
		}
	}
	t.Fatal("the Map never stopped asking")
	return offers
}

func TestArchaeomancersMapPutsALandWhileThatOpponentIsAhead(t *testing.T) {
	g, _, me, _ := mapTable(t, 1)
	if offers := putTheOfferedLands(t, g); offers != 1 {
		t.Errorf("%d offers, want 1", offers)
	}
	if n := effectstest.CountBattlefieldNamed(g, me.ID, "Plains"); n != 2 {
		t.Errorf("%d Plains, want 2", n)
	}
}

// Two triggers from one land: the first catches its controller up, so the
// second does nothing.
func TestArchaeomancersMapSecondTriggerStopsOnceCaughtUp(t *testing.T) {
	g, _, me, _ := mapTable(t, 2)
	if offers := putTheOfferedLands(t, g); offers != 1 {
		t.Errorf("%d offers, want 1: after the first land that opponent no longer controls more", offers)
	}
	if n := effectstest.CountBattlefieldNamed(g, me.ID, "Plains"); n != 2 {
		t.Errorf("%d Plains, want 2", n)
	}
}

// "That player" is the one whose land entered, though the land has left, and
// not another opponent who is ahead.
func TestArchaeomancersMapReadsThatPlayerAsItResolves(t *testing.T) {
	g, _, me, played := mapTable(t, 1)
	for i := 0; i < 5; i++ {
		effectstest.PushCatalogPermanent(g, g.Seats[2].ID, "Swamp", "Basic Land — Swamp", "", false)
	}
	g.WithWriteLock(func() {
		if err := g.BounceToHandForEffect(played); err != nil {
			t.Fatal(err)
		}
	})
	if offers := putTheOfferedLands(t, g); offers != 0 {
		t.Errorf("%d offers, want 0: that player is no longer ahead", offers)
	}
	if n := effectstest.CountBattlefieldNamed(g, me.ID, "Plains"); n != 1 {
		t.Errorf("%d Plains, want 1", n)
	}
}
