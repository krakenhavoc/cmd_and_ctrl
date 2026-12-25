package mcpseat

import (
	"encoding/json"
	"regexp"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// Step wire values the smart pass reads (game.Step; this package may not
// import internal/game, imports_test.go). stepDeclareAttackers is in
// attackall.go.
const (
	stepPrecombatMain  = "precombat_main"
	stepPostcombatMain = "postcombat_main"
	stepBeginCombat    = "begin_combat"
	stepDeclareBlock   = "declare_blockers"
	stepEnd            = "end"
)

// smartPassApplies is pass_until "smart" (#3603): the browser's smart
// auto-pass at its default settings, decided from the same flags the
// server puts on each move. client/src/lib/autopassDecision.ts owns the
// original; this is its port to the move list the agent sees, and
// responseWindow.ts's classifyMove is what counts as a response below.
//
// It passes a priority window when nothing is owed (passGuards: no choice,
// declaration, mulligan, loop notice or trigger still queuing) and
//
//   - with something on the stack, every item on it is the seat's own
//     (autoPassOwnStack, on by default) and its top is not the seat's
//     trigger with a matched answer to it (#6523), or the seat's own
//     trigger is on top of an opponent's item and no move is a matched
//     answer to that trigger (#7859), or the seat holds no response to
//     the opponent's item; or
//   - with the stack empty, it is not a window worth a stop. Those are the
//     seat's own main phases (always: that is where its turn is played,
//     and where the browser's engineMayMissMana case lives), a
//     declare-attackers or declare-blockers step with an attack in
//     progress while the seat holds a response, an opponent's end step
//     while it holds one, and, in any other step, a move the server says
//     can answer now (answers_now true; ADR 0009's amendment of
//     2026-10-30, #4734, rule 7's new clause).
//
// A cast under a live miracle grant (#6859) holds in any window: the
// seat's next pass would end the grant.
//
// So every other step of the seat's own turn (upkeep, draw, beginning of
// combat, combat damage, end of combat, end) and of an opponent's turn
// passes even when the seat holds an instant-speed move, unless one of
// its moves is a matched answer: Ranger-Captain of Eos in an opponent's
// upkeep, a survive ability in the first-strike damage step. Unlike
// "my_turn_or_stack" it is not cleared by the start of the seat's own
// turn, and it does not pass for an opponent's stack item the seat could
// answer.
//
// The seat's own main phases stop with an instant in hand, as the
// browser's do: there the instant is a cast in the seat's sorcery window,
// which classifyMove counts as a play on a ticked step (the default grid
// ticks both main phases).
//
// answers_now is the server's: the seat works out no threat, combat or
// window from the view (ADR 0009 "One rule for the browser and the
// seat"). smart_pass_agreement.json holds the frames this and
// autopassDecision.ts must both reach the same verdict on.
func smartPassApplies(v *protocol.GameView, me string, moves []legal.Move) (int, bool) {
	self, ok := passGuards(v, me, moves)
	if !ok {
		return 0, false
	}
	pass := aiseat.PassIndex(moves)
	if pass < 0 {
		return 0, false
	}
	// #6859: a cast under a live miracle grant holds, with or without a
	// stack: the seat's next pass ends the grant
	// (closeMiracleWindowLocked), and the reveal was the seat saying it
	// wants the cast. The miracle offer is enumerated only under that
	// grant, so the move is the whole test.
	if holdsMiracleCast(moves) {
		return 0, false
	}
	mine := v.Turn.ActiveSeat == self.Seat
	step := v.Turn.Step

	if len(v.StackItems) > 0 {
		// #4186: a stack that is entirely the seat's own passes, as the
		// browser's autoPassOwnStack (on by default, #323) does: casting
		// in this window already answered the question a stop asks. The
		// server gives the seat priority again after its own item
		// resolves, and an opponent's answer to it stops as usual.
		//
		// #6523: except when the top item is a triggered ability the seat
		// controls and it holds a move the server says answers it now
		// (Strionic Resonator copying it), or one the trigger would change
		// or lose (#6999: aimed at its source, a copy of the seat's spell
		// below it, an activation it copies). Nobody chose to put a
		// trigger on the stack, so this window is one the seat may want.
		//
		// #7859: the seat's own trigger on top of an opponent's item is
		// read the same way. The trigger resolves first, and the
		// opponent's item can't resolve until every player has passed with
		// it on top (CR 117.4, 608.1), so the stop for it comes then. The
		// seat's own spell or activated ability on top of an opponent's
		// item is not covered here: the server marks a move aimed only at
		// the opponent's item below answers_now false (#7992), so it is no
		// response, and any other move is read as usual.
		ownTrigger := topIsOwnTrigger(v, me)
		if ownTrigger || ownsEveryStackItem(v, me) {
			if ownTrigger {
				if _, matched := scanResponses(v, me, moves, mine); matched {
					return 0, false
				}
			}
			return pass, true
		}
		if respond, _ := scanResponses(v, me, moves, mine); respond {
			return 0, false
		}
		return pass, true
	}
	if mine && (step == stepPrecombatMain || step == stepPostcombatMain) {
		return 0, false
	}
	respond, matched := scanResponses(v, me, moves, mine)
	combat := (step == stepDeclareAttackers || step == stepDeclareBlock) && anyAttacking(v)
	oppEnd := step == stepEnd && !mine
	if (combat || oppEnd) && respond {
		return 0, false
	}
	// Rule 7's new clause (#4734): with the stack empty, a matched move
	// holds in any window, not only the two above. Nothing in the seat
	// bluffs, so there is no bluff to keep at these windows.
	if matched {
		return 0, false
	}
	return pass, true
}

// Alternative-cost keys of a miracle cast (game.AltCostKeyMiracle and
// game.AltCostKeyGrantedMiracle; this package may not import
// internal/game). On-disk identities, never renamed.
const (
	altCostMiracle        = "miracle"
	altCostGrantedMiracle = "granted-miracle"
)

// holdsMiracleCast reports whether one of moves casts a revealed miracle
// card for its miracle cost (#6859).
func holdsMiracleCast(moves []legal.Move) bool {
	for _, m := range moves {
		if m.Kind != legal.KindCast {
			continue
		}
		var p struct {
			AlternativeCost string `json:"alternative_cost"`
		}
		if json.Unmarshal(m.Params, &p) == nil &&
			(p.AlternativeCost == altCostMiracle || p.AlternativeCost == altCostGrantedMiracle) {
			return true
		}
	}
	return false
}

// anyAttacking reports whether any creature is declared as an attacker.
func anyAttacking(v *protocol.GameView) bool {
	for i := range v.Battlefield.Cards {
		if v.Battlefield.Cards[i].AttackingTarget != "" {
			return true
		}
	}
	return false
}

// scanResponses is responseWindow.ts's hasResponse at the default "Stop
// for" categories (DEFAULT_RESPONSES): a counter, an instant, a targeted
// or interacting ability and turning a face-down creature face up count; a
// pure value ability (a fetch, Mind Stone, cycling), any other special
// action (foretell, suspend, plot, unlock: #2861), a mana ability, a land
// and a declaration do not, and nor does a value instant (Opt, Brainstorm:
// a cast marked value_only, #2877) while something is on the stack. It
// reports whether
// any move is a response, and whether any is a matched answer: a cast,
// activation, mana move or special action whose answers_now is true
// (#4734, #7547).
func scanResponses(v *protocol.GameView, me string, moves []legal.Move, mine bool) (respond, matched bool) {
	sorcery := mine && len(v.StackItems) == 0 && (v.Turn.Step == stepPrecombatMain || v.Turn.Step == stepPostcombatMain)
	onStack := len(v.StackItems) > 0
	combat := inCombatWindow(v)
	defending := isDefending(v, me)
	controllers := map[string]string{}
	for i := range v.Battlefield.Cards {
		c := &v.Battlefield.Cards[i]
		if c.Controller != "" {
			controllers[c.InstanceID] = c.Controller
		}
	}
	for _, m := range moves {
		if m.Kind == legal.KindActivate && m.Source != uuid.Nil {
			if ctl, ok := controllers[m.Source.String()]; ok && ctl != me {
				// ADR 0106 §1: "any player may activate" a permanent
				// somebody else controls is never a reason to stop.
				continue
			}
		}
		if moveIsResponse(m, sorcery, onStack, combat, defending) {
			respond = true
			if answersNow(m) {
				matched = true
			}
		}
	}
	return respond, matched
}

// answersNow reports whether the server marked a cast, activation, mana
// move or special action as able to answer the window the seat holds priority in
// (Move.AnswersNow true). A move with no verdict, or a false one, is not
// matched.
func answersNow(m legal.Move) bool {
	switch m.Kind {
	case legal.KindCast, legal.KindActivate, legal.KindMana, legal.KindSpecialAction:
		return m.AnswersNow != nil && *m.AnswersNow
	}
	return false
}

// moveIsResponse is classifyMove's response classes: counter, instant,
// ability and faceUp. The "untargeted" class is off by default, and so
// is "valueInstant", a value_only cast while the stack holds something
// (#2877; the browser's respondValueInstants, off by default), and so is
// "special", every special action but turning face up (#2861), unless the
// server marks it answers_now true (#7547). The
// caller has already passed a stack that is entirely the seat's own, so
// onStack means an opponent's item is there.
//
// A cast, activation or mana move that carries answers_now (#4734) is
// classed by it alone, before any of the old flags: true is a response (a
// cast an instant, an activation or a mana move an ability, both on by
// default), false is neither a response nor, outside the sorcery window,
// a play. A move without it is classed exactly as before, which is also
// how an older server's moves are read.
func moveIsResponse(m legal.Move, sorcery, onStack, combat, defending bool) bool {
	switch m.Kind {
	case legal.KindMana:
		if m.AnswersNow != nil {
			return *m.AnswersNow && !sorcery
		}
		// A sacrifice outlet that makes mana still answers removal.
		return m.Interacts && !sorcery
	case legal.KindCast, legal.KindActivate:
		if sorcery {
			return false
		}
		if m.AnswersNow != nil {
			return *m.AnswersNow
		}
		if m.TargetsStack {
			return true
		}
		if m.Kind == legal.KindCast {
			return !(m.ValueOnly && onStack)
		}
		if m.HasTargets || m.Interacts {
			return true
		}
		return combat && m.CombatInteracts && (!m.CombatDefenderOnly || defending)
	case legal.KindSpecialAction:
		// #2861 (owner decision 2026-10-30): of the special actions only
		// turning a face-down creature face up is a response by default
		// (the browser's respondTurnFaceUp). Foretell, suspend, plot,
		// unlock and the rest answer nothing (respondOtherSpecialActions,
		// off by default).
		//
		// #7547: one the server marks answers_now true (a foretell from a
		// hand over its maximum at the seat's own empty end step) is a
		// response whatever its kind, as the mark replaces the flags above.
		if answersNow(m) {
			return !sorcery
		}
		// #8108: a false one is no response, as on a cast (#4734):
		// turning face up in the seat's own declare step with nothing
		// attacking (#7991).
		if m.AnswersNow != nil {
			return false
		}
		return specialActionKind(m) == specialTurnFaceUp
	}
	return false
}

// specialTurnFaceUp is game.SpecialActionTurnFaceUp on the wire (this
// package may not import internal/game, imports_test.go).
const specialTurnFaceUp = "turn_face_up"

// specialActionKind is a special_action move's params.kind, or "" when
// its params carry none.
func specialActionKind(m legal.Move) string {
	var p struct {
		Kind string `json:"kind"`
	}
	if len(m.Params) == 0 || json.Unmarshal(m.Params, &p) != nil {
		return ""
	}
	return p.Kind
}

// attackOrBlockLabel names a stack item about an attack or a block.
var attackOrBlockLabel = regexp.MustCompile(`(?i)\b(attack|attacks|attacking|attacked|block|blocks|blocking|blocked)\b`)

// inCombatWindow is responseWindow.ts's inCombatWindow: beginning of
// combat, declare attackers, declare blockers, or an attack or block
// trigger on the stack. A combat ability is a response only there.
func inCombatWindow(v *protocol.GameView) bool {
	switch v.Turn.Step {
	case stepBeginCombat, stepDeclareAttackers, stepDeclareBlock:
		return true
	}
	for _, it := range v.StackItems {
		if it.Kind != "spell" && attackOrBlockLabel.MatchString(it.Label) {
			return true
		}
	}
	return false
}

// isDefending is responseWindow.ts's isDefending: a creature is attacking
// the seat, or a planeswalker or battle it defends.
func isDefending(v *protocol.GameView, me string) bool {
	for i := range v.Battlefield.Cards {
		c := &v.Battlefield.Cards[i]
		if c.AttackingTarget == "" {
			continue
		}
		if c.DefendingPlayer == me {
			return true
		}
		if c.DefendingPlayer == "" && c.AttackingTarget == me && (c.AttackingTargetKind == "" || c.AttackingTargetKind == "player") {
			return true
		}
	}
	return false
}

// ownsEveryStackItem is holdPriority.ts's ownsEveryStackItem: no trigger
// still queuing, something on the stack, and every item and card on it
// controlled by the seat.
// topIsOwnTrigger reports whether the stack's top item is a triggered
// ability `me` controls (#6523), as holdPriority.ts's topIsOwnTrigger
// does. StackItems run bottom to top.
func topIsOwnTrigger(v *protocol.GameView, me string) bool {
	if len(v.StackItems) == 0 {
		return false
	}
	top := v.StackItems[len(v.StackItems)-1]
	return top.Kind == "triggered" && top.Controller == me
}

func ownsEveryStackItem(v *protocol.GameView, me string) bool {
	if len(v.PendingTriggers) > 0 {
		return false
	}
	if len(v.StackItems) == 0 && len(v.Stack.Cards) == 0 {
		return false
	}
	for _, it := range v.StackItems {
		if it.Controller != me {
			return false
		}
	}
	for i := range v.Stack.Cards {
		if v.Stack.Cards[i].Controller != me {
			return false
		}
	}
	return true
}
