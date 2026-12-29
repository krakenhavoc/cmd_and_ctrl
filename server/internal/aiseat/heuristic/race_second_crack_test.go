package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// race_second_crack_test.go pins #10112 (Config.RaceSurvivesSecondCrack):
// a two-turn race at a seat with another opponent left counts that
// opponent's crack-back twice, once before the kill and once after it.

// secondCrackInput is the bot on 12 with two Drakes, an empty seat on 10
// (3 + 3 now and 3 + 3 next) and a third seat with the given creatures.
func secondCrackInput(t *testing.T, third ...protocol.CardView) aiseat.Input {
	t.Helper()
	cards := append([]protocol.CardView{
		creature(cardID(1), 0, "Drake", 3, 3, keywords("flying")),
		creature(cardID(2), 0, "Drake", 3, 3, keywords("flying")),
	}, third...)
	seats := []protocol.PlayerView{newSeat(0, withLife(12)), newSeat(1, withLife(10))}
	if len(third) > 0 {
		seats = append(seats, newSeat(2, withLife(40)))
	}
	v := newView(seats, withBattlefield(cards...), withTurn(23, 0, "declare_attackers"))
	moves := []legal.Move{passMove(0),
		attackMove(t, 0, cardID(1), 1), attackMove(t, 0, cardID(2), 1)}
	if len(third) > 0 {
		moves = append(moves, attackMove(t, 0, cardID(1), 2), attackMove(t, 0, cardID(2), 2))
	}
	return input(0, v, moves...)
}

func noOtherAttacks(c *heuristic.Config) {
	c.AttackOpenSeats, c.AttackTowardKill = false, false
}

// The third seat's Wurm and Ogre crack back for 9 before the kill and 9
// after it: 18 of the bot's 12. One crack-back (9 < 12) took the race.
func TestRaceRefusedWhenTheOtherSeatsSwingTwice(t *testing.T) {
	in := secondCrackInput(t,
		creature(cardID(900), 2, "Wurm", 5, 5),
		creature(cardID(901), 2, "Ogre", 4, 4))
	on := decideWith(t, in, noOtherAttacks)
	if strings.Contains(on.Reason, "two-turn race") {
		t.Fatalf("decided %q (%s); 9 + 9 of the bot's 12 is no race", chose(t, in, on), on.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) {
		noOtherAttacks(c)
		c.RaceSurvivesSecondCrack = false
	})
	if !strings.Contains(off.Reason, "two-turn race") {
		t.Fatalf("switch off: decided %q (%s); want the race on one crack-back", chose(t, in, off), off.Reason)
	}
}

// A third seat with a Bear cracks back for 2 twice: 4 of 12, so the race
// is still taken.
func TestRaceKeptWhenTheSecondCrackIsSmall(t *testing.T) {
	in := secondCrackInput(t, creature(cardID(900), 2, "Bear", 2, 2))
	d := decideWith(t, in, noOtherAttacks)
	if got := chose(t, in, d); !strings.Contains(d.Reason, "two-turn race") || !strings.Contains(got, "Seat1") {
		t.Fatalf("decided %q (%s); 2 + 2 of 12 still races", got, d.Reason)
	}
}

// Against the last opponent there is no second crack-back.
func TestRaceAtTheLastOpponentUnchanged(t *testing.T) {
	in := secondCrackInput(t)
	d := decideWith(t, in, noOtherAttacks)
	if !strings.Contains(d.Reason, "two-turn race") {
		t.Fatalf("decided %q (%s); the last opponent's race is unchanged", chose(t, in, d), d.Reason)
	}
}
