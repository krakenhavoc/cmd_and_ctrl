package aiseat

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/actions"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/metrics"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/ws"
)

// ErrNoMoves is returned by a Policy asked to decide with nothing to
// decide between. Runners never call Decide with an empty list.
var ErrNoMoves = errors.New("aiseat: no legal moves")

// Broadcaster pushes a committed view to every WS client on a game.
// Satisfied by *ws.Hub. Nil is allowed (tests); the game still
// advances, nobody watching is told.
type Broadcaster interface {
	BroadcastState(gameID uuid.UUID, seq uint64, view protocol.GameView)
}

// Config paces and bounds a runner. DefaultConfig is what production
// uses; the zero value is the same minus pacing (MinThink 0), which is
// what tests want.
type Config struct {
	// MinThink holds a fast decision so the table never feels
	// precognitive. Zero disables pacing; DefaultConfig sets 700ms.
	MinThink time.Duration
	// MaxThink is the hard deadline on Policy.Decide. On expiry the
	// runner takes the pass move (or the first move when passing is
	// not on offer) and logs the miss. Default 2s.
	MaxThink time.Duration
	// MaxActionsPerWake bounds one wake's act-loop so a runaway policy
	// cannot monopolise the room. Default 64.
	MaxActionsPerWake int
	// MaxConsecutiveRejects is how many dispatcher rejections in a row
	// the runner tolerates before forcing a pass. Rejections should be
	// rare — every offered move is sound at enumeration time — and a
	// streak means the board is changing under the bot. Default 3.
	MaxConsecutiveRejects int
	// BlockGrace is how long an ACTIVE bot holds its pass during the
	// declare-blockers step while any defending seat is still declaring
	// blockers with a legal block to make (the turn cursor's
	// block_decision_seats). Before #1279 this was what stopped a bot's
	// pass from ending the step before a human had blocked; the engine
	// now completes each defender's declaration explicitly and hands the
	// active player priority after the last one, and since #1501 nobody
	// holds priority at all until then, so the grace almost never has
	// anything to hold for — only a defender who holds priority while
	// still declaring (block_completion.go). Zero disables;
	// DefaultConfig sets 4s.
	BlockGrace time.Duration
	// Narrate posts the policy's Decision.Reason for every non-pass
	// move as a bot_reasoning chat line. Every client receives it and
	// only clients with "show bot reasoning" on render it, because
	// S11.5 settings live in the browser and the server has no
	// per-player store to gate on. Off in the zero value (tests and
	// the soak harness want silence); DefaultConfig turns it on.
	//
	// Improvisation announcements are NOT gated by this. They are
	// mandatory disclosure, not narration — see improvise.go.
	Narrate bool
	// Observer receives one DecisionEvent per decision window, after
	// the dispatcher's answer is known. Nil (the default) costs
	// nothing: no event is built.
	//
	// It is called inline on the runner's goroutine, so an observer
	// that blocks delays a bot seat. One observer is normally shared
	// by every seat at a table — aiseat/decisionlog's per-game log is
	// exactly that — so it must be safe from several goroutines.
	//
	// The improvise path is deliberately NOT observed: an
	// improvisation is a bundle the policy asked for instead of a
	// move, there is no index and no move list entry, and
	// improvise.go already announces it to the table.
	Observer DecisionObserver
	// FollowTablePace makes the runner re-derive MinThink and MaxThink
	// from the table's own game.Settings.BotPace before every
	// decision, rather than using MinThink/MaxThink exactly as set on
	// this Config (ADR 0075 §2.2, sub-PR 6). DefaultConfig — and so
	// ConfigFor and every tier's RunnerConfig — turns it on.
	//
	// It is off in the zero value on purpose: a Config built by hand,
	// including the one tests and NewManagerWithConfig use to strip
	// MinThink to 0 so a whole game runs in milliseconds, must keep
	// winning over whatever BotPace the game happens to carry. Without
	// this flag every such test would start running at the table's
	// "normal" preset the moment BotPace defaulted to
	// game.BotPaceNormal, silently undoing the override.
	FollowTablePace bool
	// FirstTurnTo, when set, is the seat this bot hands the first turn
	// to if it wins the opening roll (ADR 0125 §5.2): the runner answers
	// a window whose moves are all choose_starting_player with the move
	// naming that seat, and asks the policy about every other window.
	// Nil (the zero value, and every table but the practice table)
	// changes nothing. See first_turn.go.
	FirstTurnTo *int
}

const (
	defaultMinThink   = 700 * time.Millisecond
	defaultMaxThink   = 2 * time.Second
	defaultMaxActions = 64
	defaultMaxRejects = 3
	defaultBlockGrace = 4 * time.Second
	rejectionsKept    = 32
)

// DefaultConfig is the production pacing: 700ms minimum think, 2s
// hard deadline, 64 actions per wake, 3 rejections before a forced
// pass, 4s block grace, reasoning narrated to clients that asked for
// it, and the table's BotPace setting followed on every decision.
func DefaultConfig() Config {
	return Config{
		MinThink:        defaultMinThink,
		BlockGrace:      defaultBlockGrace,
		Narrate:         true,
		FollowTablePace: true,
	}.withDefaults()
}

// botPacePresets maps a table's game.BotPace to MinThink/MaxThink
// (ADR 0075 §2.2, sub-PR 6). fast trades the "never feels
// precognitive" floor (Config.MinThink's doc) for speed; slow is for
// a table that wants to watch the bot think.
//
// StackHold is ADR 0119 §2's hold: how long another seat's item has to
// have been on top of the stack before this seat passes on it, so the
// people at the table can read it. Since ADR 0143 §2.6 it is the whole
// table's hold: the client reads the same pace (the host's "Table
// pace") and holds every person's automatic pass for the same time,
// and client/src/lib/stackHold.test.ts fails if its numbers drift from
// these. The hold overlaps MinThink rather than adding to it.
var botPacePresets = map[game.BotPace]struct{ Min, Max, StackHold time.Duration }{
	game.BotPaceFast:   {Min: 0, Max: 2 * time.Second, StackHold: 0},
	game.BotPaceNormal: {Min: defaultMinThink, Max: defaultMaxThink, StackHold: 2 * time.Second},
	game.BotPaceSlow:   {Min: 2 * time.Second, Max: 8 * time.Second, StackHold: 3 * time.Second},
}

// stackHoldPoll is how often a stack hold re-reads the stack, the same
// cadence holdForBlockers uses.
const stackHoldPoll = 100 * time.Millisecond

