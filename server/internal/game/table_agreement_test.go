package game

import (
	"testing"

	"github.com/google/uuid"
)

// table_agreement_test.go — S7-28 (#6479), owner answer Q12 (b): the
// table agreement prompt.

var agreementResults []VoteResult

var agreementTestThen = RegisterVoteThen(testEffectKeyPrefix+"table-agreement", func(_ *Game, r VoteResult) error {
	agreementResults = append(agreementResults, r)
	return nil
})

func startTestAgreement(t *testing.T, g *Game, p AgreementPrompt) {
	t.Helper()
	agreementResults = nil
	p.Then = agreementTestThen
	if p.Controller == uuid.Nil {
		p.Controller = g.Seats[0].ID
	}
	g.WithWriteLock(func() {
		p.Source = departureTestSource(g, p.Controller, "Test Agreement")
		if err := g.StartTableAgreementForEffect(p); err != nil {
			t.Fatalf("StartTableAgreementForEffect: %v", err)
		}
	})
}

// answerAgreement answers the open agreement prompt as `who`, checking it
// is theirs and offers exactly Agree and Decline.
func answerAgreement(t *testing.T, g *Game, who uuid.UUID, label string) {
	t.Helper()
	c := openBallot(g)
	if c == nil {
		t.Fatalf("no agreement prompt open for %s", who)
	}
	if c.Chooser != who {
		t.Fatalf("the prompt is %s's, want %s's", c.Chooser, who)
	}
	if c.CouncilVote == nil || !c.CouncilVote.Agreement || !c.CouncilVote.Choice {
		t.Fatalf("the prompt is not an agreement: %+v", c.CouncilVote)
	}
	if len(c.PickOptions) != 2 || c.PickOptions[0].Label != AgreeLabel || c.PickOptions[1].Label != DeclineLabel {
		t.Fatalf("the prompt offers %+v, want Agree and Decline", c.PickOptions)
	}
	castTestBallot(t, g, c, label)
}

func agreementEventCounts(g *Game) (answered, voted, finished int) {
	for _, ev := range g.Events {
		switch ev.Kind {
		case EventAgreementAnswered:
			answered++
		case EventVoteCast, EventSecretVoteCast:
			voted++
		case EventVotesFinished:
			finished++
		}
	}
	return
}

func TestATableAgreementAsksEachPlayerInTurnOrderAndAllAgree(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	a, b, c, d := g.Seats[0].ID, g.Seats[1].ID, g.Seats[2].ID, g.Seats[3].ID
	startTestAgreement(t, g, AgreementPrompt{Question: "Do you agree to the proposed rule?", Starting: b})
	for _, who := range []uuid.UUID{b, c, d, a} {
		if len(agreementResults) != 0 {
			t.Fatal("the agreement finished before everyone answered")
		}
		answerAgreement(t, g, who, AgreeLabel)
	}
	if len(agreementResults) != 1 {
		t.Fatalf("the continuation ran %d times", len(agreementResults))
	}
	r := agreementResults[0]
	if !r.AllAgreed() || len(r.Decliners()) != 0 || len(r.Ballots) != 4 {
		t.Errorf("all agreed = %v, decliners %v, ballots %+v", r.AllAgreed(), r.Decliners(), r.Ballots)
	}
	answered, voted, finished := agreementEventCounts(g)
	if answered != 4 || voted != 0 || finished != 0 {
		t.Errorf("answered %d, voted %d, finished voting %d; want 4, 0, 0 (an agreement is not a vote)", answered, voted, finished)
	}
}

func TestATableAgreementWithOneDeclineIsNotAgreed(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	a, b, c, d := g.Seats[0].ID, g.Seats[1].ID, g.Seats[2].ID, g.Seats[3].ID
	startTestAgreement(t, g, AgreementPrompt{Question: "Agree?"})
	answerAgreement(t, g, a, AgreeLabel)
	answerAgreement(t, g, b, AgreeLabel)
	answerAgreement(t, g, c, DeclineLabel)
	// Everyone is still asked: "if an opponent doesn't agree" counts each.
	answerAgreement(t, g, d, DeclineLabel)
	if len(agreementResults) != 1 {
		t.Fatalf("the continuation ran %d times", len(agreementResults))
	}
	r := agreementResults[0]
	if r.AllAgreed() {
		t.Error("two players declined and the table agreed")
	}
	if got := r.Decliners(); len(got) != 2 || got[0] != c || got[1] != d {
		t.Errorf("decliners %v, want [%s %s]", got, c, d)
	}
	var labels []string
	for _, ev := range g.Events {
		if ev.Kind == EventAgreementAnswered {
			labels = append(labels, ev.Label)
		}
	}
	if len(labels) != 4 || labels[2] != DeclineLabel || labels[0] != AgreeLabel {
		t.Errorf("answers logged %v", labels)
	}
}

func TestATableAgreementSkipsAPlayerWhoLeaves(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	a, b, c, d := g.Seats[0].ID, g.Seats[1].ID, g.Seats[2].ID, g.Seats[3].ID
	startTestAgreement(t, g, AgreementPrompt{Question: "Agree?"})
	answerAgreement(t, g, a, AgreeLabel)
	// b leaves with their answer unasked: they are no longer a player in
	// the game (CR 800.4a) and give no answer.
	if err := g.Concede(b); err != nil {
		t.Fatal(err)
	}
	answerAgreement(t, g, c, AgreeLabel)
	answerAgreement(t, g, d, AgreeLabel)
	if len(agreementResults) != 1 {
		t.Fatalf("the continuation ran %d times", len(agreementResults))
	}
	r := agreementResults[0]
	if !r.AllAgreed() || len(r.Ballots) != 3 {
		t.Errorf("all agreed = %v with ballots %+v; want true over three answers", r.AllAgreed(), r.Ballots)
	}
}

func TestATableAgreementAsksOnlyTheNamedPlayers(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	c := g.Seats[2].ID
	startTestAgreement(t, g, AgreementPrompt{Question: "Will you take over?", Players: []uuid.UUID{c}})
	answerAgreement(t, g, c, DeclineLabel)
	if len(agreementResults) != 1 || agreementResults[0].AllAgreed() {
		t.Fatalf("results %+v", agreementResults)
	}
	if openBallot(g) != nil {
		t.Error("a player who was not named was asked")
	}
}

func TestATableAgreementSurvivesASnapshotMidway(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	a, b, c, d := g.Seats[0].ID, g.Seats[1].ID, g.Seats[2].ID, g.Seats[3].ID
	startTestAgreement(t, g, AgreementPrompt{Question: "Agree?"})
	answerAgreement(t, g, a, AgreeLabel)
	answerAgreement(t, g, b, DeclineLabel)
	_, restored := roundTrip(t, g)
	answerAgreement(t, restored, c, AgreeLabel)
	answerAgreement(t, restored, d, AgreeLabel)
	if len(agreementResults) != 1 {
		t.Fatalf("the continuation ran %d times after the restore", len(agreementResults))
	}
	r := agreementResults[0]
	if r.AllAgreed() || len(r.Decliners()) != 1 || r.Decliners()[0] != b || len(r.Ballots) != 4 {
		t.Errorf("after the restore: all agreed = %v, decliners %v, ballots %+v", r.AllAgreed(), r.Decliners(), r.Ballots)
	}
}

func TestATableAgreementNeedsAContinuation(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	g.WithWriteLock(func() {
		if err := g.StartTableAgreementForEffect(AgreementPrompt{Controller: g.Seats[0].ID}); err == nil {
			t.Error("an agreement with no continuation started")
		}
	})
}
