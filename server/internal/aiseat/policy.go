// Package aiseat runs a bot in a seat: a goroutine that watches a
// ws.Room, asks a Policy which legal move to make whenever the seat
// has a decision, and dispatches it through the same action path a
// WebSocket client uses. ADR 0033 §2–§3.
//
// The hidden-information guarantee is structural: a Policy receives
// an Input built only from the seat's filtered protocol.GameView and
// the legal.Move list, never a *game.Game. Real policies (heuristic,
// model-backed) land in subpackages under aiseat/ that are forbidden
// from importing internal/game. That ban is enforced by
// TestPolicyPackagesDoNotImportGame in aiseat/heuristic — it walks
// every package under aiseat/ rather than just its own, so a policy
// written later is covered without its author having to know.
package aiseat

import (
	"context"
	"math/rand/v2"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// Input is everything a Policy may know when deciding. View is the
// seat's own filtered view — byte-identical to what a human client in
// that seat receives — and Moves is the closed list of legal moves.
//
// The JSON tags are load-bearing rather than decorative: a decision
// log records Inputs verbatim so that a window can be replayed
// offline through rules.Resolve and heuristic.Decide, both of which
// are pure functions of this struct. protocol.GameView and legal.Move
// are already fully tagged; these three make the whole thing
// round-trip.
type Input struct {
	View  protocol.GameView `json:"view"`
	Seat  uuid.UUID         `json:"seat"`
	Moves []legal.Move      `json:"moves"`
}

// Decision names a move by index into Input.Moves. A policy cannot
// return a move that was not offered. Reason is free text for the
// log and, behind a setting, the table.
type Decision struct {
	Index  int
	Reason string
	// KeepPrices, set only on a cast whose payment the policy wants
	// changed, is what leaving each of the seat's untapped mana sources
	// (by instance ID) untapped is worth while this one cast is paid: a
	// legal.ManaKeepOrder made after the decision, when the policy knows
	// what it casts next (ManaKeeper is asked before the moves exist). The
	// runner makes the same cast with these prices, or, when the
	// enumerator offers no such cast, the move as it was offered
	// (plan_keep.go, #8821).
	KeepPrices map[string]float64 `json:",omitempty"`
	// FloatFor, set only on a cast, is the card (by instance ID) the
	// policy casts next (own-pool, #10161): the runner makes the same cast
	// with legal.Options.FloatSpareFor naming it, so the engine's
	// auto-tapper may float this cast's spare mana for it, which no lock
	// in KeepPrices can (a lock keeps a source whole). Empty for none.
	FloatFor string `json:",omitempty"`
}

// Decline is the Decision.Index a policy returns to mean "I do not
// want to do any of these right now".
//
// It exists because not every window the enumerator opens is a window
// the seat must act in. The one that matters is declare-blockers: a
// defender is offered blocks BEFORE priority reaches it (blocking is
// a turn-based action, not a response), so the move list is blocks
// and nothing else, and a policy that has finished assigning its
// blockers has no pass to reach for. Without a decline it would have
// to keep declaring blocks until it ran out of creatures — which is
// exactly the "chump-block with everything" behaviour a heuristic
// policy exists to avoid.
//
// Declining is only honoured when the seat does NOT hold priority.
// When a pass is on offer the runner converts a decline into that
// pass, because a seat that holds priority and does nothing stalls
// the table: no action, no commit, no wake, no game.
const Decline = -1

// Conceder is an optional Policy extension. A policy that implements
// it is asked, before each decision, whether the position is lost;
// answering true makes the runner concede the seat and exit.
//
// It is separate from Decide because conceding is not a legal MOVE:
// `legal` deliberately does not enumerate it (a random policy that
// could concede would scoop out of the fuzzer's first game), so the
// only way a policy can express "I am done" is out of band.
type Conceder interface {
	ShouldConcede(in Input) bool
}

// TargetOrderer is an optional Policy extension (#687, ADR 0033 §1).
// A policy that implements it decides which of a spell's candidate
// targets survive the enumerator's expansion cap; one that does not
// gets the engine's candidate order, exactly as before.
//
// It exists because the cap is spent in candidate order, so the
// table's biggest threat could simply be absent from the move list —
// and no policy can pick a move it was never offered. Ranking a board
// is a POLICY question and `legal` may not import this package, so
// the ordering is injected rather than implemented down there.
//
// `in` carries the View and the Seat and NOT the moves: it is called
// to build the move list, so there is nothing yet to rank. The
// returned function is called once per candidate during that one
// enumeration and must not retain anything.
type TargetOrderer interface {
	TargetOrder(in Input) legal.TargetOrder
}

// CostFuelPricer is an optional Policy extension (#1013, ADR 0033 §1).
// A policy that implements it says what a card a CARD-SHAPED COST would
// eat is worth to KEEP — the blue card Force of Will pitches, the five
// cards an Uro exiles to escape — and the enumerator offers the
// cheapest payment first; one that does not gets the engine's zone
// order, exactly as before.
//
// TargetOrderer's twin, and separate from it for the reason
// legal.CostFuelOrder is a separate type: the two ask OPPOSITE
// questions. A target order ranks the board by importance and the
// enumerator keeps the top; a fuel price ranks the seat's own cards by
// what it would lose and the enumerator spends the BOTTOM. One
// interface with one method would let a policy answer one with the
// other and pitch its best card every time.
//
// `in` carries the View and the Seat and NOT the moves: it is called to
// build the move list. The returned function is called once per
// candidate during that one enumeration and must not retain anything.
type CostFuelPricer interface {
	CostFuelPrice(in Input) legal.CostFuelOrder
}

// RingBearerOrderer is an optional Policy extension (ADR 0114 §7). A
// policy that implements it ranks its own creatures as Ring-bearers —
// the creature it most wants to be legendary and evasive first — so a
// "choose your Ring-bearer" prompt on a wide board offers the best
// candidates within the enumerator's cap. One that does not gets the
// battlefield order, exactly as before.
//
// Its own interface for the reason CostFuelPricer is not a
// TargetOrderer: it asks a third question about a third set of objects.
//
// `in` carries the View and the Seat and NOT the moves: it is called to
// build the move list. The returned function is called once per
// candidate during that one enumeration and must not retain anything.
type RingBearerOrderer interface {
	RingBearerOrder(in Input) legal.RingBearerOrder
}

// DiscardPricer is an optional Policy extension (#6592). A policy that
// implements it prices the cards in its hand for the cleanup-step
// discard to hand size, and the enumerator offers the subset of the
// cards it would miss least first; one that does not gets the hand
// order, exactly as before.
//
// It exists for TargetOrderer's reason: the enumerator caps a discard
// of three from ten at twelve subsets, spent in hand order, so the
// subset the policy wants could be absent from the move list.
//
// `in` carries the View and the Seat and NOT the moves: it is called to
// build the move list. The returned function is called once per card
// during that one enumeration and must not retain anything.
type DiscardPricer interface {
	DiscardPrice(in Input) legal.DiscardOrder
}

// UntapPricer is an optional Policy extension (#7634). A policy that
// implements it ranks the lands of an "untap up to N lands" prompt, and
// the enumerator, which caps the sets it offers, offers the best N first;
// one that does not gets the prompt's own order, exactly as before.
//
// `in` carries the View and the Seat and NOT the moves: it is called to
// build the move list. The returned function is called once per land
// during that one enumeration and must not retain anything.
type UntapPricer interface {
	UntapPrice(in Input) legal.UntapOrder
}

// SearchOrderer is an optional Policy extension (#8154). A policy that
// implements it ranks the candidates of its own library search, and the
// enumerator, which caps the picks it offers, offers the best first; one
// that does not gets the library's order, exactly as before.
//
// `in` carries the View and the Seat and NOT the moves: it is called to
// build the move list. The returned function is called once per card
// during that one enumeration and must not retain anything.
type SearchOrderer interface {
	SearchOrder(in Input) legal.SearchOrder
}

// ManaKeeper is an optional Policy extension (#6677, #6678). A policy
// that implements it prices its own untapped mana sources by what
// leaving each one untapped is worth, and the enumerator names the ones
// worth keeping in a cast's `locked_sources` while the cast stays
// affordable without them; one that does not leaves the auto-tapper to
// choose from every source, exactly as before.
//
// It exists because a move cannot say which lands pay for it: the
// policy picks the cast, and the engine's auto-tapper picks the
// sources, by its own thrift and not by what the seat holds next. A
// policy holding Counterspell wants the Murder paid from the other
// lands, and only it knows that.
//
// `in` carries the View and the Seat and NOT the moves: it is called to
// build the move list. The returned function is called once per source
// per cast during that one enumeration and must not retain anything.
type ManaKeeper interface {
	ManaKeep(in Input) legal.ManaKeepOrder
}

// XOfferer is an optional Policy extension (#6711). A policy that
// implements it names the X values worth announcing for a cast whose X
// is paid in life (Toxic Deluge) or in mana (Thieving Skydiver's kicker,
// #8259), or for an activation whose X is paid in energy (Sphinx of the
// Revelation, #8946), and the enumerator offers each as one more move; one
// that does not is offered the largest X, as before.
//
// It exists because the bot chooses among moves and cannot fill a
// move's open X range: offered only X = life - 1, it paid 20 of 34 life
// for a sweep that X=5 would have done, and offered only X = 6 it could
// not kick a Skydiver for the Sol Ring X=1 takes.
//
// `in` carries the View and the Seat and NOT the moves: it is called to
// build the move list. The returned function is called once per such
// cast during that one enumeration and must not retain anything.
type XOfferer interface {
	XOffer(in Input) legal.XOffer
}

// FullestSetsOfferer is an optional Policy extension (#6716). A policy
// that implements it and answers true has the enumerator offer a
// multi-target clause's fullest set on each side of the table, ranked by
// its TargetOrderer, ahead of the per-source cap
// (legal.Options.FullestTargetSets). Without it an "up to six targets"
// clause over a busy board is offered single picks only.
type FullestSetsOfferer interface {
	FullestTargetSets() bool
}

// SmallestSetsOfferer is an optional Policy extension (#8408). A policy
// that implements it and answers true has the enumerator offer an optional
// choose_cards prompt with a set rule the smallest accepted set holding
// each of its best-ranked candidates, ranked by its TargetOrderer, inside
// the per-source cap (legal.Options.SmallestSetPerCard). Without it
// Winter, Cynical Opportunist's exile is offered prefixes of the graveyard.
type SmallestSetsOfferer interface {
	SmallestSetPerCard() bool
}

// OpeningBottomsOfferer is an optional Policy extension (#8590). A policy
// that implements it and answers true is offered every answer to the
// London mulligan's bottom pick, past the per-source cap
// (legal.Options.EveryOpeningBottom). Without it a pick of 2 of 7 is
// offered 12 of its 21 pairs, in hand order.
type OpeningBottomsOfferer interface {
	EveryOpeningBottom() bool
}

// Policy decides. Decide must respect ctx — the runner imposes a
// hard deadline and falls back when it expires — and must be safe to
// call from one goroutine at a time per seat.
type Policy interface {
	Name() string
	Decide(ctx context.Context, in Input) (Decision, error)
}

// RandomPolicy picks uniformly among the legal moves. It is the
// `random` tier: the engine fuzzer, and the baseline every other
// policy is measured against. Deterministic under a seeded source.
type RandomPolicy struct {
	rng *rand.Rand
}

// NewRandomPolicy returns a RandomPolicy over the given source; nil
// uses the process-global generator.
func NewRandomPolicy(src rand.Source) *RandomPolicy {
	if src == nil {
		return &RandomPolicy{}
	}
	return &RandomPolicy{rng: rand.New(src)}
}

func (p *RandomPolicy) Name() string { return "random" }

// decidesWithoutView marks RandomPolicy view-blind (#1261): Decide
// reads Input.Moves and nothing else, so the runner need not build a
// projection for it. See viewBlind.
func (p *RandomPolicy) decidesWithoutView() {}

func (p *RandomPolicy) Decide(ctx context.Context, in Input) (Decision, error) {
	if len(in.Moves) == 0 {
		return Decision{}, ErrNoMoves
	}
	NoteLayer(ctx, TraceLayerRandom)
	var i int
	if p.rng != nil {
		i = p.rng.IntN(len(in.Moves))
	} else {
		i = rand.IntN(len(in.Moves))
	}
	return Decision{Index: i, Reason: "random"}, nil
}

// PassIndex returns the index of the pass_priority move in moves, or
// -1. Runners fall back to it when a policy fails.
func PassIndex(moves []legal.Move) int {
	for i, m := range moves {
		if m.Kind == legal.KindPass {
			return i
		}
	}
	return -1
}

// SafeIndex returns the index of the first move the enumerator
// marked legal.Move.AlwaysLegal, or -1.
//
// It is PassIndex generalised, and it exists because passing is not
// always on offer: a seat that owes a pending choice is enumerated
// that choice's answers and NOTHING else, so PassIndex is -1 for the
// whole time the prompt is open. A runner that has run out of
// rejections there has no way to put the game down, and the table
// stops (#544). The always-legal answer is the way out: it is a
// worse move than the one the policy wanted, and enormously better
// than a seat that stops playing.
//
// Pass is itself marked AlwaysLegal, so where both exist this finds
// whichever the enumerator listed first; callers that specifically
// want to yield priority should still ask PassIndex.
func SafeIndex(moves []legal.Move) int {
	for i, m := range moves {
		if m.AlwaysLegal {
			return i
		}
	}
	return -1
}
