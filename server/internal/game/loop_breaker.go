package game

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"
	"strings"

	"github.com/google/uuid"
)

// loop_breaker.go — the CR 732 shortcut, engine side (#628).
//
// Replacement loops are capped (ErrReplacementIterationExceeded).
// Trigger loops were not. A triggered ability goes on the stack and
// resolves once every player has passed in succession, so the server
// does one bounded unit of work per pass and never blocks — but two
// "whenever a creature enters, create a token" permanents trigger
// each other forever, at whatever speed the table passes. With
// autopass on for every seat that is a tight client-driven loop:
// pass → resolve → broadcast → autopass → pass, until somebody
// notices and turns autopass off. The game never ends.
//
// CR 732 is the paper answer. Players take a shortcut: the loop's
// controller says how many more times it happens and the table skips
// straight there, and a mandatory loop nobody can stop is a draw
// (CR 732.4). Both halves need a player to SAY something, so the
// engine's job is to hand priority back to the humans with the
// loop's trigger still on the stack — not to stop the game, not to
// refuse the pass.
//
// So this file notices, says so, and — since #804 — asks the one
// question CR 732 says the controller gets to answer. The shortcut
// half is at the bottom of the file; the detection half is here.
//
//   - Detection is the count already on TurnTally. Resolved counts
//     every stack item that resolved this turn keyed by
//     TallyKey(source, label); LoopRun is the same count restarted
//     at each player decision. loopSuspectedLocked is the whole
//     rule, and it is the only place the threshold is read.
//   - The notice is Game.LoopNotice plus one EventLoopSuspected.
//     While it is set, AUTOMATIC passing is suspended: the client's
//     autopass toggle stops firing (client/src/lib/priority.ts) and
//     a bot runner holds rather than dispatch another pass
//     (internal/aiseat/runner.go). Every seat still holds priority
//     and every pass_priority the engine is handed still works — a
//     player who wants to watch the loop run clicks "next".
//   - notePlayerDecisionLocked clears both, and withdraws any
//     standing shortcut prompt. A decision is a cast, an activation,
//     an answered prompt, or an attack / block declaration; a bare
//     pass is not one, which is what keeps the notice up while the
//     loop is being stepped through by hand.
//
// Bots count as automatic, deliberately. A table of four bots
// spinning on a real loop is the same runaway as four browsers on
// autopass, and the same answer applies: the table stops with the
// notice in the game state saying which ability and how many times.
// A bot that has a real (non-pass) move may still play it, and doing
// so clears the notice like any other decision — so the breaker
// never wedges a table that still has something to do. A bot that
// controls the loop also answers the shortcut prompt: ten more
// iterations the first time it is asked in a turn, stop the second
// (internal/legal, docs/bot.md), so a bot-only table is bounded
// rather than merely stopped.
//
// See ADR 0055.

// DefaultLoopThreshold is how many times one triggered ability may
// resolve in a single turn, with no player decision in between,
// before the engine calls it a loop.
//
// 25 is the issue's number (#628) and it is chosen to be
// unreachable by accident rather than to be tight. It counts
// resolutions of ONE TallyKey — one ability of one permanent — in
// ONE turn: four upkeep triggers from four players are four
// different keys and never approach it, and the longest real
// aristocrats or storm turn recorded in the bot soaks does not put
// the same ability on the stack twenty-five times without its
// controller casting or activating something in between. A loop, by
// contrast, passes it on the second or third second of wall clock.
//
// #2450 found the exception: one event can trigger an ability dozens
// of times (CR 603.2c), and a wrath across a token board under Syr
// Konrad and Exquisite Blood got there in about nine deaths. That is
// handled by telling a draining batch from a loop (noteLoopWorkLocked),
// not by raising this number; the owner kept it at 25.
const DefaultLoopThreshold = 25

// LoopNotice is the engine's "this looks like a loop" flag: which
// ability, whose, and how many times it has resolved since the last
// player decision. Nil when nothing is suspected.
//
// Pure data, and it has to stay that way — it rides the undo clone
// and the persisted snapshot by value.
type LoopNotice struct {
	// Source is the permanent whose triggered ability is repeating.
	Source uuid.UUID `json:"source"`
	// Label is that ability's stack label, which by catalog
	// convention reads "<card> — <what happens>" and is what the
	// client puts in the banner.
	Label string `json:"label"`
	// Controller is the seat that controls the repeating ability —
	// the player CR 732 would have name the number of iterations.
	Controller uuid.UUID `json:"controller,omitempty"`
	// Count is how many times it has resolved in the current run. It
	// keeps rising if the table steps the loop on by hand; the
	// EventLoopSuspected breadcrumb is emitted once, when the notice
	// is first raised.
	Count int `json:"count"`
	// Mandatory says the loop is CR 732.4's: its last iteration was
	// all mandatory actions and gave the game back exactly as it found
	// it (noteLoopRepeatLocked). There is no shortcut to offer — no
	// number of iterations changes anything, and "stop here" is not a
	// choice anybody has — so no prompt is queued. Every seat still
	// gets priority; if the loop comes round once more, unchanged and
	// with nobody having broken it, the game is a draw (#2506).
	Mandatory bool `json:"mandatory,omitempty"`
	// Activated says the repeating ability is an activated one, fed
	// one activation at a time (#810's shape, TurnTally.LoopActivated)
	// rather than a trigger that runs itself. Passing priority cannot
	// feed such a loop, so a bot seat holds only the activation and
	// keeps passing (PassFeedsLoop, #6761). Absent on a notice from an
	// older snapshot, which reads as a trigger loop: the hold it had.
	Activated bool `json:"activated,omitempty"`
}

