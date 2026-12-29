package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_wary_activate_test.go is #8619's
// Config.CounterHoldActivatesLoyalty (counter_wary_activate.go): the
// counter-wary hold of #7978's table (counter_wary_test.go) with a
// planeswalker of the bot's offered its +1.

const walkerPlus = "Test Walker: +1: Draw a card, then discard a card."

func TestCounterHoldUsesTheWalkerFirst(t *testing.T) {
	in := waryTable{openIslands: 3, oppHand: 6, oppBlue: true, seen: 1}.input(t)
	w := protocol.CardView{
		InstanceID: cardID(400), Name: "Test Walker",
		Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Legendary Planeswalker — Test", ManaCost: "{2}{U}{U}",
		KnownByYou: true, Counters: map[string]int{"loyalty": 4},
		ActivatedAbilities: []protocol.ActivatedAbilityView{{
			Index: 0, Ref: "own:0", Label: "+1: Draw a card, then discard a card.",
			Purpose: &protocol.PurposeView{Draws: 1, Discards: 1},
		}},
	}
	in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, w)
	in.View.Battlefield.Count = len(in.View.Battlefield.Cards)
	in.Moves = append(in.Moves, legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: walkerPlus, Source: uuid.MustParse(w.InstanceID),
		Params: mustJSON(t, map[string]any{"source_card_id": w.InstanceID, "ability_index": 0}),
		Cost:   &legal.MoveCost{Loyalty: 1},
	})

	on := heuristic.DefaultConfig()
	on.CounterRiskSpent = false // the held chance is the risk here
	off := on
	off.CounterHoldActivatesLoyalty = false
	d := decide(t, heuristic.NewWithConfig(off), in)
	if got := chose(t, in, d); got != "Pass priority" {
		t.Fatalf("without the switch the heuristic chose %q (%s), want the hold's pass: the test shows nothing", got, d.Reason)
	}
	d = decide(t, heuristic.NewWithConfig(on), in)
	if got := chose(t, in, d); got != walkerPlus {
		t.Errorf("the heuristic chose %q (%s), want the walker's +1 before the hold's pass", got, d.Reason)
	}
	if heuristic.BaselineConfig().CounterHoldActivatesLoyalty {
		t.Error("BaselineConfig must leave CounterHoldActivatesLoyalty off")
	}
}
