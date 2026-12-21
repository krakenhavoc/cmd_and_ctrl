package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// row_sacrifice_payoff_test.go is Config.PriceRowSacrificePayoffs
// (row_sacrifice_payoff.go, #7081): Grist, the Hunger Tide's −2 was
// priced −0.30 beside its +1 and taken in 0 of 251 windows in #3615's
// precons4 sweep, and its "you may sacrifice" prompt was declined.

const (
	gristPlus  = "Grist, the Hunger Tide: +1: Create a 1/1 black and green Insect creature token, then mill a card. If an Insect card was milled this way, put a loyalty counter on Grist and repeat this process."
	gristMinus = "Grist, the Hunger Tide: −2: You may sacrifice a creature. When you do, destroy target creature or planeswalker."
)

// gristTable is seat 0 in its own first main phase with Grist (loyalty
// 4) beside the bot's own `mine` and the opponents' `opposing`.
func gristTable(t *testing.T, mine []protocol.CardView, opposing ...protocol.CardView) aiseat.Input {
	t.Helper()
	grist := protocol.CardView{
		InstanceID: cardID(1), Name: "Grist, the Hunger Tide",
		Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Legendary Planeswalker — Grist", ManaCost: "{1}{B}{G}",
		KnownByYou: true, Counters: map[string]int{"loyalty": 4},
		ActivatedAbilities: []protocol.ActivatedAbilityView{
			{Index: 0, Ref: "own:0", Label: gristPlus[len("Grist, the Hunger Tide: "):]},
			{Index: 1, Ref: "own:1", Label: gristMinus[len("Grist, the Hunger Tide: "):],
				Purpose: &protocol.PurposeView{SacrificePayoff: &protocol.SacrificePayoffView{DestroysCreatureOrPlaneswalker: true}}},
		},
	}
	board := append([]protocol.CardView{grist}, mine...)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHandCount(3)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append(board, opposing...)...), withTurn(9, 0, "precombat_main"),
	)
	v.Turn.PriorityHolder = 0
	row := func(i int, label string, loyalty int) legal.Move {
		return legal.Move{
			Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
			Label: label, Source: uuid.MustParse(grist.InstanceID),
			Params: mustJSON(t, map[string]any{"source_card_id": grist.InstanceID, "ability_index": i}),
			Cost:   &legal.MoveCost{Loyalty: loyalty},
		}
	}
	return input(0, v, passMove(0), row(0, gristPlus, 1), row(1, gristMinus, -2))
}

func insect(id string) protocol.CardView {
	c := creature(id, 0, "Insect Token", 1, 1)
	c.IsToken = true
	return c
}

// An Insect to sacrifice and a big opposing creature: the −2 trades the
// token for it.
func TestGristSacrificesAnInsectToDestroy(t *testing.T) {
	in := gristTable(t, []protocol.CardView{insect(cardID(2))},
		creature(cardID(11), 1, "Ghalta, Primal Hunger", 12, 12),
	)
	off := heuristic.DefaultConfig()
	off.PriceRowSacrificePayoffs = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got == gristMinus {
		t.Fatalf("without the switch the heuristic chose the −2: the test shows nothing")
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != gristMinus {
		t.Errorf("the heuristic chose %q, want the −2 trading an Insect for Ghalta", got)
	}
}

// No creature of the bot's own: nothing to sacrifice, so the −2 does
// nothing.
func TestGristMinusIdleWithNothingToSacrifice(t *testing.T) {
	in := gristTable(t, nil, creature(cardID(11), 1, "Ghalta, Primal Hunger", 12, 12))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == gristMinus {
		t.Errorf("the heuristic chose the −2 with no creature to sacrifice")
	}
}

// Nothing opposing to destroy: the +1 is the play.
func TestGristMinusIdleWithNothingToDestroy(t *testing.T) {
	in := gristTable(t, []protocol.CardView{insect(cardID(2))})
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == gristMinus {
		t.Errorf("the heuristic chose the −2 with nothing to destroy")
	}
}

// An indestructible creature is no kill.
func TestGristMinusIgnoresIndestructible(t *testing.T) {
	big := creature(cardID(11), 1, "Darksteel Colossus", 11, 11)
	big.Abilities = []string{"Indestructible"}
	in := gristTable(t, []protocol.CardView{insect(cardID(2))}, big)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == gristMinus {
		t.Errorf("the heuristic chose the −2 at an indestructible creature")
	}
}

// gristPrompt is the −2's "you may sacrifice a creature" prompt as it
// resolves, over the bot's creatures.
func gristPrompt(t *testing.T, mine []protocol.CardView, opposing ...protocol.CardView) aiseat.Input {
	t.Helper()
	in := gristTable(t, mine, opposing...)
	var grist protocol.CardView
	for _, c := range in.View.Battlefield.Cards {
		if c.InstanceID == cardID(1) {
			grist = c
		}
	}
	return sacrificePrompt(t, in.View, grist, mine...)
}

// In the first arena run of this change (the dsc precon table, seeds
// 113000–113015) the −2 was taken and its prompt then scored
// "unrecognised choice", so "choose nothing" won.
func TestGristPromptSacrificesTheInsect(t *testing.T) {
	commander := creature(cardID(3), 0, "Winter, Cynical Opportunist", 2, 5)
	in := gristPrompt(t, []protocol.CardView{insect(cardID(2)), commander},
		creature(cardID(11), 1, "Ghalta, Primal Hunger", 12, 12),
	)
	off := heuristic.DefaultConfig()
	off.PriceRowSacrificePayoffs = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "choose nothing" {
		t.Fatalf("without the switch the heuristic chose %q: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "choose Insect Token" {
		t.Errorf("the heuristic chose %q, want the Insect sacrificed for Ghalta", got)
	}
}

// With nothing to destroy the prompt keeps the creature.
func TestGristPromptKeepsItsCreatureWithNothingToDestroy(t *testing.T) {
	in := gristPrompt(t, []protocol.CardView{insect(cardID(2))})
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "choose nothing" {
		t.Errorf("the heuristic chose %q with nothing to destroy, want nothing sacrificed", got)
	}
}