// loopThresholdLocked is the count this game trips at: the per-game
// override when set, DefaultLoopThreshold otherwise. Caller must
// hold g.mu.
func (g *Game) loopThresholdLocked() int {
	if g.LoopThreshold > 0 {
		return g.LoopThreshold
	}
	return DefaultLoopThreshold
}

// loopSuspectedLocked is the detector, and the only reader of the
// threshold: has the ability keyed by `key` resolved enough times
// in this turn, with no player decision in between, to be a loop?
//
// One function on purpose. Everything else in this file is
// bookkeeping around this question, and no other package asks it.
//
// Caller must hold g.mu.
func (g *Game) loopSuspectedLocked(key string) bool {
	// ADR 0193 §5: a replayed loop is a shortcut the whole table
	// agreed to, so the breaker sits out until it ends.
	if g.loopReplaying {
		return false
	}
	// ADR 0253: a mandatory loop the server saw will end runs through,
	// with everyone passing; it is not a loop to stop.
	if g.loopCycleRunningLocked() {
		return false
	}
	return g.TurnTally.LoopRun[key] >= g.loopThresholdLocked()
}

// noteResolutionForLoopLocked records one resolution of a stack item
// against the current run and raises the notice when that run
// crosses the threshold. Called from turnTallyListener on
// EventResolve, next to the Resolved bump it shares a key with.
//
// Caller must hold g.mu.
func (g *Game) noteResolutionForLoopLocked(ev Event, key string) {
	// ADR 0253: the cycle detector takes its beat first; it may end the
	// game in CR 104.4b's draw.
	g.noteLoopCycleLocked(ev)
	if g.State != StateActive || g.loopCycleOwnsLocked() {
		return
	}
	// #2450: a batch of triggers that is draining is not a loop.
	// Measured before this resolution is counted, so a key that
	// resolves at a new low starts its run again at one.
	g.noteLoopWorkLocked(ev)
	if g.TurnTally.LoopRun == nil {
		g.TurnTally.LoopRun = map[string]int{}
	}
	g.TurnTally.LoopRun[key]++
	// #2506, CR 732.4: did the iteration that just came round change
	// anything at all?
	repeated := g.noteLoopRepeatLocked(ev, key)
	if !g.loopSuspectedLocked(key) {
		return
	}
	// #804, CR 732. The loop's controller may already have said how
	// many more iterations they want, and while that number is being
	// counted down there is nothing to tell the table.
	spent, exhausted := g.spendLoopAllowanceLocked(key)
	switch {
	case spent && !exhausted:
		return
	case !spent && g.loopShortcutRunningLocked():
		// The other half of a loop running under a shortcut its
		// controller agreed to. A two-permanent loop is two keys and
		// one conversation: raising a notice for the half nobody was
		// asked about would stop the table short of the number they
		// named.
		return
	}
	if g.LoopNotice != nil {
		// A notice already stands, so the table has already been told
		// to stop passing automatically and there is nothing new to
		// say. Keep the count live for the banner when it is the same
		// ability, and leave the notice naming the ability that
		// tripped first when it is the loop's other half — a loop
		// between two permanents would otherwise raise a fresh notice
		// (and a fresh breadcrumb) on every single resolution.
		if g.LoopNotice.Source == ev.Source && g.LoopNotice.Label == ev.Label {
			g.LoopNotice.Count = g.TurnTally.LoopRun[key]
			g.noteMandatoryLoopLocked(ev, repeated)
		}
		return
	}
	g.LoopNotice = &LoopNotice{
		Source:     ev.Source,
		Label:      ev.Label,
		Controller: ev.Actor,
		Count:      g.TurnTally.LoopRun[key],
		Mandatory:  repeated,
		Activated:  key != "" && key == g.TurnTally.LoopActivated,
	}
	g.EmitEvent(Event{
		Kind:   EventLoopSuspected,
		Actor:  ev.Actor,
		Source: ev.Source,
		Label:  ev.Label,
		Amount: g.LoopNotice.Count,
	})
	// `exhausted` here means this resolution was the last one the
	// controller asked for, so the prompt they answered is the one
	// being offered again. The flag rides the prompt so the bot
	// policy can tell a first ask from a second (docs/bot.md).
	//
	// #2506: a mandatory loop gets no question. Its controller cannot
	// stop it, and K more iterations of a loop that changes nothing
	// are the board it is already looking at.
	if repeated {
		return
	}
	g.queueLoopShortcutLocked(key, exhausted)
}

// spendLoopAllowanceLocked charges one resolution of `key` against the
// CR 732 shortcut its controller agreed to.
//
//	spent     — an allowance existed and this resolution used one of it.
//	exhausted — that was the last one: the table has now had exactly
//	            the K resolutions it was promised, and the question
//	            goes back to the controller.
//
// Exhausting one shortcut ends every shortcut. At most one is ever
// live in practice (the answer clears the tally's other runs), and a
// table that has just been stopped should not still be counting down
// somebody's leftover number.
//
// Caller must hold g.mu.
func (g *Game) spendLoopAllowanceLocked(key string) (spent, exhausted bool) {
	n, ok := g.TurnTally.LoopAllowance[key]
	if !ok || n <= 0 {
		return false, false
	}
	if n--; n > 0 {
		g.TurnTally.LoopAllowance[key] = n
		return true, false
	}
	g.TurnTally.LoopAllowance = nil
	return true, true
}