func (c Config) withDefaults() Config {
	if c.MaxThink <= 0 {
		c.MaxThink = defaultMaxThink
	}
	if c.MaxActionsPerWake <= 0 {
		c.MaxActionsPerWake = defaultMaxActions
	}
	if c.MaxConsecutiveRejects <= 0 {
		c.MaxConsecutiveRejects = defaultMaxRejects
	}
	return c
}

// Stats are the runner's counters, readable while it runs.
//
// The JSON tags are here because these numbers leave the process: the
// eval harness reports them per policy, and a report nobody can
// machine-read is a report that gets retyped.
type Stats struct {
	Decisions int64 `json:"decisions"` // Policy.Decide calls that returned a move
	Applied   int64 `json:"applied"`   // moves the dispatcher accepted
	Rejected  int64 `json:"rejected"`  // moves the dispatcher refused
	Fallbacks int64 `json:"fallbacks"` // decisions replaced by the fallback move
	Passes    int64 `json:"passes"`    // pass_priority moves applied
	// Improvisations are announced sandbox bundles the room accepted;
	// ImprovRefused are the ones this runner would not apply (failed
	// validation, or the bundle rolled back). Both are worth watching:
	// a bot improvising constantly means a deck outrunning the
	// catalog, and refusals mean a policy asking for things it may
	// not have. S31 sub-PR 8.
	Improvisations int64 `json:"improvisations"`
	ImprovRefused  int64 `json:"improv_refused"`
	// Rejections are the most recent rejected moves (up to 32), so a
	// test or an operator can tell a step race from an enumerator bug.
	Rejections []Rejection `json:"rejections,omitempty"`
	// Latency is the distribution of whole-decision durations over
	// the most recent 1024 windows — #505's "latency percentiles",
	// which until now were unreachable from outside the runner.
	Latency Percentiles `json:"latency"`
	// Spend is what this seat has cost in model calls and tokens,
	// split into deciding and improvising (#735, ADR 0033 §5). Zero
	// for every policy that is not a Spender — which is every tier
	// with no model in it, and the true answer for them.
	Spend Spend `json:"spend"`
}

// Rejection is one move the dispatcher refused.
type Rejection struct {
	Type  string
	Label string
	Err   error
}

// MarshalJSON renders Err as a string. An `error` marshals to `{}` by
// default, which turns the single most useful field of a rejection —
// why the engine said no — into two braces.
func (r Rejection) MarshalJSON() ([]byte, error) {
	out := struct {
		Type  string `json:"type"`
		Label string `json:"label,omitempty"`
		Err   string `json:"err,omitempty"`
	}{Type: r.Type, Label: r.Label}
	if r.Err != nil {
		out.Err = r.Err.Error()
	}
	return json.Marshal(out)
}

// UnmarshalJSON reads what MarshalJSON wrote, its Err string back as an
// error, so a games.jsonl with a rejected move in it still loads into
// botarena.GameResult (`boteval pressure`, `boteval tally` and the rest
// failed on one before: "cannot unmarshal string into ... of type error").
func (r *Rejection) UnmarshalJSON(b []byte) error {
	var in struct {
		Type  string `json:"type"`
		Label string `json:"label"`
		Err   string `json:"err"`
	}
	if err := json.Unmarshal(b, &in); err != nil {
		return err
	}
	*r = Rejection{Type: in.Type, Label: in.Label}
	if in.Err != "" {
		r.Err = errors.New(in.Err)
	}
	return nil
}

// Runner drives one bot seat. Start it with Start; it exits when ctx
// is cancelled or the game leaves StateActive.
type Runner struct {
	room   *ws.Room
	seat   uuid.UUID
	policy Policy
	cfg    Config
	bc     Broadcaster
	log    *slog.Logger

	// deckGiven is set once giveOwnDeck has run (ADR 0247 §1). The
	// runner's goroutine only.
	deckGiven bool

	decisions, applied, rejected, fallbacks, passes atomic.Int64
	improvisations, improvRefused                   atomic.Int64
	rejMu                                           sync.Mutex
	rejections                                      []Rejection
	latMu                                           sync.Mutex
	latencies                                       []time.Duration
	latNext                                         int
	done                                            chan struct{}

	// idle is true while the loop is parked on its wake channel, and
	// wake is that channel, installed by Start before it returns.
	// Both guarded by idleMu because Idle is read from another
	// goroutine. Parked is not the same as having nothing to do, which
	// is why Idle reads the channel as well as the flag — see Idle.
	idleMu sync.Mutex
	idle   bool
	wake   <-chan struct{}

	// owedSince is when this seat started owing an action it has not
	// taken: unix nanoseconds, 0 when it owes nothing. See OwedFor.
	owedSince atomic.Int64

	// stepped is set by NewStepped and never changes: the runner has
	// no goroutine and acts only when Step is called (#1503).
	stepped bool

	// stackSeen is when this runner first saw each item now on the
	// stack (ADR 0119 §2), pruned as items leave. Touched only by the
	// goroutine that steps the runner, so it needs no lock. Nil while
	// the table's bot speed has no stack hold.
	stackSeen map[uuid.UUID]time.Time
	// stackHoldPolled, when set, runs on the runner's goroutine after
	// each of holdForStack's waits and before it re-reads the stack.
	// Tests only: it lets a test change the stack mid-hold without a
	// second goroutine to schedule.
	stackHoldPolled func()
}

// Start launches a runner goroutine for seat in room. bc may be nil.
// The runner acts immediately on the state as it stands (the seat
// may already be owed a decision) and then on every room commit.
//
// The room subscription is taken HERE, on the caller's goroutine,
// before Start returns — not on the runner's goroutine once it is
// scheduled. That makes "Start returned" mean "this seat is listening
// from now on", which is the only ordering a caller can establish at
// all: the runner goroutine is not scheduled by whoever seated it, so
// with the subscription inside the loop there was a window — unbounded
// on a loaded machine — in which a commit reached every other seat and
// not this one.
//
// The window cost a wake, not a decision: the first step reads the
// live game, so it sees the effect of a commit it was not told about.
// It is still a real defect and not only a test problem, because a
// seat that declines a window PARKS until the next commit, and a commit
// that landed in the window is one this seat will now never be woken
// for. Seat the last bot at a table while another seat's move is in
// flight and that bot can sit out the rest of the game waiting for a
// wake that has already been and gone. #938 is that shape, seen from a
// test: the observed seat declined, parked, and the only other writer
// had already finished.
func Start(ctx context.Context, room *ws.Room, seat uuid.UUID, policy Policy, cfg Config, bc Broadcaster, log *slog.Logger) *Runner {
	if log == nil {
		log = slog.Default()
	}
	r := &Runner{
		room:   room,
		seat:   seat,
		policy: policy,
		cfg:    cfg.withDefaults(),
		bc:     bc,
		log:    log.With("bot_seat", seat.String(), "policy", policy.Name()),
		done:   make(chan struct{}),
	}
	wake, unsubscribe := room.Subscribe()
	// Under idleMu because Idle reads r.wake from another goroutine,
	// and a caller may hold the *Runner before the loop is scheduled.
	r.idleMu.Lock()
	r.wake = wake
	r.idleMu.Unlock()
	go r.loop(ctx, wake, unsubscribe)
	return r
}

