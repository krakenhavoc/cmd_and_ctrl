package game

import (
	"errors"
	"unicode/utf8"

	"github.com/google/uuid"
)

// politics.go holds the S10 "politics scaffold" types and mutations:
// per-pair promise tokens and a single active vote at a time. Both
// are sandbox-only — the rules graft track will hook keyword effects
// (Council's Dilemma, Will of the Council, vote-from-among, etc.)
// onto these primitives if the playgroup wants automation later.

// PromiseKey is the directed (from, to) key for a promise-token entry.
// Stored as a struct rather than a "uuid|uuid" string so the type
// system catches any accidental swap and so JSON marshaling is
// explicit on the wire.
type PromiseKey struct {
	From uuid.UUID
	To   uuid.UUID
}

// Vote is the state of the currently open council's-dilemma /
// politics vote, if any. There is at most one open vote per game
// (no nested votes — if a card needs that, end the outer vote first).
//
// The Initiator is recorded so the UI can show "Alice called this"
// and so the action layer can gate end_vote on it: since #4131 only the
// initiator ends a vote, or any seat once the initiator has left
// (actions.requireVoteInitiator).
type Vote struct {
	ID        uuid.UUID
	Topic     string
	Options   []string
	Initiator uuid.UUID
	// Ballots maps voter player ID → option index (0-based into
	// Options). A player who hasn't voted is absent. Re-voting
	// overwrites their previous ballot.
	Ballots map[uuid.UUID]int
}

// ErrVoteAlreadyOpen is returned by StartVote when a vote is already
// in progress and a new one is attempted. The client must call
// EndVote first.
var ErrVoteAlreadyOpen = errors.New("game: a vote is already open")

// ErrNoVote is returned by CastVote / EndVote when no vote is
// currently open.
var ErrNoVote = errors.New("game: no vote in progress")

// ErrInvalidOption is returned by CastVote when the option index is
// outside the bounds of the current Vote.Options slice.
var ErrInvalidOption = errors.New("game: vote option index out of range")

// ErrVoteTooLong is returned by StartVote for a question or a list of
// options past the limits below (#8841).
var ErrVoteTooLong = errors.New("game: a vote takes a question of up to 120 characters and up to 10 options of up to 40 characters each")

// The limits of a vote somebody types at the table, in characters. Keep
// in step with client/src/lib/gameMenu.ts.
const (
	MaxVoteTopicLen  = 120
	MaxVoteOptionLen = 40
	MaxVoteOptions   = 10
)

// SetPromise sets the promise-token count for a directed pair (from
// → to). Set semantics so two stale tabs don't double-count. count
// is clamped at 0 from below; entries explicitly set to zero are
// left in the map for rendering simplicity (the wire view drops
// them).
//
// Both `from` and `to` must be seated; the call is rejected with
// ErrPlayerNotFound otherwise. Both must still be in the game
// (ErrPlayerEliminated, #9501): nobody makes a deal with, or as, a player
// who has left it. What was already promised stays as it was.
func (g *Game) SetPromise(from, to uuid.UUID, count int) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.State != StateActive {
		return ErrGameNotActive
	}
	for _, id := range []uuid.UUID{from, to} {
		if err := g.playerStillInGameLocked(id); err != nil {
			return err
		}
	}
	if count < 0 {
		count = 0
	}
	if g.Promises == nil {
		g.Promises = make(map[PromiseKey]int)
	}
	g.Promises[PromiseKey{From: from, To: to}] = count
	return nil
}

// playerStillInGameLocked is ErrPlayerNotFound for a player who is not
// seated and ErrPlayerEliminated for one who has left the game.
//
// Caller must hold g.mu.
func (g *Game) playerStillInGameLocked(id uuid.UUID) error {
	p := g.playerByIDLocked(id)
	if p == nil {
		return ErrPlayerNotFound
	}
	if p.Eliminated {
		return ErrPlayerEliminated
	}
	return nil
}

// StartVote opens a new vote. Topic is an arbitrary string ("who
// gets the monarchy?", "Brago's representative gives draw or
// discard"). Options must contain at least two entries; an empty
// option list is rejected with ErrInvalidParam.
//
// Returns ErrVoteAlreadyOpen if a vote is currently in progress;
// callers must EndVote first.
func (g *Game) StartVote(initiator uuid.UUID, topic string, options []string) (uuid.UUID, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.State != StateActive {
		return uuid.Nil, ErrGameNotActive
	}
	if err := g.playerStillInGameLocked(initiator); err != nil {
		return uuid.Nil, err
	}
	if len(options) < 2 {
		return uuid.Nil, ErrInvalidParam
	}
	if g.Vote != nil {
		return uuid.Nil, ErrVoteAlreadyOpen
	}
	if utf8.RuneCountInString(topic) > MaxVoteTopicLen || len(options) > MaxVoteOptions {
		return uuid.Nil, ErrVoteTooLong
	}
	for _, o := range options {
		if utf8.RuneCountInString(o) > MaxVoteOptionLen {
			return uuid.Nil, ErrVoteTooLong
		}
	}
	v := &Vote{
		ID:        uuid.New(),
		Topic:     topic,
		Options:   append([]string(nil), options...),
		Initiator: initiator,
		Ballots:   make(map[uuid.UUID]int),
	}
	g.Vote = v
	return v.ID, nil
}

// CastVote records or overwrites `voter`'s ballot at the given option
// index. Idempotent if the voter casts the same ballot again.
//
// Returns ErrNoVote if there is no open vote, ErrInvalidOption if
// the index is out of range, ErrPlayerNotFound if the voter isn't
// seated.
func (g *Game) CastVote(voter uuid.UUID, option int) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.State != StateActive {
		return ErrGameNotActive
	}
	if g.Vote == nil {
		return ErrNoVote
	}
	if option < 0 || option >= len(g.Vote.Options) {
		return ErrInvalidOption
	}
	if err := g.playerStillInGameLocked(voter); err != nil {
		return err
	}
	g.Vote.Ballots[voter] = option
	return nil
}

// EndVote closes the currently open vote and clears g.Vote. Returns
// ErrNoVote if there is no open vote. The next snapshot drops the Vote
// field entirely so the modal closes for everyone; the log keeps the
// question and the count (EventTableVoteEnded, #8842).
func (g *Game) EndVote() (*Vote, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.State != StateActive {
		return nil, ErrGameNotActive
	}
	if g.Vote == nil {
		return nil, ErrNoVote
	}
	return g.endVoteLocked(), nil
}

// endVoteLocked closes the open vote and logs its result. The ballots
// are listed in seat order. Caller must hold g.mu for writing and have
// checked that a vote is open.
func (g *Game) endVoteLocked() *Vote {
	finished := g.Vote
	g.Vote = nil
	ev := Event{
		Kind:        EventTableVoteEnded,
		Actor:       finished.Initiator,
		Label:       finished.Topic,
		VoteOptions: append([]string(nil), finished.Options...),
	}
	for _, p := range g.Seats {
		if p == nil {
			continue
		}
		if opt, ok := finished.Ballots[p.ID]; ok {
			ev.Ballots = append(ev.Ballots, VoteBallot{Voter: p.ID, Option: opt})
		}
	}
	g.EmitEvent(ev)
	return finished
}
