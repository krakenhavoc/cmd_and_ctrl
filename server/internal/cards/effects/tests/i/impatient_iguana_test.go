package testsi

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// impatient_iguana_test.go — S82 seam S10-20 (#6479): "If Impatient Iguana is
// in your opening hand and you're not the starting player, you may reveal it.
// If you do, you become the starting player."

const iguanaOracle = "13de3a23-b78c-4298-a10b-4da0cc07f046"

func iguanaCard() game.Card {
	return game.Card{Name: "Impatient Iguana", TypeLine: "Creature — Lizard Wizard", ManaCost: "{1}{R}", OracleID: iguanaOracle, Power: 2, Toughness: 1}
}

// iguanaTable deals the Iguana to the seats `after` places after the starting
// seat, fillers to the rest, and keeps every hand.
func iguanaTable(t *testing.T, after ...int) (*game.Game, int) {
	t.Helper()
	g := effectstest.OpeningTable(t)
	start := g.StartingSeat
	holders := map[int]bool{}
	for _, k := range after {
		holders[(start+k)%4] = true
	}
	for s := range 4 {
		if holders[s] {
			effectstest.HandWith(g, s, iguanaCard(), effectstest.FillerCard("Spare"))
		} else {
			effectstest.HandWith(g, s, effectstest.FillerCard("Nothing special"))
		}
	}
	effectstest.KeepAll(t, g)
	return g, start
}

func iguanaOffer(t *testing.T, g *game.Game) *game.PendingChoice {
	t.Helper()
	offers := effectstest.ChoicesOf(g, game.PendingChoiceConfirm)
	if len(offers) != 1 {
		t.Fatalf("%d open offers, want 1", len(offers))
	}
	return offers[0]
}

func TestImpatientIguanaRevealedMakesItsOwnerTheStartingPlayer(t *testing.T) {
	g, start := iguanaTable(t, 2)
	holder := (start + 2) % 4
	offer := iguanaOffer(t, g)
	if offer.Chooser != g.Seats[holder].ID {
		t.Fatalf("the offer is for %v, want seat %d", offer.Chooser, holder)
	}
	// Turn one has not begun while the question is open.
	if g.Turn.Step != game.StepUntap {
		t.Fatalf("the first step ran before the answer: step %v", g.Turn.Step)
	}
	if err := g.ResolveConfirm(offer.ID, g.Seats[holder].ID, true); err != nil {
		t.Fatalf("accept: %v", err)
	}
	if g.StartingSeat != holder || g.Turn.ActiveSeat != holder || g.Turn.Seq != 1 {
		t.Fatalf("starting seat %d, active seat %d (turn %d); want %d", g.StartingSeat, g.Turn.ActiveSeat, g.Turn.Seq, holder)
	}
	if g.Seats[holder].TurnsBegun != 1 || g.Seats[start].TurnsBegun != 0 {
		t.Errorf("turns begun: holder %d, old starter %d; want 1 and 0", g.Seats[holder].TurnsBegun, g.Seats[start].TurnsBegun)
	}
	if g.Turn.Step == game.StepUntap {
		t.Error("the first step did not begin after the last answer")
	}
	if _, ok := effectstest.HandCardNamed(g.Seats[holder], "Impatient Iguana"); !ok {
		t.Error("the revealed Iguana left its owner's hand")
	}
	if len(g.PendingChoices) != 0 {
		t.Errorf("prompts left over: %+v", g.PendingChoices)
	}
}

func TestImpatientIguanaDeclinedChangesNothing(t *testing.T) {
	g, start := iguanaTable(t, 1)
	offer := iguanaOffer(t, g)
	if err := g.ResolveConfirm(offer.ID, offer.Chooser, false); err != nil {
		t.Fatalf("decline: %v", err)
	}
	if g.StartingSeat != start || g.Turn.ActiveSeat != start {
		t.Fatalf("starting seat %d, active %d; want %d", g.StartingSeat, g.Turn.ActiveSeat, start)
	}
	if g.Turn.Step == game.StepUntap {
		t.Error("the first step did not begin after the answer")
	}
}

// The starting player is never asked, and its game begins as ever.
func TestImpatientIguanaIsNotOfferedToTheStartingPlayer(t *testing.T) {
	g, _ := iguanaTable(t, 0)
	if len(g.PendingChoices) != 0 {
		t.Fatalf("the starting player was asked: %+v", g.PendingChoices)
	}
	if g.Turn.Step == game.StepUntap {
		t.Error("the first step was held")
	}
}

// CR 103.6: in turn order, one at a time; the last to reveal one is the
// starting player.
func TestImpatientIguanaSeveralAreAskedInTurnOrder(t *testing.T) {
	g, start := iguanaTable(t, 3, 1)
	first := (start + 1) % 4
	second := (start + 3) % 4
	offer := iguanaOffer(t, g)
	if offer.Chooser != g.Seats[first].ID {
		t.Fatalf("first asked %v, want seat %d", offer.Chooser, first)
	}
	if err := g.ResolveConfirm(offer.ID, offer.Chooser, true); err != nil {
		t.Fatalf("accept: %v", err)
	}
	if g.StartingSeat != first || g.Turn.Step != game.StepUntap {
		t.Fatalf("after the first reveal: starting %d, step %v; want %d and still held", g.StartingSeat, g.Turn.Step, first)
	}
	offer = iguanaOffer(t, g)
	if offer.Chooser != g.Seats[second].ID {
		t.Fatalf("second asked %v, want seat %d", offer.Chooser, second)
	}
	if err := g.ResolveConfirm(offer.ID, offer.Chooser, true); err != nil {
		t.Fatalf("accept: %v", err)
	}
	if g.StartingSeat != second || g.Turn.ActiveSeat != second || g.Turn.Step == game.StepUntap {
		t.Fatalf("starting %d, active %d, step %v; want %d and begun", g.StartingSeat, g.Turn.ActiveSeat, g.Turn.Step, second)
	}
}

// A seat that leaves while it is asked does not wedge the table.
func TestImpatientIguanaDepartedSeatReleasesTheFirstTurn(t *testing.T) {
	g, start := iguanaTable(t, 2)
	offer := iguanaOffer(t, g)
	if err := g.Concede(offer.Chooser); err != nil {
		t.Fatalf("concede: %v", err)
	}
	if g.StartingSeat != start || g.Turn.Step == game.StepUntap {
		t.Fatalf("starting %d, step %v; want %d and begun", g.StartingSeat, g.Turn.Step, start)
	}
}