// Done is closed when the runner has exited.
func (r *Runner) Done() <-chan struct{} { return r.done }

// Idle reports whether the runner has finished acting and is parked
// waiting for the next room commit, with no wake already pending. A
// runner that has exited is idle too: it has nothing left to do
// either.
//
// It exists for the tests, and it is the answer to #848. "Has the bot
// finished?" was previously a sleep long enough to probably be true,
// and a probably that fails on a loaded machine is a flake. Nothing
// else observable says it: a room sequence standing still means only
// that nothing has committed YET, and a runner that is mid-decision
// looks exactly like one that has stopped. The runner knows, so it
// says so.
//
// "No wake already pending" is asked of the wake channel HERE, at the
// moment of the call, and that is #924. The flag alone was set from
// `len(wake) == 0` as the loop parked, so a commit landing one
// instruction later left a runner that reported itself idle with a
// wake sitting in the channel — parked between waking and dispatching,
// which reads exactly like parked with nothing to do. The window is a
// scheduler quantum wide on a single-CPU machine, which is why it was
// a CI flake and not a local one.
//
// Idle is still a fact about this instant. A commit from another seat
// can wake the runner immediately afterwards, which is a bot with new
// work rather than a bot that lied — so a test that needs a table to
// have STOPPED asks every runner at it, and asks the game what it is
// holding, in the same wait.
func (r *Runner) Idle() bool {
	select {
	case <-r.done:
		return true
	default:
	}
	r.idleMu.Lock()
	defer r.idleMu.Unlock()
	// wake is installed by Start, so it is never nil here; idle is
	// false until the loop parks for the first time.
	return r.idle && len(r.wake) == 0
}

func (r *Runner) setIdle(v bool) {
	r.idleMu.Lock()
	r.idle = v
	r.idleMu.Unlock()
}

// Seat is the seat this runner plays.
func (r *Runner) Seat() uuid.UUID { return r.seat }

// OwedFor is how long this seat has had a legal move to make and made
// none, as of now: zero while it owes nothing (no legal move, a
// decline, or a move just applied) and for a runner that has exited.
// A seat stuck mid-decision (a hung model call), one that ran out of
// answers (#544) and one holding for the loop breaker all keep owing,
// so the figure growing is the sign of a wedged bot (the monitoring
// gauge cmdctrl_bot_seat_owed_seconds_max reads it).
func (r *Runner) OwedFor(now time.Time) time.Duration {
	select {
	case <-r.done:
		return 0
	default:
	}
	since := r.owedSince.Load()
	if since == 0 {
		return 0
	}
	return max(0, now.Sub(time.Unix(0, since)))
}

// markOwed notes that the seat has a legal move to make, keeping the
// earlier time if it already owed.
func (r *Runner) markOwed() { r.owedSince.CompareAndSwap(0, time.Now().UnixNano()) }

// clearOwed notes that nothing is owed: progress was made, or nothing
// is waiting on this seat.
func (r *Runner) clearOwed() { r.owedSince.Store(0) }

// PolicyName is the name of the policy actually driving this seat —
// "random", "heuristic", "assisted", "strong".
//
// It exists because the one bug this layer cannot otherwise show you
// is a seat whose tier and whose policy disagree: a seat labelled
// `heuristic` that is quietly running the random policy plays every
// window, commits every move, and looks from the table exactly like a
// bad bot. Nothing in the protocol carries the difference, so the
// only way to assert it is to ask the runner.
func (r *Runner) PolicyName() string { return r.policy.Name() }

// Stats snapshots the counters.
func (r *Runner) Stats() Stats {
	r.rejMu.Lock()
	rej := append([]Rejection(nil), r.rejections...)
	r.rejMu.Unlock()
	return Stats{
		Decisions:      r.decisions.Load(),
		Applied:        r.applied.Load(),
		Rejected:       r.rejected.Load(),
		Fallbacks:      r.fallbacks.Load(),
		Passes:         r.passes.Load(),
		Improvisations: r.improvisations.Load(),
		ImprovRefused:  r.improvRefused.Load(),
		Rejections:     rej,
		Latency:        PercentilesOf(r.latencySnapshot()),
		Spend:          r.spend(),
	}
}

// spend asks the policy what this seat has cost so far, through the
// wrapper chain — the shipped model tiers implement Spender on the
// funnel itself, but a seat wrapped by a harness or a test must not
// stop reporting. That is #1060's hole, one interface later, and the
// reason every lookup in this package goes through Capability.
//
// A policy that cannot reach a model is not a Spender and contributes
// a zero Spend, which is what a `random` or `heuristic` seat costs.
func (r *Runner) spend() Spend {
	sp, ok := Capability[Spender](r.policy)
	if !ok {
		return Spend{}
	}
	return sp.Spend()
}

func (r *Runner) recordRejection(mv legal.Move, err error) {
	r.rejected.Add(1)
	r.rejMu.Lock()
	defer r.rejMu.Unlock()
	r.rejections = append(r.rejections, Rejection{Type: mv.Type, Label: mv.Label, Err: err})
	if len(r.rejections) > rejectionsKept {
		r.rejections = r.rejections[len(r.rejections)-rejectionsKept:]
	}
}

