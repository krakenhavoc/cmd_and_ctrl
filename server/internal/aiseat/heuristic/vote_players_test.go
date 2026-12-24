package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// vote_players_test.go — #7774: a Mob Verdict ballot (a secret vote over
// players whose hints rate every opponent of the caster alike) goes to
// the opponent closest to winning, not to the first seat offered.

// mobVerdictBallot is seat 0's ballot at a four-seat table where seat 2
// holds the biggest board, and seat 1 the smallest. Options name every
// other player, in seat order, with Mob Verdict's hints.
func mobVerdictBallot(t *testing.T, caster int) aiseat.Input {
	t.Helper()
	const choiceID = "choice-mob-verdict"
	var options []protocol.PickOptionView
	var labels []string
	var forController, forOpponents, offered []int
	for s := 1; s < 4; s++ {
		label := seatID(s).String()
		options = append(options, protocol.PickOptionView{Label: label, Player: seatID(s).String()})
		labels = append(labels, label)
		offered = append(offered, s-1)
		c, o := 0, 0
		if s != caster {
			c, o = 2, 1
		}
		forController = append(forController, c)
		forOpponents = append(forOpponents, o)
	}
	vote := protocol.CouncilVoteView{
		Options: labels, Tally: make([]int, len(labels)), Offered: offered, Secret: true,
		ForController: forController, ForOpponents: forOpponents,
	}
	vote.Controller = seatID(caster).String()
	vote.Voter = seatID(0).String()
	board := []protocol.CardView{
		creature("c-small", 1, "Grizzly Bears", 2, 2),
		creature("c-mid", 3, "Hill Giant", 3, 3),
		creature("c-big1", 2, "Craw Wurm", 6, 4),
		creature("c-big2", 2, "Colossal Dreadmaw", 6, 6),
		creature("c-big3", 2, "Ancient Brontodon", 9, 9),
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(board...),
		withChoice(protocol.PendingChoiceView{
			ID:          choiceID,
			Kind:        "option_pick",
			Chooser:     seatID(0).String(),
			Reason:      "Mob Verdict — secretly vote for another player",
			PickOptions: options,
			CouncilVote: &vote,
		}))
	var moves []legal.Move
	for i, o := range options {
		moves = append(moves, choiceMove(t, 0, choiceID, o.Label, map[string]any{"option_index": i}))
	}
	return input(0, v, moves...)
}

// The caster's bot votes its damage onto the leader's board.
func TestMobVerdictCasterVotesForTheLeader(t *testing.T) {
	in := mobVerdictBallot(t, 0)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != seatID(2).String() {
		t.Errorf("the caster's bot voted for %q, want the leader %q", got, seatID(2).String())
	}
	off := heuristic.DefaultConfig()
	off.VotePlayersByThreat = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != seatID(1).String() {
		t.Errorf("without the switch the caster's bot voted for %q, want the first seat %q (the old answer)", got, seatID(1).String())
	}
}

// An opponent of the caster votes for the leader too, and never for the
// caster even when the caster leads: a vote for the caster only draws it
// a card.
func TestMobVerdictOpponentVotesForTheLeaderNotTheCaster(t *testing.T) {
	in := mobVerdictBallot(t, 3)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != seatID(2).String() {
		t.Errorf("an opponent's bot voted for %q, want the leader %q", got, seatID(2).String())
	}
	in = mobVerdictBallot(t, 2)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == seatID(2).String() {
		t.Errorf("an opponent's bot voted for the caster %q, which only draws it a card", got)
	} else if got != seatID(3).String() {
		t.Errorf("an opponent's bot voted for %q, want %q, the bigger board of the two non-casters", got, seatID(3).String())
	}
}