// loopShortcutRunningLocked reports whether any CR 732 shortcut still
// has iterations left to run. Caller must hold g.mu.
func (g *Game) loopShortcutRunningLocked() bool {
	return len(g.TurnTally.LoopAllowance) > 0
}

// grantLoopShortcutLocked records the shortcut the loop's controller
// proposed (CR 732): `iterations` more resolutions of `key`, and then
// the same question again.
//
// It re-arms LoopRun as well as writing the allowance, and that is the
// whole subtlety of #804. Answering a prompt is a player decision, and
// a decision restarts every run (notePlayerDecisionLocked) — right for
// every other prompt and exactly wrong for this one: with the run back
// at zero nothing would consult the allowance until the ability had
// resolved a further LoopThreshold times, so "resolve it 3 more times"
// would mean 28. Putting this key's run back where the notice found it
// makes the next resolution spend allowance, and K more resolutions is
// then exactly what happens. Every OTHER key stays cleared: the
// decision was real, and the shortcut is about one ability.
//
// `iterations` of zero re-arms the run and grants nothing, which is
// what "stop here" has to do: the table goes back to exactly where the
// breaker left it — the notice standing at its count, and the count
// still climbing if the players step the loop on by hand.
//
// Caller must hold g.mu.
func (g *Game) grantLoopShortcutLocked(key string, at, iterations int) {
	if key == "" {
		return
	}
	if threshold := g.loopThresholdLocked(); at < threshold {
		at = threshold
	}
	if g.TurnTally.LoopRun == nil {
		g.TurnTally.LoopRun = map[string]int{}
	}
	g.TurnTally.LoopRun[key] = at
	if iterations <= 0 {
		return
	}
	if g.TurnTally.LoopAllowance == nil {
		g.TurnTally.LoopAllowance = map[string]int{}
	}
	g.TurnTally.LoopAllowance[key] = iterations
}

// notePlayerDecisionLocked records that a player decided something
// rather than passing: a spell cast, an ability activated, a prompt
// answered, an attacker or blocker declared. It restarts every run
// and clears any standing notice, which is what "automatic passing
// is suspended until a human acts" means in code.
//
// A bare pass_priority is deliberately NOT a decision. If it were,
// the first manual "next" click would clear the notice and four
// autopassing clients would immediately spin the loop up again.
// Leaving the notice up lets the table step the loop by hand for as
// long as it wants and still hands priority back every iteration.
//
// Caller must hold g.mu.
func (g *Game) notePlayerDecisionLocked() {
	g.notePlayerDecisionAsLocked(loopBeatDecision)
}

// notePlayerDecisionAsLocked is notePlayerDecisionLocked with the beat
// the cycle detector records for it (ADR 0253): loopBeatDecision for a
// choice that makes a loop optional, loopBeatTarget for a target picked
// for an ability, which does not. Caller must hold g.mu.
func (g *Game) notePlayerDecisionAsLocked(beat string) {
	g.noteLoopDecisionBeatLocked(beat)
	g.TurnTally.LoopRun = nil
	// #2450: the low is "since the last decision", and so is the
	// activation whose run a draining batch leaves alone.
	g.TurnTally.LoopLow, g.TurnTally.LoopLowSet = 0, false
	g.TurnTally.LoopActLow, g.TurnTally.LoopActLowSet = 0, false
	g.TurnTally.LoopActivated = ""
	g.TurnTally.LoopProgressed = false
	g.TurnTally.LoopRepeat = nil
	// #804: a real decision ends any CR 732 shortcut too. The
	// controller agreed to K more iterations of a loop that nobody was
	// doing anything about; somebody has now done something, so the
	// board the number was named against is gone. ResolveLoopShortcut
	// grants the allowance AFTER this runs, which is what lets the one
	// decision that IS the shortcut set it.
	g.TurnTally.LoopAllowance = nil
	g.LoopNotice = nil
	g.dropLoopShortcutPromptsLocked()
}

// notePlayerActivationLocked is notePlayerDecisionLocked for the one
// decision that can be the loop (#810).
//
// Activating an ability is a player decision and stays one: it
// restarts every run and clears the notice, exactly as casting a spell
// does. The exception is the ability being activated. ADR 0055 §3
// counted an activation as a decision without qualification, and for a
// TRIGGER loop that is right — a trigger loop runs itself, so anything
// its controller does instead is progress. An ACTIVATION loop is the
// other shape: the decision IS the loop. Soothsaying's "{X}: Look at
// the top X cards" at X=0 costs nothing, does nothing, and can be
// taken again the instant it resolves, and the run it should be
// counted against was being cleared by the very activation that added
// to it — so `LoopRun` never got past 1 and the breaker never fired
// while a bot table spun for five minutes (#810).
//
// So this key's run survives, and every other key's is cleared. The
// resolution that follows bumps it (turnTallyListener, EventResolve),
// and a repeated free activation reaches the threshold in exactly the
// number of iterations the threshold names.
//
// The CR 732 allowance for this key survives with it, for the same
// reason grantLoopShortcutLocked re-arms the run rather than letting
// the answer reset it: a shortcut its controller agreed to is about
// this ability, and the activations that spend it must not be what
// cancels it.
//
// `key` is TallyKey(source, label) for the ability being activated; an
// empty key falls back to the ordinary decision.
//
// Caller must hold g.mu.
func (g *Game) notePlayerActivationLocked(key string) {
	if key == "" {
		g.notePlayerDecisionLocked()
		return
	}
	run := g.TurnTally.LoopRun[key]
	allowance, granted := g.TurnTally.LoopAllowance[key]
	g.notePlayerDecisionLocked()
	if run > 0 {
		g.TurnTally.LoopRun = map[string]int{key: run}
	}
	if granted {
		g.TurnTally.LoopAllowance = map[string]int{key: allowance}
	}
	g.TurnTally.LoopActivated = key
}

