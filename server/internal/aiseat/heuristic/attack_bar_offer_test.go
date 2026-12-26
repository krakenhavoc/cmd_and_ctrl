package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_bar_offer_test.go is #8331's Config.DeclineHeadsUpAttackBars
// (attack_bar_offer.go).

const cityHallQuestion = "City Hall — create two tapped Treasure tokens? (you then can't attack the planar controller during your next turn)"

// cityHallBoard is seat 0 asked City Hall's offer on seat 1's turn, seat 1
// the planar controller, with the seats given (seat 0 first) and seat 0's
// board.
func cityHallBoard(t *testing.T, seats []protocol.PlayerView, board ...protocol.CardView) ([]legal.Move, protocol.GameView) {
	t.Helper()
	const id = "city-hall"
	v := newView(seats, withTurn(8, 1, "precombat_main"), withBattlefield(board...),
		withChoice(protocol.PendingChoiceView{
			ID: id, Kind: "confirm", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(), Count: 1,
			Reason: cityHallQuestion, AcceptLabel: "Yes", DeclineLabel: "No",
		}))
	v.Planechase = &protocol.PlanechaseView{PlanarController: seatID(1).String(), DeckCount: 40, DieCost: "{1}"}
	yes := choiceMove(t, 0, id, "Yes", map[string]any{"apply": true})
	no := choiceMove(t, 0, id, "No", map[string]any{"apply": false})
	return []legal.Move{yes, no}, v
}

// Seed 1390104, turn 8: heuristic0 (27 life) heads-up with heuristic1, the
// planar controller, took the Treasures and could not attack next turn.
func TestCityHallDeclinedHeadsUp(t *testing.T) {
	bear := creature(cardID(20), 0, "Bear", 2, 2)
	bear.Tapped = true
	moves, v := cityHallBoard(t, []protocol.PlayerView{newSeat(0), newSeat(1)}, append(lands(3), bear)...)
	in := input(0, v, moves...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "No" {
		t.Fatalf("heads-up with an attacker chose %q, want the Treasures declined", got)
	}
	off := heuristic.DefaultConfig()
	off.DeclineHeadsUpAttackBars = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "Yes" {
		t.Fatalf("DeclineHeadsUpAttackBars off chose %q, want the old yes", got)
	}
}

// With another opponent left, or with nothing to attack with, the
// Treasures are still taken.
func TestCityHallStillTakenWithAnotherOpponentOrNoAttacker(t *testing.T) {
	bear := creature(cardID(20), 0, "Bear", 2, 2)
	wall := creature(cardID(21), 0, "Wall", 0, 4)
	for _, tc := range []struct {
		name  string
		seats []protocol.PlayerView
		board []protocol.CardView
	}{
		{"three players left", []protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2)}, append(lands(3), bear)},
		{"heads-up (a third seat eliminated) with no creature", []protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2, withEliminated())}, lands(3)},
		{"heads-up with only a 0-power creature", []protocol.PlayerView{newSeat(0), newSeat(1)}, append(lands(3), wall)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			moves, v := cityHallBoard(t, tc.seats, tc.board...)
			in := input(0, v, moves...)
			if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Yes" {
				t.Fatalf("chose %q, want the Treasures taken", got)
			}
		})
	}
}