// loop takes the wake channel and its unsubscribe from Start, which
// subscribed before it returned — see Start for why the subscription
// may not happen here.
func (r *Runner) loop(ctx context.Context, wake <-chan struct{}, unsubscribe func()) {
	defer close(r.done)
	defer unsubscribe()
	if !r.stepContained(ctx) {
		return
	}
	for {
		// Parked. A wake already sitting in the channel is work in
		// hand — the select below takes it without blocking — so it is
		// not idleness, and Idle must not report it as such. Idle asks
		// the channel itself, so this only has to say "parked": the
		// answer then stays right for a wake that arrives after this
		// line rather than before it (#924).
		r.setIdle(true)
		select {
		case <-ctx.Done():
			return
		case <-wake:
			r.setIdle(false)
			if !r.stepContained(ctx) {
				return
			}
		}
	}
}

// step acts for as long as the seat has a decision, up to
// MaxActionsPerWake. Returns false when the runner should exit (the
// game is over or ctx is done).
func (r *Runner) step(ctx context.Context) bool {
	rejects := 0
	for n := 0; n < r.cfg.MaxActionsPerWake; n++ {
		if ctx.Err() != nil || r.room.ClosedByPanic() {
			return false
		}
		if r.room.Game.CurrentState() != game.StateActive {
			return false
		}
		// ADR 0119 §2: note the stack on every commit this seat is
		// woken for, whether or not it has a decision, so a hold is
		// measured from the commit that put the item there.
		stackHold := r.stackHoldNow()
		r.noteStack(stackHold, time.Now())
		// #687 / #1013: the policy may order the enumerator's target
		// expansion and price the cards a cost would eat, and both are
		// reads of the seat's own view — so for a policy with either
		// opinion the view is built before the ordered enumeration and
		// reused for the decision below — once the seat is known to
		// have a decision at all (#1261). A policy with neither pays
		// for nothing:
		// enumerationOrder answers a zero Options without touching the
		// projection, and the enumeration is byte-identical to what it
		// was.
		started := time.Now()
		// Read once per decision window and reused by everything below
		// that paces this window (improvise, decide, the post-decision
		// hold) — see pacingNow. A table settings change mid-game is
		// therefore live on this seat's very next window, not cached
		// from Start.
		minThink, maxThink := r.pacingNow()
		// #1261: whether the seat has a decision at all is asked
		// BEFORE the view is built. Every commit wakes every seat, and
		// most seats at a four-player table have nothing to do on most
		// commits — no priority, no prompt, no declaration — so
		// building the ordering view first meant a full projection per
		// seat per commit, for a move list that came back empty. That
		// was most of a heuristic table's CPU, and the nightly's
		// twenty-game gate paid it on every one of ~2,500 commits.
		//
		// The zero-Options enumeration answers the same "is there
		// anything?" question the ordered one does: an ordering hook
		// ranks candidates and never adds or removes one (legal's
		// TargetOrder / CostFuelOrder contract), so an empty list here
		// is an empty list there. A policy with no hooks keeps this
		// list and pays for no second enumeration.
		moves := r.enumerate(func() []legal.Move { return legal.EnumerateFor(r.room.Game, r.seat) })
		if len(moves) == 0 {
			r.clearOwed()
			return true
		}
		r.markOwed()
		// ADR 0167 §7: the moves for a seat whose turn this bot is
		// playing go to controlledTurnPolicy first. It never declines,
		// so a decline of the seat's own below cannot leave the
		// controlled seat's decision waiting.
		own, controlled := splitControlledTurnMoves(r.room.Game, r.seat, moves)
		if len(controlled) > 0 {
			ok, applied := r.playControlledTurn(ctx, controlled, started, minThink)
			if !ok {
				return false
			}
			if applied {
				rejects = 0
				r.clearOwed()
				continue
			}
			rejects++
			if rejects >= r.cfg.MaxConsecutiveRejects {
				return true
			}
			continue
		}
		moves = own
		// #4154: the active player's half of an attack declaration
		// another player chose is decided by attackTargetsPolicy, never
		// by the seat's own (attack_targets.go).
		if r.room.Game.AttackTargetsOwedBy(r.seat) {
			ok, applied := r.playWith(ctx, attackTargetsPolicy{inner: r.policy}, moves, started, minThink)
			if !ok {
				return false
			}
			if applied {
				rejects = 0
				r.clearOwed()
				continue
			}
			rejects++
			if rejects >= r.cfg.MaxConsecutiveRejects {
				return true
			}
			continue
		}
		opts, ordering := r.enumerationOrder()
		if ordering.View.ID != "" {
			// The policy ordered the expansion, so the list it decides
			// over is the ordered one — enumerated after the view it
			// was ordered from, exactly as before.
			moves, _ = splitControlledTurnMoves(r.room.Game, r.seat,
				r.enumerate(func() []legal.Move { return legal.EnumerateForWithOptions(r.room.Game, r.seat, opts) }))
			if len(moves) == 0 {
				r.clearOwed()
				return true
			}
		}
		// The seat's own decklist, once (own_deck.go, ADR 0247 §1).
		r.giveOwnDeck()
		// The decision, with the policy's view built from the seat's
		// filtered projection only.
		in := Input{
			View:  ordering.View,
			Seat:  r.seat,
			Moves: moves,
		}
		if in.View.ID == "" && r.needsView() {
			in.View = r.room.ViewFor(r.seat.String())
		}
		if r.concede(ctx, in) {
			return false
		}
		// Improvisation comes before the decision, because it is what
		// a policy does INSTEAD of taking an offered move: the line it
		// wants needs an effect the catalog cannot execute. The bundle
		// moved the board, so re-enumerate rather than deciding
		// against a stale move list. Bounded by MaxActionsPerWake like
		// everything else in this loop.
		if r.improvise(ctx, in, started, minThink, maxThink) {
			r.clearOwed()
			continue
		}
		out := r.decide(ctx, in, maxThink)
		idx, reason := out.index, out.reason
		if idx == Decline {
			// The policy wants nothing from this window and does not
			// hold priority (decide turns a decline into a pass when
			// one is on offer), so nothing is waiting on us. Sleep
			// until the next commit.
			r.clearOwed()
			r.log.Debug("bot declines", "reason", reason)
			r.observe(in, out, nil, 0, false, nil)
			return true
		}
		if rejects >= r.cfg.MaxConsecutiveRejects {
			// The board keeps changing under us, or the engine will
			// not take the answer the policy keeps choosing. Stop
			// guessing: yield priority if we can, and otherwise take
			// an answer the engine cannot refuse.
			//
			// The second branch is the one that matters. A seat that
			// owes a pending choice is offered that choice's answers
			// and nothing else, so there is no pass here — and
			// returning meant sleeping with the prompt still open,
			// which holds the whole table until someone takes the
			// seat by hand (#544). A suboptimal legal answer, a
			// search's "fail to find", is not a good move. It is a
			// move, and the game continues.
			fi, freason, forced := forcedAnswer(moves)
			out.forced = forced
			switch forced {
			case ForcedAlwaysLegal:
				r.log.Warn("bot forced onto the always-legal answer",
					"move", moves[fi].Label, "rejects", rejects)
			case ForcedNoLegalAnswer:
				// Nothing left to play: no pass, no unconditional
				// answer, and the policy's picks keep bouncing. The
				// seat puts the window down, which is #544's shape,
				// so it is reported rather than only returned.
				r.log.Warn("bot has run out of answers and is leaving the window open",
					"rejects", rejects, "moves", len(moves))
				r.observe(in, out, nil, 0, false, nil)
				return true
			}
			idx, reason = fi, freason
			out.index, out.reason = idx, reason
		}
		mv := moves[idx]
		if out.fallback == "" && out.forced == "" && idx == out.decision.Index {
			// #8821 (plan_keep.go): the same cast, paid from sources that
			// leave the plan's next one payable.
			mv = r.repaid(mv, opts, out.decision.KeepPrices, out.decision.FloatFor)
		}
		// #628, CR 732: the engine has flagged a trigger loop, so
		// automatic passing is suspended for the whole table. A bot's
		// pass is as automatic as a browser's autopass toggle, so the
		// seat holds instead of feeding the loop another iteration.
		// The runner is edge-triggered on room commits, so holding
		// here costs nothing: nothing commits until somebody makes a
		// real decision, and the game state carries the notice saying
		// which ability and how many times. A non-pass move is still
		// played — and playing one clears the notice like any other
		// decision, which is how a bot-only table gets moving again
		// when it has something else to do.
		//
		// #2506, CR 732.4: a notice the engine marked mandatory is the
		// exception. That loop repeats unchanged and nothing anybody
		// passes can make it worse; nobody has to break it (CR 732.5),
		// and if every seat passes it round once more the game is a
		// draw. Holding would leave a bot-only table at rest instead.
		if mv.Kind == legal.KindPass && r.room.Game.PassFeedsLoop() {
			r.log.Warn("bot holding: automatic passing is suspended by the loop breaker (CR 732)")
			r.observe(in, out, &mv, 0, false, nil)
			return true
		}
		// #810, the other shape of the same runaway. A trigger loop
		// runs itself and the breaker stops it by suspending automatic
		// PASSES. An activation loop is fed one activation at a time,
		// so the move that keeps it turning is not a pass and the line
		// above never sees it — a bot handed a free, repeatable
		// ability took it until the wall clock ran out. A bot's
		// activation of the permanent the notice names is as automatic
		// as its pass, so it holds on that too, and holds on nothing
		// else: any other move is progress and clears the notice like
		// any other decision.
		//
		// The notice names a permanent and one of its abilities; this
		// matches on the permanent. Holding a second ability of the
		// same source for as long as the notice stands is the
		// conservative direction — the notice means "stop feeding this
		// card" — and it costs a bot nothing it could not do on the
		// next turn.
		//
		// #6761: holding is only half of it when the pass is open. An
		// activation loop's notice does not hold passes (PassFeedsLoop),
		// and a seat whose policy keeps choosing the held activation
		// would otherwise sit on it for ever, since the runner wakes
		// only on a commit. So the seat passes in its place: the stack
		// resolves and the turn goes on, which is the stop the loop's
		// controller already answered.
		if mv.Kind == legal.KindActivate {
			if n := r.room.Game.CurrentLoopNotice(); n != nil && n.Source == mv.Source {
				pi := -1
				if !r.room.Game.PassFeedsLoop() {
					pi = PassIndex(moves)
				}
				if pi < 0 {
					r.log.Warn("bot holding: the loop breaker named this permanent's ability (CR 732)",
						"move", mv.Label, "ability", n.Label, "count", n.Count)
					r.observe(in, out, &mv, 0, false, nil)
					return true
				}
				r.log.Warn("bot passing instead: the loop breaker named this permanent's ability (CR 732)",
					"move", mv.Label, "ability", n.Label, "count", n.Count)
				idx, mv = pi, moves[pi]
				out.index = idx
			}
		}
		// #2898: a seat whose only legal move is to pass has nothing to
		// think about, so MinThink (which exists so a choice does not
		// look precognitive) is skipped. The stack hold below is a
		// different wait, for the people reading another seat's item
		// (ADR 0119 §2), and still applies.
		r.pace(ctx, started, r.thinkFor(mv, moves, minThink))
		if mv.Kind == legal.KindPass && stackHold > 0 && !r.holdForStack(ctx, stackHold) {
			// The top of the stack changed while this seat waited, so
			// the pass was decided on a frame that is gone. Report the
			// window and decide again on the new one.
			out.forced = ForcedStackChanged
			r.observe(in, out, &mv, 0, false, nil)
			continue
		}
		if mv.Kind == legal.KindPass && r.cfg.BlockGrace > 0 {
			// A view-blind seat decided without one (#1261), so the
			// block-grace check builds its own; it only reads the
			// frame when there is a grace to hold for.
			view := in.View
			if view.ID == "" {
				view = r.room.ViewFor(r.seat.String())
			}
			if r.shouldHoldForBlockers(view) {
				r.holdForBlockers(ctx)
			}
		}
		if ctx.Err() != nil {
			// The decision was made and paid for; the pacing hold
			// outlived the runner. Report the window rather than
			// dropping it, so "one event per window the policy
			// decided in" holds even on the way out.
			out.forced = ForcedCancelled
			r.observe(in, out, &mv, 0, false, nil)
			return false
		}

		// Asked first: applying the answer closes the prompt.
		secret := r.answersInSecret(mv)
		view, seq, err := r.apply(actions.Action{
			Type:   actions.Type(mv.Type),
			Player: mv.Player,
			Caller: r.seat,
			Params: mv.Params,
		})
		if err != nil {
			rejects++
			r.recordRejection(mv, err)
			r.log.Warn("bot move rejected", "move", mv.Label, "type", mv.Type, "err", err)
			r.observe(in, out, &mv, 0, false, err)
			continue
		}
		rejects = 0
		r.clearOwed()
		r.applied.Add(1)
		r.observe(in, out, &mv, seq, true, nil)
		if mv.Kind == legal.KindPass {
			r.passes.Add(1)
		} else if !secret {
			r.narrate(mv.Label, reason)
		}
		r.log.Debug("bot move", "move", mv.Label, "reason", reason, "seq", seq)
		if r.bc != nil {
			r.bc.BroadcastState(r.room.ID(), seq, view)
		}
	}
	return true
}