// ---------------------------------------------------------------
// A batch is not a loop (#2450, ADR 0055's 2026-10-07 amendment, A)
// ---------------------------------------------------------------
//
// CR 603.2c: "An ability triggers only once each time its trigger
// event occurs. However, it can trigger repeatedly if one event
// contains multiple occurrences." A wrath across a token board with
// Syr Konrad out puts thirty Konrad triggers on the stack at once,
// and with Exquisite Blood beside it each of those triggers three
// more. Nothing in that is a set of actions that "could be repeated
// indefinitely" (CR 732.1b), but it is twenty-five resolutions of one
// ability with no decision in between, which is all
// loopSuspectedLocked asks. Three bot-only tables stopped on it.
//
// A loop refills the stack and a batch empties it. So as each
// TRIGGERED ability begins to resolve, the engine counts the work
// still waiting (noteLoopWorkLocked) and keeps the lowest count since
// the last decision. A count strictly below that low means the table
// is working through something finite, and every run restarts
// (noteLoopProgressLocked). A real loop replaces what it resolves, so
// it never makes a new low and trips at the threshold as before. The
// lows are whole numbers that only fall between decisions, so the
// restarts are finite too: an endless trigger sequence still trips.
//
// Triggered resolutions are measured against LoopLow. A spell is not
// measured: it leaves an empty stack behind it (the wrath itself),
// which would set a low no batch it causes could ever beat. An
// activated ability is #810's shape, fed one activation at a time, and
// its run is kept across a draining batch (TurnTally.LoopActivated).
//
// Activated resolutions are measured too, against a low of their own
// (LoopActLow, #7354): twenty-six activations stacked before an attack
// declaration drain after it with no decision between them, and that
// is a batch running out, not a loop. A separate low because an
// activation can leave an empty stack behind it as a spell does. A
// loop of activations leaves the same work behind each time round, so
// it never makes a new low and still trips; its own run is kept across
// any progress by LoopActivated as before.

// loopWorkLocked counts the stack items still to resolve and the
// triggers waiting to join them. Caller must hold g.mu.
func (g *Game) loopWorkLocked() int {
	n := len(g.PendingTriggers)
	for _, item := range g.StackMeta {
		if item != nil {
			n++
		}
	}
	return n
}

// noteLoopWorkLocked measures the work left as a triggered ability
// begins to resolve, and restarts the runs when it is a new low.
// `ev` is the EventResolve; the resolving item has already left
// StackMeta. Caller must hold g.mu.
func (g *Game) noteLoopWorkLocked(ev Event) {
	if g.resolving == nil || g.resolving.item == nil {
		return
	}
	item := g.resolving.item
	if item.ID != ev.ResolvedStackItemID {
		return
	}
	t := &g.TurnTally
	if item.Kind == StackItemActivated {
		// #7354: a batch of activated items stacked before a decision
		// drains after it. Measured against a low of its own, so an
		// activation that leaves an empty stack behind it never sets a
		// low that the batch of triggers it causes could not beat.
		work := g.loopWorkLocked()
		if t.LoopActLowSet && work < t.LoopActLow {
			t.LoopActLow = work
			g.noteLoopProgressLocked()
		} else if !t.LoopActLowSet {
			t.LoopActLow, t.LoopActLowSet = work, true
		}
		return
	}
	if item.Kind != StackItemTriggered {
		return
	}
	work := g.loopWorkLocked()
	if t.LoopProgressed {
		// Option B: a life total or a poison count moved toward a
		// loss since the last triggered resolution.
		t.LoopProgressed = false
		if !t.LoopLowSet || work < t.LoopLow {
			t.LoopLow, t.LoopLowSet = work, true
		}
		g.noteLoopProgressLocked()
		return
	}
	if !t.LoopLowSet {
		t.LoopLow, t.LoopLowSet = work, true
		return
	}
	if work >= t.LoopLow {
		return
	}
	t.LoopLow = work
	g.noteLoopProgressLocked()
}

// ---------------------------------------------------------------
// A loop that is ending the game keeps stepping (#2450, option B)
// ---------------------------------------------------------------
//
// CR 704.5a: "If a player has 0 or less life, that player loses the
// game." CR 104.2a: "A player still in the game wins the game if that
// player's opponents have all left the game." Exquisite Blood with
// Marauding Blight-Priest is a mandatory loop, and every iteration takes
// life from each opponent until they are dead: it ends, so it is not
// CR 104.4b's loop "with no way to stop", and CR 732.4's draw is not
// its answer. Option A does not see it, because the loop adds more
// triggers than it resolves.
//
// So a run also restarts on progress that can only happen finitely
// often (owner decision 3): a player leaving the game, a player
// reaching a new lowest life total this turn, or a new highest poison
// count this turn. A life total makes only so many new lows before
// CR 704.5a takes its player; poison stops at ten (CR 122.1f). A player
// who can't lose to that cause (ADR 0057's gate, owner decision 4)
// makes no progress that way, or a drain into a Platinum Angel would
// run for ever. A player's first loss of a turn counts as a new low:
// one per player per turn, which keeps the bound.
//
// A new low or a new high is marked (TurnTally.LoopProgressed) and
// applied as the next triggered ability begins to resolve, where
// option A measures too: a loss in the middle of a resolution is part
// of that iteration, and the runs restart before the next one is
// counted. A player leaving restarts them at once (leaveGameLocked).

