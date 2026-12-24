// Package rules is ADR 0033 §5's Layer A: the free, sub-millisecond
// filter that resolves a decision window outright when the rules of
// the game — not judgement about the board — already settle it.
//
// # Why this is the load-bearing layer
//
// The three-layer funnel only works economically if most windows
// never reach a model. ADR 0033 puts a number on it: "if Layer A is
// not absorbing >80% of windows, the funnel is broken and should be
// fixed before reaching for a cheaper model." That is the failure
// mode this package exists to prevent — not bad play, but a bot that
// spends a frontier call deciding whether to pass priority during its
// own untap step.
//
// # Layer A inherits nothing
//
// S13.6 shipped a smart auto-pass, and it is easy to assume this is
// the server half of it. It is not: `priority.ts` and `settings.ts`
// are CLIENT code, a convenience that suppresses prompts in one
// browser. The server hands a bot every window a human would be
// offered, so Layer A does the entire job from scratch.
//
// # What counts as "the rules already settled it"
//
// Every rule here has to be defensible as a fact about the game
// rather than an opinion about the position. The bar is that a
// competent player would not consider the window a decision at all:
//
//   - one legal move — there is nothing to decide
//   - the only non-pass moves are bare mana activations — casts carry
//     auto_tap, so floating mana buys nothing and empties at the next
//     step boundary (CR 106.4)
//   - the only non-pass moves are land drops for copies of the same
//     card — the land is free, once a turn, and the copies are
//     interchangeable
//   - the opening roll (ADR 0121 §4) — a die to roll (opening-roll),
//     or the winner taking the first turn (opening-choice); no hand
//     exists yet to argue otherwise
//   - something is on the stack and the only non-pass moves are rows
//     their cards declare `value` (ADR 0142 decision 6, value-only):
//     a declared value row answers nothing, and what it buys is the
//     same once the stack resolves
//   - in a quiet window of another player's turn, the only non-pass
//     moves cast plain burn instants at nothing urgent (#7533,
//     hold-burn): the card stays in hand and is on offer again in the
//     next window
//
// Anything that needs a view on what the board is worth — which
// removal spell, whether to block, whether to hold up the counter —
// is NOT settled by the rules and escalates. Layer A being small is
// the point: it is the layer that must never be wrong.
//
// # The type gate
//
// Like every policy package under aiseat/, this one may not import
// internal/game (ADR 0033 §3). It reads protocol.GameView and
// []legal.Move and nothing else. TestPolicyPackagesDoNotImportGame in
// aiseat/heuristic enforces it across the whole subtree.
package rules