// viewBlind is implemented by a policy whose Decide never reads
// Input.View — RandomPolicy, which picks an index and nothing else.
//
// Unexported, so only a policy in this package can make the claim,
// and asserted on the runner's OUTERMOST policy only, never through
// Capability: a wrapper around a blind policy may read the view
// itself (a model tier, an announcer), and Capability's unwrapping
// would find the inner claim and starve the wrapper. A wrapper hides
// the marker, which is the safe direction — the view gets built.
type viewBlind interface {
	decidesWithoutView()
}

// needsView reports whether this decision window must build the
// seat's view before deciding (#1261). Only a blind policy with
// nothing else reading the frame skips it: an Observer receives the
// whole Input, and a Conceder or Improviser reads the view to decide
// whether to act at all.
//
// It is worth a named rule because the view is the expensive half of
// a window. A random seat decided every priority window on a frame it
// never looked at, and on a four-random-bot table that was one full
// projection per commit on the critical path, beside the one the room
// builds to broadcast the commit — most of the nightly soak's runtime.
func (r *Runner) needsView() bool {
	if _, blind := r.policy.(viewBlind); !blind {
		return true
	}
	if r.cfg.Observer != nil {
		return true
	}
	if _, ok := Capability[Conceder](r.policy); ok {
		return true
	}
	if _, ok := Capability[Improviser](r.policy); ok {
		return true
	}
	return false
}