// noteLoopLifeLowLocked records player's life total after a loss, and
// restarts the loop runs when it is the lowest this turn. Caller must
// hold g.mu.
func (g *Game) noteLoopLifeLowLocked(player uuid.UUID) {
	p := g.playerByIDLocked(player)
	if p == nil || p.Eliminated || !g.canLoseLocked(p, LossLife) {
		return
	}
	progress := false
	g.bumpPlayerTally(player, func(t *PlayerTurnTally) {
		if !t.LifeLowSet || p.Life < t.LifeLow {
			t.LifeLow, t.LifeLowSet, progress = p.Life, true, true
		}
	})
	if progress {
		g.TurnTally.LoopProgressed = true
	}
}

// noteLoopPoisonHighLocked records player's poison count after it
// rose, and restarts the loop runs when it is the highest this turn.
// Caller must hold g.mu.
func (g *Game) noteLoopPoisonHighLocked(player uuid.UUID, poison int) {
	p := g.playerByIDLocked(player)
	if p == nil || p.Eliminated || !g.canLoseLocked(p, LossPoison) {
		return
	}
	progress := false
	g.bumpPlayerTally(player, func(t *PlayerTurnTally) {
		if poison > t.PoisonHigh {
			t.PoisonHigh, progress = poison, true
		}
	})
	if progress {
		g.TurnTally.LoopProgressed = true
	}
}

// noteLoopProgressLocked restarts the runs because the table showed
// it is not looping. Owner decision 5 of the 2026-10-07 amendment: it
// clears the notice and withdraws a standing shortcut prompt as a
// decision does, and counts as a decision for nothing else. The low,
// the activation key and the run of that activation are kept: a
// batch draining between two activations is not a reason to stop
// counting the activations. A notice that names that activation
// stays up for the same reason.
//
// Caller must hold g.mu.
func (g *Game) noteLoopProgressLocked() {
	t := &g.TurnTally
	keep := t.LoopActivated
	run := t.LoopRun[keep]
	allowance, granted := t.LoopAllowance[keep]
	t.LoopRun, t.LoopAllowance, t.LoopRepeat = nil, nil, nil
	if keep != "" && run > 0 {
		t.LoopRun = map[string]int{keep: run}
	}
	if keep != "" && granted {
		t.LoopAllowance = map[string]int{keep: allowance}
	}
	if n := g.LoopNotice; n != nil && (keep == "" || TallyKey(n.Source, n.Label) != keep) {
		g.LoopNotice = nil
		g.dropLoopShortcutPromptsLocked()
	}
}

// dropLoopShortcutPromptsLocked withdraws any outstanding CR 732
// shortcut prompt (#804). Called from notePlayerDecisionLocked,
// because the question it asks — "this loop is going nowhere, how many
// more times?" — is moot the moment somebody casts, activates,
// declares or answers something else: the notice it belongs to has
// just been cleared for the same reason.
//
// Moot is not the whole of it. The prompt BLOCKS the table
// (choice_gate.go), so one left behind by a cleared notice is not a
// stale question, it is a wedged game.
//
// dropChoiceLocked, not dequeueChoiceLocked: the engine is withdrawing
// a prompt nobody answered, and counting that as a decision is what
// ADR 0055 §3's prune rule exists to prevent.
//
// Caller must hold g.mu.
func (g *Game) dropLoopShortcutPromptsLocked() {
	for i := len(g.PendingChoices) - 1; i >= 0; i-- {
		if c := g.PendingChoices[i]; c != nil && c.Kind == PendingChoiceLoopShortcut {
			g.dropChoiceLocked(i)
		}
	}
}

