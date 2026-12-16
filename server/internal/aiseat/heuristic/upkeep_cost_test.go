package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// upkeep_cost_test.go pins Config.PriceOwnUpkeep (#6635,
// judged-6a5b4daa-711-s1): Mystic Remora's cumulative upkeep on four age
// counters, four lands untapped and a hand of castable spells.

func remoraUpkeep(t *testing.T, untapped, age int, hand ...protocol.CardView) aiseat.Input {
	t.Helper()
	const choiceID = "choice-remora"
	remora := protocol.CardView{InstanceID: cardID(40), Name: "Mystic Remora", Owner: seatID(0).String(),
		Controller: seatID(0).String(), TypeLine: "Enchantment", ManaCost: "{U}", KnownByYou: true,
		Counters: map[string]int{"age": age},
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Label: "Cumulative upkeep {1}"},
			{Kind: "triggered", Label: "Draw unless caster pays {4}", Purpose: &protocol.PurposeView{Draws: 1}}}}
	bf := []protocol.CardView{remora}
	for i := 0; i < untapped; i++ {
		bf = append(bf, land(cardID(100+i), 0))
	}
	cost := ""
	for i := 0; i < age; i++ {
		cost += "{1}"
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1), newSeat(2), newSeat(3)},
		withTurn(18, 0, "upkeep"), withBattlefield(bf...),
		withChoice(protocol.PendingChoiceView{
			ID: choiceID, Kind: "pay_unless", Chooser: seatID(0).String(),
			Source: cardID(40), Reason: "Mystic Remora — cumulative upkeep {1}", PayCost: cost,
		}))
	yes, no := true, false
	return input(0, v,
		choiceMove(t, 0, choiceID, "pay", map[string]any{"apply": yes}),
		choiceMove(t, 0, choiceID, "decline", map[string]any{"apply": no}))
}

func upkeepFourDrop(id string) protocol.CardView {
	c := creature(id, 0, "Hill Giant", 4, 4)
	c.ManaCost = "{2}{R}{R}"
	return c
}

func TestCumulativeUpkeepIsDeclinedWhenItTakesTheTurn(t *testing.T) {
	in := remoraUpkeep(t, 4, 4, upkeepFourDrop(cardID(1)), spell(cardID(2), 0, "Incinerate", "{1}{R}"))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "decline" {
		t.Errorf("chose %q (%s), want the mana kept for the turn's casts", got, decide(t, heuristic.New(), in).Reason)
	}
	off := heuristic.DefaultConfig()
	off.PriceOwnUpkeep = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "pay" {
		t.Errorf("PriceOwnUpkeep off chose %q, want the old answer", got)
	}
}

func TestCumulativeUpkeepIsPaidWithSpareMana(t *testing.T) {
	in := remoraUpkeep(t, 6, 1, upkeepFourDrop(cardID(1)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "pay" {
		t.Errorf("chose %q, want it paid: the four-drop still fits", got)
	}
}