// outcome is what one call to decide produced: the index the runner
// will dispatch, and everything an observer needs to say why.
//
// It is a struct rather than the old (int, string) pair because the
// pair could not distinguish "the policy chose the pass" from "the
// policy timed out and the runner took the pass", and those are
// opposite facts about a bot seat. The reason string said so in
// English, which is not a thing a report can count.
type outcome struct {
	// index is the move to dispatch, or Decline.
	index int
	// reason is the free text that reaches the log and the table.
	reason string
	// fallback is the runner's own fallback cause, empty when the
	// policy's answer was taken as given.
	fallback string
	// forced is what the runner did instead of dispatching that
	// answer, empty when it dispatched it. Independent of fallback:
	// a window that timed out AND then had its fallback pass rejected
	// into the always-legal answer sets both.
	forced string
	// decision and err are exactly what the policy returned.
	decision Decision
	err      error
	// traced says whether trace came from the policy.
	traced bool
	trace  Trace
	// latency is the whole Decide call, deadline included.
	latency time.Duration
}

// decide runs the policy under the maxThink deadline (this window's
// pacingNow, not necessarily r.cfg.MaxThink) and maps any failure —
// error, timeout, out-of-range index — to the fallback move.
func (r *Runner) decide(ctx context.Context, in Input, maxThink time.Duration) outcome {
	dctx, cancel := context.WithTimeout(ctx, maxThink)
	defer cancel()
	dctx, noted := WithLayerNote(dctx)

	started := time.Now()
	var (
		d   Decision
		tr  Trace
		err error
	)
	traced := false
	firstTurn := -1
	if r.cfg.FirstTurnTo != nil {
		firstTurn = FirstTurnIndex(in.Moves, *r.cfg.FirstTurnTo)
	}
	// A Tracer answers the window AND shows its working. Nothing else
	// changes: DecideTraced returns what Decide would have, so this
	// is the same decision with the prompt, the reply and the
	// heuristic's ranking attached.
	if firstTurn >= 0 {
		// ADR 0125 §5.2: the practice bot that won the opening roll
		// hands the first turn to the player. The window is answered
		// here, ahead of the policy, and goes on through the ordinary
		// path below: the same pacing, the same dispatch, the same
		// observer.
		NoteLayer(dctx, metrics.BotLayerA)
		d = Decision{Index: firstTurn, Reason: "hand the first turn to the player"}
		tr = Trace{Layer: metrics.BotLayerA, Rule: RuleFirstTurnTo, HeuristicIndex: Decline}
	} else if t, ok := Capability[Tracer](r.policy); ok && r.cfg.Observer != nil {
		err = r.askPolicy(func() (err error) {
			d, tr, err = t.DecideTraced(dctx, in)
			return err
		})
		traced = true
	} else {
		err = r.askPolicy(func() (err error) {
			d, err = r.policy.Decide(dctx, in)
			return err
		})
		tr = Trace{HeuristicIndex: Decline}
		if _, isRandom := r.policy.(*RandomPolicy); isRandom {
			tr.Layer = TraceLayerRandom
		}
	}
	out := outcome{decision: d, err: err, traced: traced, trace: tr, latency: time.Since(started)}
	r.observeLatency(out.latency)
	r.postNotice()
	// ADR 0123 §3: the bot totals, counted here beside this runner's
	// own counters. One decision when r.decisions moves, one fallback
	// when the window ends with a runner fallback cause.
	tier := metrics.BotTierLabel(r.policy.Name())
	metrics.ObserveBotDecision(tier, out.latency)
	defer func() {
		if out.fallback != "" {
			metrics.RecordRunnerFallback(tier, out.fallback)
		}
	}()
	countDecision := func() {
		r.decisions.Add(1)
		metrics.RecordBotDecision(tier, decisionLayer(noted(), out))
	}

	switch {
	case err != nil:
		r.log.Warn("policy failed; falling back", "err", err)
		out.fallback = FallbackPolicyError
		// A deadline miss is a different operational problem from a
		// policy that threw, and on a self-hosted model it is the
		// likely one. Both fall back the same way; only the label
		// differs, and the label is what a report counts.
		if errors.Is(err, context.DeadlineExceeded) {
			out.fallback = FallbackTimeout
		}
	case d.Index == Decline:
		// A decline from a seat that holds priority would stall the
		// table, so it becomes the pass it was standing in for.
		countDecision()
		if pi := PassIndex(in.Moves); pi >= 0 {
			out.index, out.reason, out.fallback = pi, "decline → pass", FallbackDeclinePass
			return out
		}
		// #1571: no pass, but an answer the enumerator promises the
		// engine will take. That is a declaration this seat owes with
		// priority in hand — an attack a CR 508.1d requirement asks
		// for — and a decline would sleep holding the table. #1597:
		// the same for a defending player's blocks a CR 509.1c
		// requirement asks for, offered as one AlwaysLegal move. #1501:
		// and for a defender with only ordinary block moves, whose
		// always-legal answer is finish_blocks — priority is parked
		// while it declares, so a decline that slept would hold the
		// table with no pass for anyone.
		if si := SafeIndex(in.Moves); si >= 0 {
			out.index, out.reason, out.fallback = si, "decline → always-legal answer", FallbackDeclineAlwaysLegal
			return out
		}
		out.index, out.reason = Decline, d.Reason
		return out
	case d.Index < 0 || d.Index >= len(in.Moves):
		r.log.Warn("policy returned an out-of-range move; falling back", "index", d.Index, "moves", len(in.Moves))
		out.fallback = FallbackOutOfRange
	default:
		countDecision()
		out.index, out.reason = d.Index, d.Reason
		return out
	}
	r.fallbacks.Add(1)
	if pi := PassIndex(in.Moves); pi >= 0 {
		out.index, out.reason = pi, "fallback: pass"
		return out
	}
	out.index, out.reason = 0, "fallback: first legal move"
	return out
}