// ---------------------------------------------------------------
// CR 732.4: a loop of only mandatory actions is a draw (#2506)
// ---------------------------------------------------------------
//
// CR 732.4: "If a loop contains only mandatory actions, the game is a
// draw." CR 104.4b says which loop that is: one "repeating a sequence
// of events with no way to stop", and "Loops that contain an optional
// action don't result in a draw." CR 732.5: "No player can be forced
// to perform an action that would end a loop other than actions
// called for by objects involved in the loop."
//
// The breaker already finds the candidates. A run reaches the
// threshold only when one triggered ability has resolved that many
// times with no player decision in between (a cast, an activation, a
// declaration, an answered prompt), with the stack not draining
// (option A) and no life total, poison count or departure moving the
// game toward its end (option B). What the breaker cannot tell is a
// loop still going somewhere it does not measure: cards leaving a
// library, counters coming off a permanent, damage piling up, tokens
// climbing toward some threshold. So the draw asks one more question,
// the strictest there is: did a whole iteration give the game back
// EXACTLY as it found it?
//
//   - The position (loopPositionLocked) is ADR 0193 §3's loop
//     signature — turn, step, priority, the stack item by item, every
//     permanent and its state — plus every number the signature lets a
//     demonstrated loop change (life, poison, counters, zone sizes,
//     tokens, mana), the triggers waiting for the stack, and each
//     permanent's counters and damage. Taken as the loop's ability
//     begins to resolve, the same point in every iteration.
//   - Two positions in a row equal means the loop repeats with no way
//     to stop: everything in it is mandatory, so the next iteration is
//     this one again.
//   - "Only mandatory actions" is what the run already guarantees, with
//     two gaps closed here: an optional trigger ("you may") is never a
//     repeat, and a prompt the server answered from a standing answer
//     (ADR 0127 §7, not a decision for the run) starts the chain of
//     positions again, because somebody chose that answer.
//
// The table is still asked, as CR 732.5 wants: nobody has to break the
// loop, but anybody may. A repeating loop raises its notice with
// Mandatory set and no shortcut prompt; automatic passing stays
// suspended for people, so each of them passes by hand with the banner
// saying what passing means. Bots pass (internal/aiseat): a bot looks
// for no way to break a loop, and holding would leave a bot-only table
// at rest for ever, the ADR 0055 §5 stop this replaces. If the loop's
// ability then resolves again — every seat passed with it on the
// stack — and the position is still the same, the game is a draw for
// every player still in it. CR 104.4f's limited range of influence is
// not an option this table has, so the draw is never partial.

// noteLoopRepeatLocked takes the game's position as the loop's
// triggered ability `key` begins to resolve, and reports whether it is
// the position it was in the last time that ability began to resolve.
// Only measured once the key's run is one short of the threshold, so
// an ordinary turn never pays for it. Caller must hold g.mu.
func (g *Game) noteLoopRepeatLocked(ev Event, key string) bool {
	t := &g.TurnTally
	// ADR 0193 §5: a replay is a shortcut the table agreed to.
	if g.loopReplaying || t.LoopRun[key] < g.loopThresholdLocked()-1 {
		return false
	}
	var item *StackItem
	if g.resolving != nil {
		item = g.resolving.item
	}
	if item == nil || item.ID != ev.ResolvedStackItemID ||
		item.Kind != StackItemTriggered || item.Optional != nil {
		// An activated ability is a choice every time (#810), and a
		// "you may" is an optional action (CR 104.4b).
		delete(t.LoopRepeat, key)
		return false
	}
	pos := g.loopPositionLocked()
	prev, seen := t.LoopRepeat[key]
	if t.LoopRepeat == nil {
		t.LoopRepeat = map[string]string{}
	}
	t.LoopRepeat[key] = pos
	return seen && prev == pos
}

// noteMandatoryLoopLocked is a further resolution of the ability the
// standing notice names. A repeat under a notice that already said the
// loop is mandatory is the draw: the table was told, every seat passed,
// and the loop came round unchanged. A first repeat (a notice raised
// before the loop settled, then stepped on by hand) marks the notice
// mandatory; anything else unmarks it. Caller must hold g.mu.
func (g *Game) noteMandatoryLoopLocked(ev Event, repeated bool) {
	n := g.LoopNotice
	switch {
	case !repeated:
		n.Mandatory = false
	case !n.Mandatory:
		n.Mandatory = true
	default:
		g.declareLoopDrawLocked(ev)
	}
}

// declareLoopDrawLocked ends the game in CR 732.4's draw. `ev` is the
// loop's EventResolve; its source is the outcome's, so the log and the
// game-over banner can name the card. The resolving ability does
// nothing more (resolveTopAbilityLocked stops on an ended game).
// Caller must hold g.mu.
func (g *Game) declareLoopDrawLocked(ev Event) {
	ctrl := uuid.Nil
	if g.LoopNotice != nil {
		ctrl = g.LoopNotice.Controller
	}
	g.LoopNotice = nil
	g.TurnTally.LoopAllowance = nil
	// CR 801.16 (an Emperor table, ADR 0250 §3): under a limited range
	// the loop's draw is for each player who controls an object in the
	// loop, and everyone within the range of any of them; the rest play
	// on.
	if ctrl != uuid.Nil && g.emperorInPlayLocked() && g.planarCardLocked(ev.Source) == nil {
		involved := g.loopControllersLocked(ctrl)
		g.TurnTally.LoopRun = nil
		g.rangedDrawForLocked(involved, ev.Source)
		return
	}
	g.endGameLocked(GameOutcome{Kind: OutcomeDraw, Cause: OutcomeCauseMandatoryLoop, Source: ev.Source})
}

// loopControllersLocked is who controls an object in the loop being
// declared a draw (CR 801.16): `ctrl`, who controls the ability the
// notice names, and the controller of the source of every other ability
// whose run since the last player decision has reached the threshold,
// the loop's other halves (a loop between two permanents is two keys).
// A source no longer on the battlefield or the stack is placed with its
// owner, as drawControllerLocked places it. In seat order, without
// repeats.
//
// Caller must hold g.mu.
func (g *Game) loopControllersLocked(ctrl uuid.UUID) []uuid.UUID {
	in := map[uuid.UUID]bool{ctrl: true}
	for key, run := range g.TurnTally.LoopRun {
		if run < g.loopThresholdLocked() {
			continue
		}
		head, _, _ := strings.Cut(key, "|")
		id, err := uuid.Parse(head)
		if err != nil {
			continue
		}
		c, zone := g.findCardAndZoneLocked(id)
		if c == nil || g.planarCardLocked(id) != nil {
			continue
		}
		who := c.Owner
		if (zone == ZoneBattlefield || zone == ZoneStack) && c.Controller != uuid.Nil {
			who = c.Controller
		}
		in[who] = true
	}
	var out []uuid.UUID
	for _, p := range g.Seats {
		if p != nil && in[p.ID] {
			out = append(out, p.ID)
		}
	}
	return out
}

