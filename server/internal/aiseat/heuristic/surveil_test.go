package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// surveil_test.go pins #3615's surveil (surveil.go). Arena game, seed
// 1001, table C, turn 11: orzhov-aristocrats surveilled a Swamp with six
// lands' worth of mana out and six cards in hand, and kept it on top
// ("unrecognised choice", the first answer).
func TestSurveilBinsALateLand(t *testing.T) {
	const choiceID = "choice-surveil"
	swamp := manaLand(cardID(10), 0, "Swamp", "Basic Land — Swamp", "{B}")
	var bf []protocol.CardView
	for i := 0; i < 8; i++ {
		bf = append(bf, land(cardID(100+i), 0))
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(bf...), withTurn(11, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: choiceID, Kind: "surveil", Chooser: seatID(0).String(), Count: 1,
			Reason: "Surveil 1", Options: []protocol.CardView{swamp},
		}))
	in := input(0, v)
	in.Moves = append(in.Moves,
		choiceMove(t, 0, choiceID, "keep all on top", map[string]any{"top_order": []string{cardID(10)}, "graveyard": []string{}}),
		choiceMove(t, 0, choiceID, "all to graveyard", map[string]any{"top_order": []string{}, "graveyard": []string{cardID(10)}}))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "all to graveyard" {
		t.Errorf("chose %q, want the late land binned", got)
	}
	off := heuristic.DefaultConfig()
	off.PriceSurveil = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "keep all on top" {
		t.Errorf("PriceSurveil off chose %q, want the old first answer", got)
	}
}

// Early, a land is the card the bot wants: it stays on top.
func TestSurveilKeepsAnEarlyLand(t *testing.T) {
	const choiceID = "choice-surveil-early"
	basilica := manaLand(cardID(10), 0, "Orzhov Basilica", "Land", "{W|B}")
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(land(cardID(100), 0), land(cardID(101), 0)), withTurn(3, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: choiceID, Kind: "surveil", Chooser: seatID(0).String(), Count: 1,
			Reason: "Surveil 1", Options: []protocol.CardView{basilica},
		}))
	in := input(0, v)
	in.Moves = append(in.Moves,
		choiceMove(t, 0, choiceID, "all to graveyard", map[string]any{"top_order": []string{}, "graveyard": []string{cardID(10)}}),
		choiceMove(t, 0, choiceID, "keep all on top", map[string]any{"top_order": []string{cardID(10)}, "graveyard": []string{}}))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "keep all on top" {
		t.Errorf("chose %q, want the early land kept", got)
	}
}