import (
	"encoding/json"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// Outcome is what Layer A did with a window.
type Outcome uint8

const (
	// Escalate means Layer A declined to answer: the window is a real
	// decision and belongs to Layer B or Layer C.
	Escalate Outcome = iota
	// Take means Layer A resolved the window; Verdict.Index is the
	// move to make.
	Take
)

// Rule names, stable enough to aggregate on in a log or a metric.
const (
	// RuleNone is the rule attributed to an escalation.
	RuleNone = "escalate"
	// RuleNoMoves is the degenerate window: nothing was offered. The
	// runner never produces one, but a policy is a public interface.
	RuleNoMoves = "no-moves"
	// RuleForced is a window with exactly one legal move.
	RuleForced = "forced"
	// RuleManaOnly is a window whose only alternative to passing is
	// floating mana.
	RuleManaOnly = "mana-only"
	// RuleSameLand is a window whose only alternative to passing is
	// playing one of several copies of the same land.
	RuleSameLand = "same-land"
	// RuleCoinCall absorbs a coin call with no stop decision. The call is
	// derived from the choice UUID, never from game RNG.
	RuleCoinCall = "coin-call"
	// RuleOpeningRoll absorbs a seat's opening die (ADR 0121 §4): the
	// window offers nothing but the roll (aiseat.OpeningRollIndex).
	RuleOpeningRoll = "opening-roll"
	// RuleOpeningChoice absorbs the opening roll's winner choosing who
	// takes the first turn: a bot takes it itself (ADR 0121 §4). It is
	// its own rule because it is a choice, not a die: the MCP seat
	// (ADR 0122 §4) absorbs the die and hands this to its model.
	RuleOpeningChoice = "opening-choice"
	// RuleValueOnly passes a window with something on the stack whose
	// only alternatives to passing are activations of rows declared
	// `value` (ADR 0142 decision 6), and floating mana. Off under
	// Options.NoValueOnly.
	RuleValueOnly = "value-only"
	// RuleHoldBurn passes a quiet window of another player's turn whose
	// only alternatives to passing are plain burn instants from hand at
	// nothing that calls for them (#7533, hold_burn.go), and floating
	// mana. Off under Options.NoHoldBurn.
	RuleHoldBurn = "hold-burn"
)

// Options turns individual rules off. The zero value is every rule on,
// which is what Resolve runs.
type Options struct {
	// NoValueOnly turns RuleValueOnly off: the heuristic tier seated
	// with a Config whose PriceAnswers is off (the arena's
	// heuristic-baseline) would take some of those activations, and
	// Layer A must never change how its tier plays.
	NoValueOnly bool
	// NoHoldBurn turns RuleHoldBurn off: a heuristic seated with a
	// Config that does not hold instant removal, or that prices burn at
	// a face higher, would take some of those casts.
	NoHoldBurn bool
	// ManaSacrificeAnswers keeps RuleManaOnly from passing a window
	// where a mana ability sacrifices a permanent an opponent's spell or
	// ability on the stack targets (#6850): Ashnod's Altar sacrificing a
	// creature Swords to Plowshares is about to exile. The heuristic
	// seated with Config.SacrificeExiledAnyway prices that window; every
	// other caller leaves it off.
	ManaSacrificeAnswers bool
}

// Verdict is Layer A's answer for one window.
type Verdict struct {
	Outcome Outcome
	// Index is the chosen move, valid only when Outcome is Take.
	Index int
	// Rule names the rule that fired, for instrumentation. Set on an
	// escalation too, where it is RuleNone.
	Rule string
	// Reason is the human-readable line that reaches the decision log
	// and, behind a setting, the table.
	Reason string
}

// Absorbed reports whether the verdict resolved the window.
func (v Verdict) Absorbed() bool { return v.Outcome == Take }

// Resolve runs the filter with every rule on.
func Resolve(in aiseat.Input) Verdict { return ResolveWith(in, Options{}) }

// ResolveWith runs the filter with a few passes over the move list. Coin
// choices decode their answer parameters; the common priority paths
// allocate nothing.
func ResolveWith(in aiseat.Input, opt Options) Verdict {
	moves := in.Moves
	// The opening roll (ADR 0121 §4) is a die to roll or, for the
	// winner, the choice of who goes first. Neither is a decision about
	// a position: no hand exists yet. The heuristic answers it through
	// the same function, so the two agree.
	if i, why := aiseat.OpeningRollIndex(in); i >= 0 {
		rule := RuleOpeningRoll
		if moves[i].Type == legal.TypeChooseStartingPlayer {
			rule = RuleOpeningChoice
		}
		return Verdict{Outcome: Take, Index: i, Rule: rule, Reason: why}
	}
	// A heads/tails call without an offered stop is mechanically arbitrary:
	// each call has identical odds. Absorb it so a model tier does not spend a
	// request on it. A stop window remains a real decision for Layer B/C.
	for i := range in.View.PendingChoices {
		ch := &in.View.PendingChoices[i]
		if ch.Kind != "coin_call" || ch.AllowStop || ch.Chooser != in.Seat.String() {
			continue
		}
		call := aiseat.CoinCall(ch.ID)
		for j := range moves {
			var answer struct {
				ChoiceID string `json:"choice_id"`
				Call     string `json:"call"`
			}
			if moves[j].Kind == legal.KindChoice && json.Unmarshal(moves[j].Params, &answer) == nil && answer.ChoiceID == ch.ID && answer.Call == call {
				return Verdict{Outcome: Take, Index: j, Rule: RuleCoinCall, Reason: "coin call from choice id"}
			}
		}
		return escalate(RuleNone)
	}
	switch {
	case len(moves) == 0:
		return escalate(RuleNoMoves)

	case len(moves) == 1:
		// Includes the pass-only window, which is the single most
		// common thing that happens at a four-player table: three
		// seats in a row are offered priority with nothing to
		// respond with.
		//
		// One edge deserves naming rather than discovering. A window
		// holding exactly one BLOCK is not, strictly, forced — the
		// defender could decline and take the damage instead, and
		// aiseat.Decline exists so a policy can say so. This rule
		// takes the block anyway, because the heuristic's own
		// `len(moves) == 1` short-circuit does exactly the same thing
		// and Layer A's contract is that it never changes how the
		// tier plays (TestLayerAAgreesWithTheHeuristicOnEveryWindow-
		// ItAbsorbs holds that over thousands of windows). If that
		// judgement is ever wrong it is wrong in aiseat/heuristic,
		// and it should be fixed there, with this rule following.
		return Verdict{Outcome: Take, Index: 0, Rule: RuleForced, Reason: "only legal move: " + moves[0].Label}
	}

	pass := aiseat.PassIndex(moves)
	if pass < 0 {
		// No pass on offer means this seat does not hold priority —
		// a combat declaration window. Those are decisions.
		return escalate(RuleNone)
	}

	// Classify the alternatives to passing in one pass.
	var mana, lands, other int
	firstLand, landLabel := -1, ""
	sameLand := true
	for i := range moves {
		switch moves[i].Kind {
		case legal.KindPass:
			// The enumerator emits exactly one, but do not rely on it.
		case legal.KindMana:
			mana++
		case legal.KindLand:
			lands++
			if firstLand < 0 {
				firstLand, landLabel = i, moves[i].Label
			} else if moves[i].Label != landLabel {
				sameLand = false
			}
		default:
			other++
		}
	}
	if other > 0 {
		if lands == 0 && !opt.NoValueOnly && valueOnly(in) {
			return Verdict{Outcome: Take, Index: pass, Rule: RuleValueOnly,
				Reason: "nothing on offer answers the stack: every ability is declared value"}
		}
		if lands == 0 && !opt.NoHoldBurn && holdBurn(in) {
			return Verdict{Outcome: Take, Index: pass, Rule: RuleHoldBurn,
				Reason: "hold the burn: nothing to answer, and it is on offer again in the next window"}
		}
		return escalate(RuleNone)
	}

	switch {
	case lands == 0 && mana > 0 && opt.ManaSacrificeAnswers && manaSacrificesTarget(in):
		return escalate(RuleNone)

	case lands == 0 && mana > 0:
		// Casts auto-tap for their costs, so a bare mana activation
		// adds nothing the bot could not have had on demand, and the
		// pool empties at the next step boundary (CR 106.4). There is
		// no position in which this is the play.
		return Verdict{Outcome: Take, Index: pass, Rule: RuleManaOnly,
			Reason: "nothing on offer but floating mana"}

	case lands > 0 && sameLand:
		// The land drop is free and once a turn; copies of one land
		// are interchangeable, so which instance goes down is not a
		// decision. Two DIFFERENT lands is a colour decision and
		// escalates.
		return Verdict{Outcome: Take, Index: firstLand, Rule: RuleSameLand,
			Reason: "free land drop: " + landLabel}
	}
	return escalate(RuleNone)
}

// manaSacrificesTarget reports whether a mana move on offer sacrifices a
// permanent an opponent's item on the stack targets (#6850).
func manaSacrificesTarget(in aiseat.Input) bool {
	if in.View.StackItems == nil {
		return false
	}
	me := in.Seat.String()
	targeted := map[string]bool{}
	for i := range in.View.StackItems {
		it := &in.View.StackItems[i]
		if it.Controller == me {
			continue
		}
		for _, t := range it.Targets {
			targeted[t.ID] = true
		}
	}
	if len(targeted) == 0 {
		return false
	}
	for i := range in.Moves {
		if in.Moves[i].Kind != legal.KindMana {
			continue
		}
		var p struct {
			SacrificeIDs []string `json:"sacrifice_ids"`
		}
		if json.Unmarshal(in.Moves[i].Params, &p) != nil {
			continue
		}
		for _, id := range p.SacrificeIDs {
			if targeted[id] {
				return true
			}
		}
	}
	return false
}

func escalate(rule string) Verdict {
	return Verdict{Outcome: Escalate, Rule: rule}
}