// decisionLayer is the layer label of one decision: what a policy
// noted (NoteLayer), else what its trace says, else B. The model funnel
// and the rules filter note theirs and the random policy notes
// "random"; the heuristic notes nothing and is Layer B.
func decisionLayer(noted string, out outcome) string {
	if metrics.IsBotLayer(noted) {
		return noted
	}
	if out.traced && metrics.IsBotLayer(out.trace.Layer) {
		return out.trace.Layer
	}
	return metrics.BotLayerB
}

// forcedAnswer is what the runner takes when the policy's choices
// have been refused MaxConsecutiveRejects times in a row: yield
// priority if that is on offer, otherwise take the answer the engine
// cannot refuse, otherwise admit there is nothing.
//
// It is its own function because the third case is the one that
// matters and the hardest to reach: it needs an enumerator and an
// engine that disagree, in a window with no pass and no unconditional
// answer, which is #544's shape and is not constructible from a real
// game in a test. Splitting it out makes the rule checkable on a move
// list rather than only on a table.
//
// Returns the index to dispatch (Decline when there is none), the
// reason for the log, and the Forced cause.
func forcedAnswer(moves []legal.Move) (int, string, string) {
	if pi := PassIndex(moves); pi >= 0 {
		return pi, "forced pass after repeated rejections", ForcedPass
	}
	if si := SafeIndex(moves); si >= 0 {
		return si, "forced always-legal answer after repeated rejections", ForcedAlwaysLegal
	}
	return Decline, "no legal answer left after repeated rejections", ForcedNoLegalAnswer
}

// observe emits one DecisionEvent. mv is the move that was
// dispatched, nil when none was.
func (r *Runner) observe(in Input, out outcome, mv *legal.Move, seq uint64, applied bool, rejectErr error) {
	obs := r.cfg.Observer
	if obs == nil {
		return
	}
	ev := DecisionEvent{
		Game:        r.room.ID(),
		Seat:        r.seat,
		Policy:      r.policy.Name(),
		Seq:         seq,
		Input:       in,
		Traced:      out.traced,
		Trace:       out.trace,
		Decision:    out.decision,
		DecisionErr: out.err,
		Fallback:    out.fallback,
		Forced:      out.forced,
		Index:       out.index,
		Reason:      out.reason,
		Latency:     out.latency,
		Applied:     applied,
		RejectErr:   rejectErr,
	}
	if mv != nil {
		ev.Label = mv.Label
		ev.Params = mv.Params
	}
	obs.Observe(ev)
}

// pacingNow is this decision window's MinThink and MaxThink: the
// table's BotPace preset when Config.FollowTablePace is on and the
// game has one, otherwise r.cfg's own values exactly as configured.
//
// It is read fresh on every call — via TableSettingsSnapshot, an
// RLock-only read safe to take from the runner's own goroutine
// without holding any lock this package must not hold — rather than
// cached at Start, so a table settings change mid-game takes effect
// on this seat's very next decision (ADR 0075 §2.2).
//
// An empty BotPace (a game whose settings were never defaulted, or a
// value this package does not recognise) is "unset" and leaves
// r.cfg's values untouched — today's behaviour. A recognised preset
// never shortens the tier's own hard deadline: MaxThink is the
// larger of the preset's and r.cfg.MaxThink, which is set at Start to
// the tier's configured deadline (5s for strong). So a "fast" table
// still gives a model-backed seat its full budget, and only "slow"
// lengthens it further.
func (r *Runner) pacingNow() (minThink, maxThink time.Duration) {
	minThink, maxThink = r.cfg.MinThink, r.cfg.MaxThink
	if !r.cfg.FollowTablePace {
		return
	}
	preset, ok := botPacePresets[r.paceNow()]
	if !ok {
		return
	}
	minThink = preset.Min
	maxThink = preset.Max
	if r.cfg.MaxThink > maxThink {
		maxThink = r.cfg.MaxThink
	}
	return
}

// stackHoldNow is this decision window's stack hold (ADR 0119 §2): the
// table's BotPace preset's StackHold when Config.FollowTablePace is on,
// and zero otherwise. Zero for every hand-built test Config and every
// stepped runner (NewStepped turns FollowTablePace off), so tests,
// arenas and the soak keep their speed. Read fresh, like pacingNow, so
// a host's change is live on the next window.
func (r *Runner) stackHoldNow() time.Duration {
	if !r.cfg.FollowTablePace || r.stepped {
		return 0
	}
	preset, ok := botPacePresets[r.paceNow()]
	if !ok {
		return 0
	}
	return preset.StackHold
}

// paceNow is the pace this decision window follows: the table's own
// BotPace, or game.BotPaceFast while the room plays a game left to its
// bots out (ADR 0211 §2, owner decision 2: Room.PlayingOut). The
// play-out never touches the table's settings, so the pace the people
// chose comes back the moment one of them connects.
func (r *Runner) paceNow() game.BotPace {
	if r.room.PlayingOut() {
		return game.BotPaceFast
	}
	return r.room.Game.TableSettingsSnapshot().BotPace
}

// noteStack records when this runner first saw each item on the stack
// and forgets the items that have left. With no hold it keeps nothing.
func (r *Runner) noteStack(hold time.Duration, now time.Time) {
	if hold <= 0 {
		r.stackSeen = nil
		return
	}
	r.noteStackPresence(r.room.Game.StackPresenceSnapshot(), now)
}

