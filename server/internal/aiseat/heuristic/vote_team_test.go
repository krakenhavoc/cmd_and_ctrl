package heuristic_test

import (
	"compress/gzip"
	"encoding/json"
	"os"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// vote_team_test.go — #9966: a Mob Verdict ballot at a Two-Headed Giant
// table. judged128's seed 12810203, turn 6: heuristic2 (team 2) cast it,
// and heuristic0 voted for its teammate heuristic1, whose Gonti, Canny
// Acquisitor (5/5) the third vote killed.

// teamMobVerdictBallot is voter's ballot at a 2HG table (seats 0 and 1
// team 1, seats 2 and 3 team 2) with caster's Mob Verdict. Seat 1 holds
// the biggest board, as Gonti's seat did, so the threat lean alone would
// send an opponent's vote there. capsTeammate gives the caster's teammate
// the hint the card gives it since #9966 (1, a vote there does nothing);
// false is the hint the judged game ran with (0).
func teamMobVerdictBallot(t *testing.T, voter, caster int, capsTeammate bool) aiseat.Input {
	t.Helper()
	const choiceID = "choice-mob-verdict"
	team := func(s int) int { return 1 + s/2 }
	var options []protocol.PickOptionView
	var labels []string
	var forController, forOpponents, offered []int
	for s := range 4 {
		if s == voter {
			continue
		}
		label := seatID(s).String()
		options = append(options, protocol.PickOptionView{Label: label, Player: label})
		labels = append(labels, label)
		offered = append(offered, len(offered))
		c, o := 0, 0
		switch {
		case team(s) != team(caster):
			c, o = 2, 1
		case s != caster && capsTeammate:
			o = 1
		}
		forController = append(forController, c)
		forOpponents = append(forOpponents, o)
	}
	vote := protocol.CouncilVoteView{
		Options: labels, Tally: make([]int, len(labels)), Offered: offered, Secret: true,
		ForController: forController, ForOpponents: forOpponents,
	}
	vote.Controller = seatID(caster).String()
	vote.Voter = seatID(voter).String()
	board := []protocol.CardView{
		creature("c-gonti", 1, "Gonti, Canny Acquisitor", 5, 5),
		creature("c-trader", 1, "Savvy Trader", 3, 3),
		creature("c-shadow", 1, "Shadowmage Infiltrator", 1, 3),
		creature("c-disa", 0, "Disa the Restless", 5, 6),
		creature("c-beastie", 2, "Curator Beastie", 6, 6),
		creature("c-winter", 3, "Winter, Cynical Opportunist", 2, 5),
	}
	v := newView(teamSeats(26, 27),
		withBattlefield(board...),
		withChoice(protocol.PendingChoiceView{
			ID:          choiceID,
			Kind:        "option_pick",
			Chooser:     seatID(voter).String(),
			Reason:      "Mob Verdict — secretly vote for another player",
			PickOptions: options,
			CouncilVote: &vote,
		}))
	var moves []legal.Move
	for i, o := range options {
		moves = append(moves, choiceMove(t, voter, choiceID, o.Label, map[string]any{"option_index": i}))
	}
	return input(voter, v, moves...)
}

func voteTeamPolicy(on bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.VoteSparesTeammate = on
	return heuristic.NewWithConfig(c)
}

// The judged window: the caster's opponent never votes for its own
// teammate. With the card's hints it votes for the caster's teammate,
// where the vote does nothing; with the hints the game ran on, the
// teammate is still its last choice. Without the switch it voted for
// the teammate, as in the game.
func TestMobVerdictOpponentNeverVotesForItsTeammate(t *testing.T) {
	mate, casterMate := seatID(1).String(), seatID(3).String()
	in := teamMobVerdictBallot(t, 0, 2, true)
	if got := chose(t, in, decide(t, voteTeamPolicy(true), in)); got != casterMate {
		t.Errorf("heuristic0 voted for %q, want the caster's teammate %q, where a vote does nothing", got, casterMate)
	}
	old := teamMobVerdictBallot(t, 0, 2, false)
	if got := chose(t, old, decide(t, voteTeamPolicy(true), old)); got == mate {
		t.Errorf("with the judged game's hints heuristic0 still voted for its teammate %q", got)
	}
	if got := chose(t, old, decide(t, voteTeamPolicy(false), old)); got != mate {
		t.Errorf("without the switch heuristic0 voted for %q, want its teammate %q (the judged miss)", got, mate)
	}
	// Seat 1's ballot, the same game's other team-1 vote.
	in = teamMobVerdictBallot(t, 1, 2, true)
	if got := chose(t, in, decide(t, voteTeamPolicy(true), in)); got != casterMate {
		t.Errorf("heuristic1 voted for %q, want the caster's teammate %q", got, casterMate)
	}
}

// The caster's teammate reads the caster's hints: its vote goes at the
// other team, never at the caster, who would only draw a card.
func TestMobVerdictCastersTeammateVotesAtTheOtherTeam(t *testing.T) {
	in := teamMobVerdictBallot(t, 3, 2, true)
	got := chose(t, in, decide(t, voteTeamPolicy(true), in))
	if got != seatID(0).String() && got != seatID(1).String() {
		t.Errorf("the caster's teammate voted for %q, want a seat of the other team", got)
	}
}

// The caster itself is unchanged: its vote goes at the other team.
func TestMobVerdictCasterAtATeamTableVotesAtTheOtherTeam(t *testing.T) {
	in := teamMobVerdictBallot(t, 2, 2, true)
	for _, on := range []bool{true, false} {
		got := chose(t, in, decide(t, voteTeamPolicy(on), in))
		if got != seatID(0).String() && got != seatID(1).String() {
			t.Errorf("switch %v: the caster voted for %q, want a seat of the other team", on, got)
		}
	}
}

// The captured window itself (seed 12810203, turn 6, seq 589; the
// strength position judged-f48f0c2a-589-s0), with the
// card's hints since #9966: heuristic0 votes for heuristic3. With the
// switch off it votes for its teammate heuristic1, as in the game.
func TestMobVerdictJudgedWindowSparesTheTeammate(t *testing.T) {
	in := loadTeamVoteWindow(t, "judged-f48f0c2a-589-s0")
	const prefix = "Mob Verdict — secretly vote for another player: "
	if got := in.Moves[decide(t, voteTeamPolicy(true), in).Index].Label; got != prefix+"heuristic3" {
		t.Errorf("switch on: %q, want the vote for heuristic3", got)
	}
	if got := in.Moves[decide(t, voteTeamPolicy(false), in).Index].Label; got != prefix+"heuristic1" {
		t.Errorf("switch off: %q, want the judged miss, the vote for heuristic1", got)
	}
}

// loadTeamVoteWindow reads a strength-suite position's input.
func loadTeamVoteWindow(t *testing.T, id string) aiseat.Input {
	t.Helper()
	f, err := os.Open("../suite/testdata/strength/" + id + ".json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	var pos struct {
		Input aiseat.Input `json:"input"`
	}
	if err := json.NewDecoder(zr).Decode(&pos); err != nil {
		t.Fatal(err)
	}
	return pos.Input
}
