package protocol

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// table_agreement_log_test.go — S7-28 (#6479): an answer to a table
// agreement is a vote line that reads "agreed" or "declined", never
// "voted for", and the open prompt's view says it is an agreement.

func TestATableAgreementAnswerReadsAgreedOrDeclined(t *testing.T) {
	src, who := uuid.New(), uuid.New()
	seatOf := func(id uuid.UUID) int {
		if id == who {
			return 0
		}
		return NoSeat
	}
	for _, c := range []struct {
		label  string
		amount int
		want   string
	}{
		{game.AgreeLabel, game.AgreementAgree, "Ann agreed (The Policy Maker)"},
		{game.DeclineLabel, game.AgreementDecline, "Ann declined (The Policy Maker)"},
	} {
		turn, step := 1, ""
		var sacrificed uuid.UUID
		e, ok := projectEvent(game.Event{Kind: game.EventAgreementAnswered, Actor: who, Source: src, Amount: c.amount, Label: c.label},
			seatOf, &turn, &step, &sacrificed)
		if !ok || e.Kind != LogVote || e.Cause != LogVoteCauseAgreement || e.Choice != c.label || e.CardID != src.String() {
			t.Fatalf("projected %+v, %v", e, ok)
		}
		e.actorName = "Ann"
		if got := renderLogText(e, "The Policy Maker", ""); got != c.want {
			t.Errorf("line = %q, want %q", got, c.want)
		}
	}
}

func TestATableAgreementPromptViewSaysAgreement(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	v := &game.CouncilVote{
		Controller: a, Voter: b, Choice: true, Agreement: true,
		Options: []game.ChoiceOption{{Label: game.AgreeLabel}, {Label: game.DeclineLabel}},
		Ballots: []game.VoteBallot{{Voter: a, Option: game.AgreementAgree}},
	}
	out := viewOfCouncilVote(v, v.Options)
	if !out.Agreement || !out.Choice || out.Secret {
		t.Fatalf("view %+v: want an open agreement", out)
	}
	if len(out.Tally) != 2 || out.Tally[0] != 1 || out.Tally[1] != 0 || len(out.Ballots) != 1 {
		t.Errorf("tally %v, ballots %+v: the answers so far are public", out.Tally, out.Ballots)
	}
}
