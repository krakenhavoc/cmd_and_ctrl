package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// untap_pick_test.go pins #3615's free untap pick (untap_pick.go).
//
// Arena game, seed 1000, table A, turn 8: Peregrine Drake entered with
// five of the bot's lands tapped, and the bot answered "choose nothing",
// the enumerator's first answer.
func TestPeregrineDrakeUntapsTheBotsOwnLands(t *testing.T) {
	const choiceID = "choice-drake"
	tapped := func(id string, controller int, name string) protocol.CardView {
		c := manaLand(id, controller, name, "Basic Land — "+name, "{U}")
		c.Tapped = true
		return c
	}
	mine := []protocol.CardView{
		tapped(cardID(10), 0, "Island"), tapped(cardID(11), 0, "Island"), tapped(cardID(12), 0, "Island"),
	}
	theirs := tapped(cardID(20), 1, "Swamp")
	options := append(append([]protocol.CardView(nil), theirs), mine...)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(options...), withTurn(1, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: choiceID, Kind: "choose_cards", Chooser: seatID(0).String(),
			Reason: "Peregrine Drake — untap up to five lands", Options: options,
			ChooseMax: 5, ChooseDestination: "untap",
		}))
	in := input(0, v)
	answer := func(label string, ids ...string) {
		in.Moves = append(in.Moves, choiceMove(t, 0, choiceID, label, map[string]any{"card_ids": ids}))
	}
	answer("choose nothing")
	answer("choose the Swamp", cardID(20))
	answer("choose all four", cardID(20), cardID(10), cardID(11), cardID(12))
	answer("choose our three Islands", cardID(10), cardID(11), cardID(12))
	answer("choose one Island", cardID(10))

	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "choose our three Islands" {
		t.Errorf("chose %q, want every land of our own and none of theirs", got)
	}
	off := heuristic.DefaultConfig()
	off.PriceUntapPicks = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "choose nothing" {
		t.Errorf("PriceUntapPicks off chose %q, want the old first answer", got)
	}
}
