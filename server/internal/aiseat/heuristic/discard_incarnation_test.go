package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// incarnationDiscardInput is a "discard a card" choice from Brawn, a Forest
// and Lightning Strike, on incarnationBoard with the opponent at 40, so no
// keyword makes a kill (#8057's IncarnationDiscardKill stays out of it).
// graveyard goes into the bot's graveyard.
func incarnationDiscardInput(t *testing.T, graveyard ...protocol.CardView) aiseat.Input {
	t.Helper()
	const choiceID = "choice-discard"
	all, _ := incarnationBoard()
	bf := all[1:]
	hand := []protocol.CardView{brawnCard(cardID(30)), planForest(cardID(1)), strike(cardID(31))}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...), withGraveyard(graveyard...)), newSeat(1, withLife(40))},
		withTurn(8, 0, "precombat_main"), withBattlefield(bf...),
		withChoice(protocol.PendingChoiceView{
			ID: choiceID, Kind: "discard_from_hand", Chooser: seatID(0).String(),
			FromPlayer: seatID(0).String(), Reason: "Discard a card", Options: hand,
			ChooseMin: 1, ChooseMax: 1, Count: 1,
		}))
	in := input(0, v)
	for i := range hand {
		in.Moves = append(in.Moves, choiceMove(t, 0, choiceID, "discard "+hand[i].Name,
			map[string]any{"card_ids": []string{hand[i].InstanceID}}))
	}
	return in
}

// TestDiscardSeesIncarnation is #7242's Config.DiscardSeesIncarnation:
// with a Forest out, Brawn in the graveyard gives the team trample, so it
// is the card to discard, not the Forest or the burn spell, though it
// makes no kill. With the switch off the bot keeps the 3/3.
func TestDiscardSeesIncarnation(t *testing.T) {
	in := incarnationDiscardInput(t)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "discard Brawn" {
		t.Errorf("chose %q, want Brawn, which works from the graveyard", got)
	}
	off := heuristic.DefaultConfig()
	off.DiscardSeesIncarnation = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got == "discard Brawn" {
		t.Errorf("with the switch off it threw Brawn too: the test shows nothing")
	}
}

// A second Brawn adds nothing from the graveyard, so it is priced as a
// card again.
func TestDiscardSeesIncarnationNotASecondCopy(t *testing.T) {
	in := incarnationDiscardInput(t, brawnCard(cardID(40)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == "discard Brawn" {
		t.Errorf("threw a second Brawn")
	}
}
