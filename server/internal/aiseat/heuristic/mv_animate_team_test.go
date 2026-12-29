package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// mv_animate_team_test.go pins data158's Config.ManaValueAnimateTeamAsOwn
// (#10039): at Two-Headed Giant, Karn, the Great Creator's +1 at the
// teammate's artifact is priced as one at the bot's own.

func noMVAnimateTeam(c *heuristic.Config) { c.ManaValueAnimateTeamAsOwn = false }

// artifactOf is an artifact that seat controls.
func artifactOf(seat int, id, name, cost string) protocol.CardView {
	c := artifactCard(id, name, cost)
	c.Owner, c.Controller = seatID(seat).String(), seatID(seat).String()
	return c
}

// karnTeamInput is karnInput at a Two-Headed Giant table: the bot is
// seat 0, its teammate seat 1, the other team seats 2 and 3.
func karnTeamInput(t *testing.T, seats []protocol.PlayerView, picks ...protocol.CardView) aiseat.Input {
	k := karn(cardID(1))
	board := append([]protocol.CardView{k}, picks...)
	v := newView(seats, withBattlefield(board...), withTurn(35, 0, "precombat_main"))
	v.Turn.PriorityHolder = 0
	moves := []legal.Move{passMove(0), karnMove(t, k.InstanceID, nil)}
	for i := range picks {
		moves = append(moves, karnMove(t, k.InstanceID, &picks[i]))
	}
	return input(0, v, moves...)
}

func teammateClue(id string) protocol.CardView {
	c := artifactOf(1, id, "Clue", "")
	c.TypeLine, c.IsToken = "Token Artifact — Clue", true
	return c
}

// Seed 15821207, turn 7: the +1 went at the teammate's Clue (+1.10) over
// no pick (+0.70), and the Clue died as a 0/0.
func TestKarnPlusOneSparesTheTeammatesClue(t *testing.T) {
	in := karnTeamInput(t, teamSeats(27, 10), teammateClue(cardID(2)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Karn, the Great Creator: "+karnPlusOne {
		t.Errorf("the heuristic chose %q, want the +1 with no target", got)
	}
	if got := chose(t, in, decide(t, withConfig(noMVAnimateTeam), in)); got != "Karn, the Great Creator: "+karnPlusOne+" targeting Clue" {
		t.Errorf("with the switch off the heuristic chose %q, want the old pick, the teammate's Clue", got)
	}
}

// Seed 15820902, turn 9: the teammate's tapped Darkmoss Bridge, an
// artifact land of mana value 0.
func TestKarnPlusOneSparesTheTeammatesTappedArtifactLand(t *testing.T) {
	bridge := artifactOf(1, cardID(2), "Darkmoss Bridge", "")
	bridge.TypeLine, bridge.Tapped = "Artifact Land", true
	in := karnTeamInput(t, teamSeats(10, 8), bridge)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Karn, the Great Creator: "+karnPlusOne {
		t.Errorf("the heuristic chose %q, want the +1 with no target", got)
	}
}

// A teammate's tapped Sol Ring is priced as the bot's own tapped one
// (#8037): a body it can't use, below no pick.
func TestKarnPlusOneSkipsTheTeammatesTappedSolRing(t *testing.T) {
	ring := artifactOf(1, cardID(2), "Sol Ring", "{1}")
	ring.Tapped = true
	in := karnTeamInput(t, teamSeats(30, 30), ring)
	none := rankValue(t, heuristic.New(), in, "Karn, the Great Creator: "+karnPlusOne)
	on := rankValue(t, heuristic.New(), in, "Karn, the Great Creator: "+karnPlusOne+" targeting Sol Ring")
	if on >= none {
		t.Errorf("the teammate's tapped Sol Ring: %.2f, no pick %.2f; want below no pick", on, none)
	}
}

// Guard: the other team's mana value 0 artifact is still the kill, beside
// the teammate's.
func TestKarnPlusOneStillKillsTheOtherTeamsZeroBesideTheTeammates(t *testing.T) {
	in := karnTeamInput(t, teamSeats(30, 30), teammateClue(cardID(2)),
		artifactOf(2, cardID(3), "Everflowing Chalice", "{0}"))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Karn, the Great Creator: "+karnPlusOne+" targeting Everflowing Chalice" {
		t.Errorf("the heuristic chose %q, want the +1 at the other team's Everflowing Chalice", got)
	}
}

// Guard: at a free-for-all table seat 1 is an opponent, and its Clue is
// still the kill.
func TestKarnPlusOneStillKillsAFreeForAllOpponentsClue(t *testing.T) {
	in := karnInput(t, teammateClue(cardID(2)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Karn, the Great Creator: "+karnPlusOne+" targeting Clue" {
		t.Errorf("the heuristic chose %q, want the +1 at the opponent's Clue", got)
	}
}