func (r *Runner) noteStackPresence(p game.StackPresence, now time.Time) {
	next := make(map[uuid.UUID]time.Time, len(p.Items))
	for _, id := range p.Items {
		if at, ok := r.stackSeen[id]; ok {
			next[id] = at
		} else {
			next[id] = now
		}
	}
	r.stackSeen = next
}

// holdForStack holds this seat's pass while the top of the stack is
// another seat's item that has been there for less than hold, measured
// from the commit at which this runner first saw it (ADR 0119 §2). It
// re-reads the stack every stackHoldPoll and returns false if the top
// item changed while it waited, so the caller re-enumerates instead of
// sending a pass decided on the old frame. It returns true when the
// pass may go: the hold is over, there is nothing to hold for, or ctx
// ended (the caller checks ctx next).
//
// Every seat measures from about the same moment, so a table of bots
// holds once, not once per seat (CR 117.4: the item resolves when every
// seat has passed in succession).
func (r *Runner) holdForStack(ctx context.Context, hold time.Duration) bool {
	p := r.room.Game.StackPresenceSnapshot()
	r.noteStackPresence(p, time.Now())
	top := p.Top
	if top == uuid.Nil || p.TopController == r.seat {
		return true
	}
	deadline := r.stackSeen[top].Add(hold)
	for ctx.Err() == nil {
		left := time.Until(deadline)
		if left <= 0 {
			return true
		}
		r.hold(ctx, min(left, stackHoldPoll))
		if r.stackHoldPolled != nil {
			r.stackHoldPolled()
		}
		p = r.room.Game.StackPresenceSnapshot()
		r.noteStackPresence(p, time.Now())
		if p.Top != top {
			return false
		}
	}
	return true
}

// onlyPass reports whether pass is the seat's one legal move: nothing
// to decide, so no reason to look like it is deciding (#2898).
func onlyPass(moves []legal.Move) bool {
	return len(moves) == 1 && moves[0].Kind == legal.KindPass
}

// quickPass is the longest a bot waits before choosing to do nothing
// when there is nothing to watch and a person is waiting on the table. It
// is not zero because the wait is also what spreads a table's work out
// (ADR 0148's caps are measured with it).
const quickPass = 250 * time.Millisecond

// thinkFor is how long mv takes to send at a table whose think time is
// minThink. A pass that is the seat's one legal move takes none (#2898),
// and a choice to do nothing with an empty stack and no attack to watch
// takes quickPass at most (#8944, ADR 0075's 2026-12-27 amendment):
// three bots thinking in turn before doing nothing made every empty step
// of a person's own turn seconds long. A table with no person left in the
// game has nobody to hurry for and keeps its pace.
func (r *Runner) thinkFor(mv legal.Move, moves []legal.Move, minThink time.Duration) time.Duration {
	switch {
	case onlyPass(moves):
		return 0
	case mv.Kind == legal.KindPass && r.room.Game.NothingToWatch() && r.room.Game.PersonPlaying():
		return min(minThink, quickPass)
	}
	return minThink
}

// pace holds the runner so the decision takes at least minThink of
// wall-clock, measured from when enumeration began.
func (r *Runner) pace(ctx context.Context, started time.Time, minThink time.Duration) {
	if minThink <= 0 {
		return
	}
	r.hold(ctx, minThink-time.Since(started))
}

func (r *Runner) hold(ctx context.Context, d time.Duration) {
	if d <= 0 {
		return
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
	case <-t.C:
	}
}

// holdForBlockers waits up to BlockGrace, re-checking every 100ms so
// the pass goes through as soon as every defender has finished
// declaring blockers (#1279) or run out of blocks.
func (r *Runner) holdForBlockers(ctx context.Context) {
	deadline := time.Now().Add(r.cfg.BlockGrace)
	for time.Now().Before(deadline) && ctx.Err() == nil {
		r.hold(ctx, 100*time.Millisecond)
		if !r.shouldHoldForBlockers(r.room.ViewFor(r.seat.String())) {
			return
		}
	}
}

// shouldHoldForBlockers reports whether this seat should hold its pass
// because a defending seat is still DECLARING blockers: this seat is
// an active player (each teammate is on a team's shared turn, CR
// 805.4a), the cursor is in declare_blockers, and some other
// seat is listed in the turn cursor's block_decision_seats.
//
// #1279 moved this onto the engine's completion signal. That list is
// the defenders whose block declaration is still PENDING and who have a
// legal block to make, so the hold ends the moment every such defender
// has finished — sent finish_blocks, passed, or run out of blocks —
// rather than, as before, holding for the whole grace while a defender
// who had already chosen kept an untapped creature at home. The grace
// is a courtesy now, not a correctness guard: a pass from here no
// longer ends the step before a defender blocks, because the engine
// returns priority to the active player once the last declaration
// completes (block_completion.go). What it still buys is the active
// player's window AFTER the declaration without a full extra round of
// passes — the window ninjutsu is activated in.
func (r *Runner) shouldHoldForBlockers(view protocol.GameView) bool {
	if r.cfg.BlockGrace <= 0 || view.Turn.Step != string(game.StepDeclareBlockers) {
		return false
	}
	as := view.Turn.ActiveSeat
	if as < 0 || as >= len(view.Seats) {
		return false
	}
	active := false
	for i := range view.Seats {
		active = active || view.Seats[i].ID == r.seat.String() && view.TakesTurnOf(i, as)
	}
	if !active {
		return false
	}
	for _, idx := range view.Turn.BlockDecisionSeats {
		if idx < 0 || idx >= len(view.Seats) {
			continue
		}
		seat := view.Seats[idx]
		if seat.ID == r.seat.String() || seat.Eliminated {
			continue
		}
		return true
	}
	return false
}

// apply dispatches one of this seat's actions through the room. An
// action actions.MintsNoUndo names — the opening roll's verbs, and
// anything while the roll is open (ADR 0121 §3) — goes through
// Room.ApplyExternal and leaves no undo entry, exactly as the hub
// routes a person's.
func (r *Runner) apply(a actions.Action) (protocol.GameView, uint64, error) {
	fn := func() error { return actions.Dispatch(r.room.Game, a) }
	tag := ws.ActionTag{Type: a.Type, Actor: r.seat}
	if actions.MintsNoUndo(r.room.Game, a.Type) {
		return r.room.ApplyExternalAction(tag, fn)
	}
	return r.room.ApplyAction(tag, fn)
}
