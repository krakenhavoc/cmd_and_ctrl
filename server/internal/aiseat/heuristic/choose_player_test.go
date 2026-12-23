package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// choose_player_test.go is #3615's answer to "choose a player / an
// opponent" by what the card does to the seat chosen (choose_player.go).
// The enumerator lists the seat with the most life first, so each test
// puts the leader second and checks that the answer moves with
// Config.PricePlayerChoices.

const choosePlayerChoiceID = "00000000-0000-4000-8000-0000000c3615"

// choosePlayerView: seat 1 has the most life and nothing on the board,
// seat 2 leads with three creatures, seat 3 is in between with a Bear.
func choosePlayerView(purpose string, self bool) protocol.GameView {
	opts := []protocol.PickOptionView{
		{Label: "seat 1", Player: seatID(1).String()},
		{Label: "seat 2", Player: seatID(2).String()},
		{Label: "seat 3", Player: seatID(3).String()},
	}
	if self {
		opts = append(opts, protocol.PickOptionView{Label: "seat 0", Player: seatID(0).String()})
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(40)), newSeat(2, withLife(30)), newSeat(3, withLife(35))},
		withBattlefield(
			creature(cardID(1), 2, "Dragon", 5, 5),
			creature(cardID(2), 2, "Ogre", 4, 4),
			creature(cardID(3), 2, "Troll", 3, 3),
			creature(cardID(4), 3, "Bear", 2, 2),
		),
		withChoice(protocol.PendingChoiceView{
			ID: choosePlayerChoiceID, Kind: "option_pick",
			Chooser: seatID(0).String(), FromPlayer: seatID(0).String(), Count: 1,
			Reason: "choose an opponent", PickOptions: opts, ControlPurpose: purpose,
		}))
	return v
}

func choosePlayerMoves(t *testing.T, v protocol.GameView) []legal.Move {
	var moves []legal.Move
	for i, o := range v.PendingChoices[0].PickOptions {
		moves = append(moves, choiceMove(t, 0, choosePlayerChoiceID, "choose "+o.Label, map[string]any{"option_index": i}))
	}
	return moves
}

func withoutPlayerChoices() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PricePlayerChoices = false
	return heuristic.NewWithConfig(cfg)
}

func TestAChosenPlayerIsPickedByWhatTheCardDoesToThem(t *testing.T) {
	for _, tc := range []struct {
		name, purpose string
		self          bool
		want, off     string
	}{
		// Myrkul's Edict: the leader sacrifices.
		{"harm", "harm", false, "choose seat 2", "choose seat 1"},
		// Wishclaw Talisman: the seat with nothing gets it.
		{"benefit", "benefit", false, "choose seat 1", "choose seat 1"},
		// Stadium Vendors: the mana is ours.
		{"benefit, ourselves offered", "benefit", true, "choose seat 0", "choose seat 1"},
		// A harm never lands on us, even listed first among equals.
		{"harm, ourselves offered", "harm", true, "choose seat 2", "choose seat 1"},
		// No purpose (who separates the piles): as before.
		{"no purpose", "", false, "choose seat 1", "choose seat 1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := choosePlayerView(tc.purpose, tc.self)
			in := input(0, v, choosePlayerMoves(t, v)...)
			if got := chose(t, in, decide(t, heuristic.New(), in)); got != tc.want {
				t.Errorf("chose %q, want %q", got, tc.want)
			}
			if got := chose(t, in, decide(t, withoutPlayerChoices(), in)); got != tc.off {
				t.Errorf("PricePlayerChoices off chose %q, want the old answer %q", got, tc.off)
			}
		})
	}
}

// The benefit goes to the weakest seat even when it is not listed
// first: seat 1 (no board) listed last.
func TestABenefitGoesToTheWeakestWhereverItIsListed(t *testing.T) {
	v := choosePlayerView("benefit", false)
	opts := v.PendingChoices[0].PickOptions
	v.PendingChoices[0].PickOptions = []protocol.PickOptionView{opts[1], opts[2], opts[0]}
	in := input(0, v, choosePlayerMoves(t, v)...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "choose seat 1" {
		t.Errorf("chose %q, want seat 1, the opponent with no board", got)
	}
}

// TestSawhornNemesisNeverNamesItself is #7471 (data50: the pin named
// itself in 2 of 7 Sawhorn Nemesis prompts). The as-enters prompt lists
// the seats by life, so the bot, leading at 40, is the first option. It
// now declares harm, and the bot names the opponent closest to winning
// (seat 2, three creatures), not itself. With PricePlayerChoices off
// (the arena's heuristic-noplayerchoices) it takes the first seat again.
func TestSawhornNemesisNeverNamesItself(t *testing.T) {
	opts := []protocol.PickOptionView{
		{Label: "seat 0", Player: seatID(0).String()},
		{Label: "seat 3", Player: seatID(3).String()},
		{Label: "seat 1", Player: seatID(1).String()},
		{Label: "seat 2", Player: seatID(2).String()},
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(40)), newSeat(1, withLife(30)), newSeat(2, withLife(28)), newSeat(3, withLife(35))},
		withBattlefield(
			creature(cardID(1), 2, "Dragon", 5, 5),
			creature(cardID(2), 2, "Ogre", 4, 4),
			creature(cardID(3), 2, "Troll", 3, 3),
			creature(cardID(4), 3, "Bear", 2, 2),
			creature(cardID(5), 0, "Sawhorn Nemesis", 2, 4),
		),
		withChoice(protocol.PendingChoiceView{
			ID: choosePlayerChoiceID, Kind: "option_pick",
			Chooser: seatID(0).String(), FromPlayer: seatID(0).String(), Count: 1, Source: cardID(5),
			Reason: "Sawhorn Nemesis — choose a player", PickOptions: opts, ControlPurpose: "harm",
		}))
	in := input(0, v, choosePlayerMoves(t, v)...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "choose seat 2" {
		t.Errorf("the heuristic chose %q, want seat 2, the opponent closest to winning", got)
	}
	if got := chose(t, in, decide(t, withoutPlayerChoices(), in)); got != "choose seat 0" {
		t.Errorf("with PricePlayerChoices off the heuristic chose %q; the test no longer shows the difference", got)
	}
}