// noteLoopAutoAnswerLocked is a prompt the server answered from a
// standing answer (ADR 0127). It is not a decision for the run, but it
// is somebody's choice standing in the loop, so the chain of repeated
// positions starts again. Caller must hold g.mu.
func (g *Game) noteLoopAutoAnswerLocked() {
	g.noteLoopDecisionBeatLocked(loopBeatAuto)
	g.TurnTally.LoopRepeat = nil
}

// loopPosition is what loopPositionLocked fingerprints.
type loopPosition struct {
	Signature LoopSignature        `json:"s"`
	Totals    LoopTotals           `json:"t"`
	Waiting   []LoopStackEntry     `json:"w,omitempty"`
	Marks     map[string]loopMarks `json:"m,omitempty"`
}

// loopMarks is one permanent's numbers that the signature leaves out.
type loopMarks struct {
	Counters map[string]int `json:"c,omitempty"`
	Damage   int            `json:"d,omitempty"`
}

// loopPositionLocked fingerprints the game's position for the CR 732.4
// repeat test: ADR 0193's loop signature with the permanents in a
// fixed order, the totals a demonstrated loop may change, the triggers
// waiting for the stack, and each permanent's counters and damage.
// Equal fingerprints are equal positions. Caller must hold g.mu.
func (g *Game) loopPositionLocked() string {
	pos := loopPosition{Signature: g.loopSignatureLocked(), Totals: g.loopTotalsLocked()}
	// Each permanent's damage is in Marks below; the per-player sum
	// stays out, so a fingerprint taken before the totals counted it
	// still matches the same position (eng25).
	for i := range pos.Totals.Players {
		pos.Totals.Players[i].Damage = 0
	}
	sort.Slice(pos.Signature.Board, func(i, j int) bool {
		return pos.Signature.Board[i].ID.String() < pos.Signature.Board[j].ID.String()
	})
	for _, it := range g.PendingTriggers {
		if it != nil {
			pos.Waiting = append(pos.Waiting, LoopStackEntry{
				Kind: it.Kind, Source: it.SourceCardID, Label: it.Label, Controller: it.Controller,
			})
		}
	}
	for _, z := range []*Zone{g.Battlefield, g.PhasedOut} {
		if z == nil {
			continue
		}
		for i := range z.Cards {
			c := &z.Cards[i]
			if len(c.Counters) == 0 && c.DamageMarked == 0 {
				continue
			}
			if pos.Marks == nil {
				pos.Marks = map[string]loopMarks{}
			}
			pos.Marks[c.InstanceID.String()] = loopMarks{Counters: c.Counters, Damage: c.DamageMarked}
		}
	}
	raw, err := json.Marshal(pos)
	if err != nil {
		// Nothing in it can fail to marshal; a position that could not
		// be taken is never a repeat.
		return uuid.NewString()
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:16])
}

// MandatoryLoopStanding reports whether the standing loop notice is
// CR 732.4's: a loop of only mandatory actions that repeats unchanged.
// A bot seat passes through it rather than holding (CR 732.5: nobody
// has to break a loop), which is what lets a bot-only table reach the
// draw instead of resting on the notice for ever.
func (g *Game) MandatoryLoopStanding() bool {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.LoopNotice != nil && g.LoopNotice.Mandatory
}

// PassFeedsLoop reports whether a bot seat's pass would feed the loop
// the CR 732 breaker has flagged, which is when the seat holds it
// instead (aiseat). A trigger loop runs itself, so every pass is one
// more iteration. Two notices are the exception:
//
//   - A mandatory loop (#2506, CR 732.4) repeats unchanged and nobody
//     has to break it; a bot-only table passes on to the draw.
//   - An activation loop (#810) is fed by the activation, never by a
//     pass, and the bot holds the activation. Holding the pass as well
//     left a bot-only table at rest with other items still on the
//     stack after "stop here" (#6761): nobody had a non-pass move, so
//     nobody ever made a decision that would clear the notice.
func (g *Game) PassFeedsLoop() bool {
	g.mu.RLock()
	defer g.mu.RUnlock()
	n := g.LoopNotice
	return n != nil && !n.Mandatory && !n.Activated
}

// AutoPassSuspended reports whether the CR 732 breaker has paused
// automatic passing. Read by the bot runner before it dispatches a
// pass; the client reads the same fact off GameView.loop_notice.
func (g *Game) AutoPassSuspended() bool {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.LoopNotice != nil
}

// CurrentLoopNotice returns a copy of the standing loop notice, or
// nil. A copy, so a caller outside the lock cannot read a Count that
// is being bumped underneath it.
func (g *Game) CurrentLoopNotice() *LoopNotice {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return cloneLoopNotice(g.LoopNotice)
}

// cloneLoopNotice deep-copies the notice (it is all value fields, so
// this is a shallow copy behind a fresh pointer).
func cloneLoopNotice(n *LoopNotice) *LoopNotice {
	if n == nil {
		return nil
	}
	out := *n
	return &out
}

