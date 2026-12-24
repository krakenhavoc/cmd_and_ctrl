package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// anyones_permanents_pick_test.go — #7485: an optional own_permanents pick
// over everyone's permanents is not a cost, so the expansion cap keeps the
// best of the chooser's and of the others', not the cheapest.

// TestDuneblastOffersTheCastersBestCreaturePastTheCap resolves the real
// Duneblast on a board wider than the cap.
func TestDuneblastOffersTheCastersBestCreaturePastTheCap(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[1]
	theirs := effectstest.TdCreature(g, opp.ID, "Their Best", 5, 5)
	for range 15 {
		effectstest.TdCreature(g, opp.ID, "Survivor", 1, 1)
	}
	small := effectstest.TdCreature(g, me.ID, "Small", 2, 2)
	best := effectstest.TdCreature(g, me.ID, "Best", 6, 6)
	effectstest.TdCastFromHand(t, g, game.Card{Name: "Duneblast", TypeLine: "Sorcery",
		OracleID: "14104a52-c4e8-4755-8196-7fa5c5a35f36", ManaCost: "{4}{W}{B}{G}"}, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOwnPermanents, me.ID) == nil {
		t.Fatal("Duneblast asked nothing; the test no longer reaches the pick")
	}

	worth := powerScorer(g)
	moves := legal.EnumerateForWithOptions(g, me.ID, legal.Options{OrderTargets: worth, OrderCostFuel: worth})
	offered := choiceCardIDs(t, moves)
	if len(offered) == 0 || len(offered) >= 18 {
		t.Fatalf("%d creatures offered of 18; the cap is not measuring anything", len(offered))
	}
	if offered[0] != best.String() {
		t.Errorf("the first offer is %s, want the caster's 6/6 %s", offered[0], best)
	}
	for name, id := range map[string]uuid.UUID{"the caster's 2/2": small, "the opponent's 5/5": theirs} {
		if !contains(offered, id) {
			t.Errorf("%s is not among the %d offers", name, len(offered))
		}
	}
	if !anyLabelContains(moves, "choose nothing") {
		t.Errorf("choosing nothing is not offered: %v", labels(moves))
	}
}

// TestAnOptionalCostStillOffersTheCheapestFirst: a floor-0 pick over the
// chooser's own permanents ("sacrifice any number of creatures") spends
// what it names, and so does one that also offers a permanent the chooser
// owns under an opponent's control (Phenomenon Investigators).
func TestAnOptionalCostStillOffersTheCheapestFirst(t *testing.T) {
	for _, lent := range []bool{false, true} {
		g := newTable(t)
		seat := g.Seats[0]
		all, biggest := pickBoard(g, seat, 20)
		if lent {
			for i := range g.Battlefield.Cards {
				if g.Battlefield.Cards[i].InstanceID == all[10] {
					g.Battlefield.Cards[i].Controller = g.Seats[1].ID
				}
			}
		}
		g.WithWriteLock(func() {
			if _, err := g.PermanentsPickedThenKeyedForEffect(game.PermanentPickPrompt{
				Chooser: seat.ID, Question: "test — any you own", Of: []uuid.UUID{seat.ID},
				Candidates: func(*game.Game, uuid.UUID) ([]uuid.UUID, int, int) { return all, 0, 1 },
			}, testRunHookThen, runHook(func(*game.Game, game.RunDone) error { return nil })); err != nil {
				t.Fatalf("PermanentsPickedThenKeyedForEffect: %v", err)
			}
		})
		worth := powerScorer(g)
		offered := choiceCardIDs(t, legal.EnumerateForWithOptions(g, seat.ID, legal.Options{OrderTargets: worth, OrderCostFuel: worth}))
		if len(offered) == 0 || len(offered) >= len(all) {
			t.Fatalf("lent %v: %d of %d offered; the cap is not measuring anything", lent, len(offered), len(all))
		}
		if offered[0] != all[0].String() || contains(offered, biggest) {
			t.Errorf("lent %v: offered %s first, the 20/20 offered: %v; want the 1/1 first and no 20/20", lent, offered[0], contains(offered, biggest))
		}
	}
}

// TestAnOptionalDiscardStillOffersTheCheapestFirst: Mox Diamond's "you may
// discard a land card" as it enters.
func TestAnOptionalDiscardStillOffersTheCheapestFirst(t *testing.T) {
	stubEntryChoiceCatalog(t)
	g := newTable(t)
	me := g.Seats[0]
	clearHand(me)
	keep := map[uuid.UUID]float64{}
	var cheapest, dearest uuid.UUID
	for i := range 20 {
		id := handCard(me, basic("Forest", "Forest"))
		keep[id] = float64(20 - i)
		if i == 0 {
			dearest = id
		}
		cheapest = id
	}
	openEntryChoice(t, g, game.PendingChoiceEntryDiscardFromHand,
		game.Card{Name: "Test Mox", TypeLine: "Artifact", OracleID: entryDiscardOracle})
	worth := func(c legal.TargetCandidate) float64 { return keep[c.ID] }
	offered := choiceCardIDs(t, legal.EnumerateForWithOptions(g, me.ID, legal.Options{OrderTargets: worth, OrderCostFuel: worth}))
	if len(offered) == 0 || len(offered) >= 20 {
		t.Fatalf("%d of 20 offered; the cap is not measuring anything", len(offered))
	}
	if offered[0] != cheapest.String() || contains(offered, dearest) {
		t.Errorf("offered %s first, the dearest land offered: %v; want the cheapest first and not the dearest", offered[0], contains(offered, dearest))
	}
}
