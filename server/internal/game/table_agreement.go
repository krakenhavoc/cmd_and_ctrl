package game

import (
	"fmt"

	"github.com/google/uuid"
)

// table_agreement.go — S7-28, owner answer Q12 (b) of s82/GAP7PLAN.md:
// "if each player in the game agrees", "if all players agree", "if they
// agree" as a table vote prompt (#6479).
//
// # A vote prompt, not a vote
//
// An agreement asks every player in the game, one at a time in turn
// order from a named player, to agree or decline; the card then reads
// whether everyone agreed and who declined. It rides the vote machinery
// of council_vote.go unchanged (one PendingChoiceOptionPick per answer,
// the vote so far on PendingChoice.CouncilVote, a registered VoteThen as
// its continuation), so the wire, the client's inline prompt, the bot's
// move list, the departure table and a restore all answer it as they
// answer a ballot. Nothing here is a func reachable from Game: the
// agreement is the CouncilVote's Agreement flag, plain data.
//
// It is not a vote in the rules' sense (CR 701.38): Agreement implies
// CouncilVote.Choice, so no permanent gives anyone an extra answer
// (CR 701.38d), "you choose how each player votes" does not reach it,
// nobody "finishes voting", and each answer is EventAgreementAnswered,
// never EventVoteCast, so "whenever a player votes" never sees it.
//
// # Public, as it is given
//
// Agreement is asked openly: each answer is logged as it is given
// ("Alice agreed", "Bob declined") and the open prompt carries the
// answers so far for every seat (protocol.CouncilVoteView.Agreement).
//
// A player who leaves the game before answering gives no answer
// (CR 800.4a) and is no longer a player in the game, so AllAgreed does
// not wait for them.

// EventAgreementAnswered records one answer to a table agreement: Actor
// agreed (Amount AgreementAgree) or declined (Amount AgreementDecline),
// Label is that answer's words, and Source is the card that asked.
const EventAgreementAnswered EventKind = "agreement_answered"

// The two answers, as the prompt's options in this order.
const (
	AgreementAgree   = 0
	AgreementDecline = 1

	AgreeLabel   = "Agree"
	DeclineLabel = "Decline"
)

// AgreementPrompt describes a table agreement for
// StartTableAgreementForEffect.
type AgreementPrompt struct {
	// Controller is the controller of the ability that asks; Source its
	// card.
	Controller, Source uuid.UUID
	// Question is every prompt's header, written the way the card is
	// ("Do you agree to the proposed rule?").
	Question string
	// Starting answers first; the rest follow in turn order. Zero is
	// the controller. A player who has left the game is skipped.
	Starting uuid.UUID
	// Players, when set, are the only players asked, in the order given
	// ("ask them; if they agree"). Empty is every player in the game.
	Players []uuid.UUID
	// ForController and ForOpponents are bot hints, one number per
	// answer (Agree, Decline): how much the controller, and an opponent
	// of the controller, wants that answer. Empty is no hint.
	ForController, ForOpponents []int
	// Then runs with the answers once everyone asked has answered.
	// Required. VoteResult.AllAgreed and Decliners read them.
	Then VoteThen
	// Carry is plain data handed to Then.
	Carry []uuid.UUID
}

// StartTableAgreementForEffect asks each player in the game, in turn
// order from p.Starting, to agree or decline, then runs p.Then with the
// answers as ballots (Option AgreementAgree or AgreementDecline). Each
// answer is a prompt, so this usually returns with the first one
// queued.
//
// Caller must hold g.mu.
func (g *Game) StartTableAgreementForEffect(p AgreementPrompt) error {
	if p.Then.key == "" {
		return fmt.Errorf("agreement: no continuation")
	}
	starting := p.Starting
	if starting == uuid.Nil {
		starting = p.Controller
	}
	voters := g.votersFromLocked(starting)
	if len(p.Players) > 0 {
		voters = copyUUIDs(p.Players)
	}
	v := &CouncilVote{
		Source:        p.Source,
		Controller:    p.Controller,
		Question:      p.Question,
		Options:       []ChoiceOption{{Label: AgreeLabel}, {Label: DeclineLabel}},
		ForController: append([]int(nil), p.ForController...),
		ForOpponents:  append([]int(nil), p.ForOpponents...),
		Voters:        voters,
		Choice:        true,
		Agreement:     true,
		Then:          p.Then.key,
		Carry:         copyUUIDs(p.Carry),
	}
	return g.askNextBallotLocked(v)
}

// AllAgreed reports whether nobody declined a table agreement: every
// answer given was Agree. A player who left before answering is no
// longer in the game and does not count against it.
func (r VoteResult) AllAgreed() bool {
	for _, b := range r.Ballots {
		if b.Option != AgreementAgree {
			return false
		}
	}
	return true
}

// Decliners lists the players who declined a table agreement, in the
// order they answered.
func (r VoteResult) Decliners() []uuid.UUID {
	return r.VotersFor(AgreementDecline)
}

// emitAgreementAnsweredLocked announces one answer. Caller must hold
// g.mu.
func (g *Game) emitAgreementAnsweredLocked(v *CouncilVote, voter uuid.UUID, i int) {
	g.EmitEvent(Event{
		Kind:   EventAgreementAnswered,
		Actor:  voter,
		Source: v.Source,
		Amount: i,
		Label:  v.Options[i].Label,
	})
}