// ---------------------------------------------------------------
// The CR 732 shortcut prompt (#804)
// ---------------------------------------------------------------
//
// ADR 0055 §6 deferred this half: the breaker stops the loop and hands
// priority back, but the table's only ways on were to click through
// every further iteration by hand or to re-enable autopass and be
// paused again a threshold later. CR 732 is the conversation paper
// has instead — the loop's controller says how many more times it
// happens and the table skips there — and this is that conversation,
// as one prompt with a number on it.
//
// Three things make it work, and each is deliberately small:
//
//   - The prompt goes to the CONTROLLER of the ability the notice
//     names. CR 732 is their proposal to make; nobody else at the
//     table knows what the loop is for.
//   - The answer is an allowance on the tally
//     (TurnTally.LoopAllowance), not a second detector. The detector
//     is still loopSuspectedLocked; the allowance only decides whether
//     its answer is worth saying out loud. Every resolution spends
//     one, and the last one spent raises the notice again and re-asks.
//   - The prompt BLOCKS the table, like almost every other prompt
//     (choice_gate.go). That is a real change from ADR 0055 §4, which
//     was careful to refuse no passes — and it is right here where it
//     would be wrong for a Rhystic tax: the shortcut is proposed while
//     the loop's trigger is still on the stack, and the whole point of
//     the answer is how many times that trigger resolves next. A table
//     that passed through the question would answer it by doing.

// PendingChoiceLoopShortcut is the CR 732 shortcut: "<card> —
// <ability> has resolved N times this turn. Resolve it K more times,
// then stop?" Answered with an iteration count, 0 meaning "stop here"
// — which leaves the notice standing and automatic passing paused,
// exactly where the breaker put it.
//
// Queued to the loop's controller when the notice is raised, and only
// then: it is not something a player can ask for out of the blue.
const PendingChoiceLoopShortcut PendingChoiceKind = "loop_shortcut"

// MaxLoopShortcutIterations caps the answer. It is a sanity bound on a
// number a player types, not a rules limit: CR 732 lets a shortcut
// name any finite number, and a table that wants more than this can
// answer the prompt again when it comes back. Large enough that
// nobody legitimately hits it, small enough that a fat-fingered
// 1000000 does not hand the server an afternoon's work with no way to
// interrupt it.
const MaxLoopShortcutIterations = 1000

// DefaultLoopShortcutIterations is the K a bot seat takes the first
// time it is asked in a turn — the first answer `internal/legal`
// offers. See docs/bot.md.
const DefaultLoopShortcutIterations = 10

// queueLoopShortcutLocked offers the standing notice's controller the
// CR 732 shortcut. `repeat` says this is the second ask of the turn,
// which is what lets a bot stop rather than shortcut the same loop
// forever.
//
// Queues nothing when there is nobody to ask — no controller on the
// notice, or a controller who has left or been eliminated. The notice
// alone is then the whole answer, which is ADR 0055's behaviour and
// the only safe one: a blocking prompt addressed to an absent seat is
// a wedged table, which is the class of bug this sprint exists to
// close.
//
// Caller must hold g.mu.
func (g *Game) queueLoopShortcutLocked(key string, repeat bool) {
	n := g.LoopNotice
	if n == nil || key == "" {
		return
	}
	p := g.playerByIDLocked(n.Controller)
	if p == nil || p.Eliminated {
		return
	}
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == PendingChoiceLoopShortcut {
			// One conversation at a time.
			return
		}
	}
	g.QueueChoiceForEffect(PendingChoice{
		Kind:               PendingChoiceLoopShortcut,
		Chooser:            n.Controller,
		Count:              1,
		Source:             n.Source,
		Reason:             n.Label,
		LoopShortcutKey:    key,
		LoopShortcutCount:  n.Count,
		LoopShortcutRepeat: repeat,
	})
}

// ResolveLoopShortcut answers a PendingChoiceLoopShortcut: run the
// loop `iterations` more times, then ask again. Zero is "stop here" —
// the prompt clears and the table stays exactly as the breaker left
// it, automatic passing paused and priority in the players' hands.
//
// Caller must NOT hold g.mu.
func (g *Game) ResolveLoopShortcut(choiceID, chooserID uuid.UUID, iterations int) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.State != StateActive {
		return ErrGameNotActive
	}
	idx := -1
	for i, c := range g.PendingChoices {
		if c != nil && c.ID == choiceID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return ErrPendingChoiceNotFound
	}
	choice := g.PendingChoices[idx]
	if choice.Kind != PendingChoiceLoopShortcut {
		return ErrInvalidParam
	}
	if choice.Chooser != chooserID {
		return ErrNotTheChooser
	}
	if iterations < 0 || iterations > MaxLoopShortcutIterations {
		return ErrInvalidParam
	}
	key, at := choice.LoopShortcutKey, choice.LoopShortcutCount
	// Captured before the dequeue, which clears it: answering is a
	// player decision like any other (ADR 0055 §3), and for K = 0 the
	// notice has to go straight back up.
	notice := cloneLoopNotice(g.LoopNotice)
	g.dequeueChoiceLocked(idx)
	g.grantLoopShortcutLocked(key, at, iterations)
	if iterations == 0 {
		g.LoopNotice = notice
	}
	return nil
}

// LoopAllowanceFor reports how many more resolutions of the ability
// keyed by `key` the table's CR 732 shortcut still covers. Zero when
// no shortcut is running.
func (g *Game) LoopAllowanceFor(key string) int {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.TurnTally.LoopAllowance[key]
}
