package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const gusOracle = "e5629564-fc52-4723-bf65-262f30354288"

func TestGusIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(gusOracle)
	if !ok || spec.Name != "Gus" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("Gus: %+v ok=%v", spec, ok)
	}
}

// castGus casts Gus from the active seat's hand and returns its id.
func castGus(t *testing.T, g *game.Game, me *game.Player) uuid.UUID {
	t.Helper()
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Gus", TypeLine: "Creature — Gus", OracleID: gusOracle,
		Power: 0, Toughness: 0, PrintedPTKnown: true, Owner: me.ID, Controller: me.ID})
	effectstest.AdvanceToMain(t, g)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("CastSpell: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	return id
}

// Gus enters with one counter per game lost to each opponent since the
// last win against them, summed over the opponents; the history is the
// stamp the lobby puts on the seat as the table starts.
func TestGusEntersWithACounterPerGameLostToOpponents(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	me.LostToSinceLastWin = map[uuid.UUID]int{g.Seats[(g.Turn.ActiveSeat+1)%4].ID: 2, g.Seats[(g.Turn.ActiveSeat+2)%4].ID: 1}
	id := castGus(t, g, me)
	if !effectstest.OnBattlefieldByID(g, id) {
		t.Fatal("Gus did not survive")
	}
	if got := effectstest.PlusOnes(g, id); got != 3 {
		t.Errorf("+1/+1 counters = %d, want 3 (2 + 1)", got)
	}
}

// A game the opponent lost to you does not count for them, only your
// own losses to each opponent do.
func TestGusIgnoresOpponentsHistory(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	g.Seats[(g.Turn.ActiveSeat+1)%4].LostToSinceLastWin = map[uuid.UUID]int{me.ID: 4}
	id := castGus(t, g, me)
	g.RunStateChecksForTest()
	if effectstest.OnBattlefieldByID(g, id) {
		t.Error("an opponent's losses to you gave Gus counters")
	}
}

func TestGusIsAZeroZeroWithoutHistory(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	id := castGus(t, g, g.Seats[g.Turn.ActiveSeat])
	g.RunStateChecksForTest()
	if effectstest.OnBattlefieldByID(g, id) {
		t.Error("with no history Gus is a 0/0 and should have died")
	}
}
