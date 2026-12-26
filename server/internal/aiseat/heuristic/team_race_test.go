package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// team_race_test.go pins Config.TeamRace (#8521, team_race.go): the
// two-turn race and the attrition horizon count the bot's team.

func teamRacePolicy(on bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.HoldInstantRemoval = false
	c.TeamAware = true
	c.TeamCoordination = true
	c.TeamRace = on
	return heuristic.NewWithConfig(c)
}

// teamRaceBoard: the other team is on 8 behind one untapped 3/3 (seat 2's).
// The teammate has declared a 3/3 at seat 2, and the bot has a 3/3 that
// can join.
func teamRaceBoard(t *testing.T, mateIsBot bool) aiseat.Input {
	mine := creature(cardID(1), 0, "Hill Giant", 3, 3)
	mates := creature(cardID(2), 1, "Hill Giant", 3, 3, tapped(), func(c *protocol.CardView) { c.AttackingTarget = seatID(2).String() })
	wall := creature(cardID(3), 2, "Hill Giant", 3, 3)
	seats := teamSeats(30, 8, func(s []protocol.PlayerView) { s[1].IsBot = mateIsBot })
	v := newView(seats, withBattlefield(mine, mates, wall), withTurn(9, 0, "declare_attackers"))
	return input(0, v, passMove(0), attackMove(t, 0, mine.InstanceID, 2), attackMove(t, 0, mine.InstanceID, 3))
}

// CR 805.10b, 810.9 and 805.10d: the teammate's declared 3/3 and the
// bot's are one attack at one life, and the other team's single 3/3 can
// block one of them. Unblocked, 6 now and, with the teammate a bot that
// attacks again, 3 more next turn past the 3/3 is 9, at least their 8:
// the bot joins the race. Alone its 3/3 only trades with theirs.
func TestTheRaceCountsTheTeammatesAttack(t *testing.T) {
	in := teamRaceBoard(t, true)
	d := decide(t, teamRacePolicy(true), in)
	if got := chose(t, in, d); !strings.HasPrefix(got, "Attack") || !strings.Contains(d.Reason, "race") {
		t.Errorf("chose %q (%s), want the team's two-turn race", got, d.Reason)
	}
	off := decide(t, teamRacePolicy(false), in)
	if strings.Contains(off.Reason, "two-turn race") {
		t.Errorf("switch off chose %q (%s), want no race; the test no longer shows the difference", chose(t, in, off), off.Reason)
	}
}

// The same board with a person as the teammate. Their declared 3/3 is
// counted now, but they may hold it back next turn, so it is not banked
// for NEXT, and 6 now + 0 next is no race at their 8.
func TestTheRaceDoesNotBankAPersonsNextAttack(t *testing.T) {
	in := teamRaceBoard(t, false)
	d := decide(t, teamRacePolicy(true), in)
	if strings.Contains(d.Reason, "two-turn race") {
		t.Errorf("chose %q (%s), want no race that banks a person's next attack", chose(t, in, d), d.Reason)
	}
}

// CR 805.10d: the defending team blocks together on the next turn too.
// The bot's 4/4 flier against the other team on 8: 4 now and 4 next is a
// race against seat 2's ground 2/2 alone, but seat 3's untapped flier
// blocks it next turn, so it is not a two-turn race.
func TestTheRaceMeetsBothDefendersNextTurn(t *testing.T) {
	drake := creature(cardID(1), 0, "Air Elemental", 4, 4, keywords("flying"))
	bear := creature(cardID(2), 2, "Grizzly Bears", 2, 2)
	hawk := creature(cardID(3), 3, "Wind Drake", 2, 2, keywords("flying"), tapped())
	v := newView(teamSeats(30, 8), withBattlefield(drake, bear, hawk), withTurn(9, 0, "declare_attackers"))
	in := input(0, v, passMove(0), attackMove(t, 0, drake.InstanceID, 2))
	d := decide(t, teamRacePolicy(true), in)
	if strings.Contains(d.Reason, "two-turn race") {
		t.Errorf("chose %q (%s), want no race through seat 3's flier", chose(t, in, d), d.Reason)
	}
	off := decide(t, teamRacePolicy(false), in)
	if !strings.Contains(off.Reason, "two-turn race") {
		t.Errorf("switch off chose %q (%s), want the free-for-all race; the test no longer shows the difference", chose(t, in, off), off.Reason)
	}
}

// Without a teammate TeamRace changes nothing: the same free-for-all
// board decides the same with the switch on and off.
func TestTeamRaceIsInertWithoutTeams(t *testing.T) {
	drake := creature(cardID(1), 0, "Air Elemental", 4, 4, keywords("flying"))
	bear := creature(cardID(2), 1, "Grizzly Bears", 2, 2)
	seats := []protocol.PlayerView{newSeat(0), newSeat(1)}
	seats[0].Life, seats[1].Life = 20, 8
	v := newView(seats, withBattlefield(drake, bear), withTurn(9, 0, "declare_attackers"))
	in := input(0, v, passMove(0), attackMove(t, 0, drake.InstanceID, 1))
	on, off := decide(t, teamRacePolicy(true), in), decide(t, teamRacePolicy(false), in)
	if on.Index != off.Index || on.Reason != off.Reason {
		t.Errorf("on %d (%s), off %d (%s): want the same", on.Index, on.Reason, off.Index, off.Reason)
	}
}
