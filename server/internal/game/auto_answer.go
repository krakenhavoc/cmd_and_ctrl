package game

import (
	"errors"
	"strconv"
	"strings"

	"github.com/google/uuid"
)

// auto_answer.go — answering repeated prompts for a player (ADR 0127,
// #1961).
//
// Some cards ask the same yes/no question many times a game: an
// opponent's Rhystic Study asks "pay {1}?" on every spell, a
// Consecrated Sphinx asks "draw two cards?" on every opposing draw. A
// player may answer such a prompt once and for all: Always or Never,
// per card and prompt. This file is the engine half:
//
//   - which prompts are COVERED, decided once when a prompt is queued
//     from the prompt's own facts (§1);
//   - the KEY a standing answer is filed under, derived by the server
//     from the catalog row that asked (§2);
//   - the seat's rules, Player.AutoAnswers, set by set_auto_answers
//     (§3);
//   - NextAutoAnswer and AutoAnswer, which the room calls after every
//     commit to answer a prompt as a commit of its own (§4);
//   - canPayCostLocked, the read-only "could Always pay pay this?"
//     (§5);
//   - the decline of a pay-unless its chooser can't pay, which needs no
//     rule (#6804, auto_answer_cant_pay.go);
//   - the pick of a trigger's only legal target, which needs none either
//     (#7492, auto_answer_only_target.go).
//
// An automatic answer is not a player decision: it does not restart
// the CR 732 loop run (§7, loop_breaker.go), and while a loop notice
// is up nothing is answered automatically.

// AutoAnswer is a seat's standing answer to one prompt (ADR 0127 §3).
// Ask is the absence of a rule, so it has no value here.
type AutoAnswer string

const (
	// AutoAnswerAlways answers Yes, or Pay when auto-pay can cover the
	// cost.
	AutoAnswerAlways AutoAnswer = "always"
	// AutoAnswerNever answers No, or Don't pay.
	AutoAnswerNever AutoAnswer = "never"
)

// autoAnswerRemembered is the rule a remembered trigger order is (ADR
// 0018's eighth amendment, #3016). It lives in Player.TriggerOrderMemory,
// not in AutoAnswers, so it is never Valid: set_auto_answers cannot set
// it.
const autoAnswerRemembered AutoAnswer = "remembered"

// autoAnswerSuggested is the rule a "never" seat's trigger order is
// (#6721, ADR 0018's #1968 owner decision 2 as amended): the seat's
// TriggerOrderNever mode, answered with the order the view suggests
// (protocol.SuggestedTriggerOrder). It is read from the mode, not
// filed under a key, so it is never Valid either.
const autoAnswerSuggested AutoAnswer = "suggested"

// Valid reports whether a is one of the two standing answers.
func (a AutoAnswer) Valid() bool { return a == AutoAnswerAlways || a == AutoAnswerNever }

// MaxAutoAnswerRules bounds a seat's rules (ADR 0127 §3): 100 rules of
// about 200 bytes each fit inside the account's 32 KiB of settings.
const MaxAutoAnswerRules = 100

// MaxAutoAnswerKeyLen bounds one rule's key, in bytes.
const MaxAutoAnswerKeyLen = 256

// ErrTooManyAutoAnswers refuses a set_auto_answers above
// MaxAutoAnswerRules.
var ErrTooManyAutoAnswers = errors.New("game: too many automatic answers")

// ErrNotAutoAnswerable refuses an AutoAnswer for a prompt that does not
// qualify now (NextAutoAnswer did not name it).
var ErrNotAutoAnswerable = errors.New("game: prompt cannot be answered automatically")

// AskedByHand says why a prompt that has a standing answer is asked by
// hand instead (ADR 0127 §4). The zero value means it is not.
type AskedByHand string

const (
	// AskedByHandNoMana: "Always pay", and auto-pay cannot cover the
	// cost (CR 118.3).
	AskedByHandNoMana AskedByHand = "no_mana"
	// AskedByHandEmptyLibrary: "Always", and the chooser's library is
	// empty (owner decision 9: the engine cannot tell which Yes draws).
	AskedByHandEmptyLibrary AskedByHand = "empty_library"
	// AskedByHandLoop: the CR 732 loop notice is up (§7).
	AskedByHandLoop AskedByHand = "loop"
	// AskedByHandUndone: the chooser undid the automatic answer (§6).
	AskedByHandUndone AskedByHand = "undone"
	// AskedByHandControlled: another player controls the chooser (CR
	// 723.5, ADR 0167 §4). The rule is the chooser's, and the decision
	// is not theirs to make.
	AskedByHandControlled AskedByHand = "controlled"
)

// SetAutoAnswers replaces playerID's standing answers with rules (ADR
// 0127 §3). It is a seat setting, not a play: it emits no event and
// mints no undo entry (actions.MintsNoUndo), and RestoreFrom carries it
// across an undo. A bot seat has none; the room would ignore them
// anyway. Takes the write lock.
func (g *Game) SetAutoAnswers(playerID uuid.UUID, rules map[string]AutoAnswer) error {
	if len(rules) > MaxAutoAnswerRules {
		return ErrTooManyAutoAnswers
	}
	for key, answer := range rules {
		if key == "" || len(key) > MaxAutoAnswerKeyLen || !answer.Valid() {
			return ErrInvalidParam
		}
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.State != StateActive {
		return ErrGameNotActive
	}
	p := g.playerByIDLocked(playerID)
	if p == nil {
		return ErrPlayerNotFound
	}
	if p.IsBot {
		return ErrInvalidParam
	}
	p.AutoAnswers = copyAutoAnswers(rules)
	return nil
}

// copyAutoAnswers deep-copies a seat's rules; nil for none.
func copyAutoAnswers(in map[string]AutoAnswer) map[string]AutoAnswer {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]AutoAnswer, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

// --- §1 and §2: coverage and keys -------------------------------------

// promptKeyState is the transient bookkeeping behind the keys of
// prompts a resolution or a branch queues (ADR 0127 §2). It lives only
// inside one locked call — a resolution function, or an answered
// prompt's branch — and is reset where each of those begins, so it is
// neither cloned nor persisted.
type promptKeyState struct {
	// item is the stack item whose resolution counts belongs to.
	item uuid.UUID
	// counts is how many prompts of each kind that resolution queued.
	counts map[PendingChoiceKind]int
	// branch is set while an answered prompt's branch runs.
	branch *promptBranch
}

// promptBranch is the branch of an answered prompt that is running:
// the answered prompt's key (empty when it had none, which leaves every
// prompt the branch queues without one) and the prompts it has queued.
type promptBranch struct {
	origin string
	counts map[PendingChoiceKind]int
}

// beginPromptKeysForItemLocked resets the resolution's ordinals as an
// item begins to resolve. Caller must hold g.mu.
func (g *Game) beginPromptKeysForItemLocked(item *StackItem) {
	g.promptKeys.item = uuid.Nil
	if item != nil {
		g.promptKeys.item = item.ID
	}
	g.promptKeys.counts = nil
}

// runPromptBranchLocked runs fn as the branch of the answered prompt
// whose key is origin: a prompt fn queues is keyed `origin>kind#n`.
// Caller must hold g.mu.
func (g *Game) runPromptBranchLocked(origin string, fn func()) {
	saved := g.promptKeys.branch
	g.promptKeys.branch = &promptBranch{origin: origin}
	defer func() { g.promptKeys.branch = saved }()
	fn()
}

// payUnlessCovered reports whether a pay_unless can take a standing
// answer (ADR 0127 §1): a plain mana payment with no X and no Phyrexian
// symbol, guarding no spell, owed in no step by its own card's words,
// and paid with nothing but mana.
//
// "By its own card's words": it is read as the prompt is queued, before
// QueueChoiceForEffect stamps the step anchor every pay_unless asked
// mid-resolution takes (#5793, resolution_pay_unless.go). That anchor
// says the table waits for the answer, not that the answer depends on
// the board, so Rhystic Study's tax keeps its "Always / Never pay"
// (ADR 0127's 2026-11-20 amendment). An anchor the card sets itself
// (Stasis, cumulative upkeep, echo, Hellkite Charger's InThisStep) is on
// the prompt by then, and still leaves it uncovered.
func payUnlessCovered(c *PendingChoice) bool {
	if c.GuardsStackItem != uuid.Nil || c.OwedInStep != (TurnStep{}) || c.LifeCost != 0 {
		return false
	}
	f := payUnlessFrameOf(c)
	if f == nil || f.action != nil || !f.tap.Empty() {
		return false
	}
	return f.cost.XSlots == 0 && !f.cost.HasPhyrexian
}

// confirmCovered reports whether a confirm can take a standing answer:
// a plain "you may", with the default Yes / No labels and no life or poison to
// pay.
func confirmCovered(c *PendingChoice) bool {
	return confirmFrameOf(c) != nil && c.LifeCost == 0 && c.PoisonCost == 0 && c.AcceptLabel == "" && c.DeclineLabel == ""
}

// triggerPromptCovered reports whether an optional trigger can take a
// standing answer: no target clause, no modes, no trade, and not the
// miracle reveal.
func triggerPromptCovered(t TriggeredAbility) bool {
	if t.Targets != nil || t.TargetsFrom != nil || t.Modes != nil {
		return false
	}
	if t.OptionalPrompt != nil && t.OptionalPrompt.Trade {
		return false
	}
	return t.Keyword != AltCostKeyMiracle && (t.OptionalPrompt == nil || !t.OptionalPrompt.BeforeStack)
}

// triggerPromptKey is the key of an optional trigger's prompt:
// `<catalog key>|triggered|<row key>`, or "" when the row is not a
// catalog row, the prompt is not covered, or the source is face down.
func triggerPromptKey(source Card, t TriggeredAbility) string {
	if t.row.key == "" || t.Key == "" || source.FaceDown || !triggerPromptCovered(t) {
		return ""
	}
	return t.row.key + "|" + AbilitySlotTriggered + "|" + t.Key
}

// keyResolutionPromptLocked files a pay_unless or confirm that is being
// queued under its key (ADR 0127 §2), when it is covered: the branch's
// origin when an answered prompt's branch is running, else the
// resolving item's row when a resolution function is. Anything else —
// a prompt the engine cannot trace to a catalog row, or one whose
// source is face down — gets no key. Caller must hold g.mu.
func (g *Game) keyResolutionPromptLocked(c *PendingChoice) {
	switch c.Kind {
	case PendingChoicePayUnless:
		if !payUnlessCovered(c) {
			return
		}
	case PendingChoiceConfirm:
		if !confirmCovered(c) {
			return
		}
	default:
		return
	}
	var prefix string
	var counts *map[PendingChoiceKind]int
	switch {
	case g.promptKeys.branch != nil:
		if g.promptKeys.branch.origin == "" {
			return
		}
		prefix = g.promptKeys.branch.origin + ">"
		counts = &g.promptKeys.branch.counts
	case g.resolutionDepth > 0 && g.resolving != nil && g.resolving.item != nil:
		prefix = g.resolvingPromptPrefixLocked()
		if prefix == "" {
			return
		}
		if g.promptKeys.item != g.resolving.item.ID {
			g.beginPromptKeysForItemLocked(g.resolving.item)
		}
		counts = &g.promptKeys.counts
	default:
		return
	}
	name := ""
	if c.Source != uuid.Nil {
		card := g.findCardByIDLocked(c.Source)
		if card == nil {
			if r := g.resolving; r != nil && r.hasCard && r.card.InstanceID == c.Source {
				card = &r.card
			}
		}
		if card != nil {
			if card.FaceDown {
				return
			}
			name = card.Name
		}
	}
	if *counts == nil {
		*counts = map[PendingChoiceKind]int{}
	}
	(*counts)[c.Kind]++
	c.AutoAnswerKey = prefix + string(c.Kind) + "#" + strconv.Itoa((*counts)[c.Kind])
	c.AutoAnswerCard = name
	c.AutoAnswerPrompt = autoAnswerPromptText(c)
}

// resolvingPromptPrefixLocked is the key prefix of the item resolving
// now: its catalog row (`<key>|<slot>|<row label>|`), or for a spell its
// card's catalog key (`<key>|spell|`). Empty for an item with neither,
// and for a face-down spell. Caller must hold g.mu.
func (g *Game) resolvingPromptPrefixLocked() string {
	r := g.resolving
	if r == nil || r.item == nil {
		return ""
	}
	if ab := r.item.Params.Ability; ab != nil && ab.Key != "" {
		return ab.Key + "|" + ab.Slot + "|" + ab.Name + "|"
	}
	if r.hasCard && !r.card.FaceDown {
		if key := CatalogKey(r.card); key != "" {
			return key + "|spell|"
		}
	}
	return ""
}

// autoAnswerPromptText is the question the client shows beside a rule:
// the prompt's own words, or a plain fallback.
func autoAnswerPromptText(c *PendingChoice) string {
	if c.Reason != "" {
		return c.Reason
	}
	if c.Kind == PendingChoicePayUnless {
		return "Pay " + c.PayCost + "?"
	}
	return ""
}

// --- §4: answering ----------------------------------------------------

// NextAutoAnswer is the first prompt in the queue the server may answer
// for its chooser now (ADR 0127 §4), and that chooser. A prompt with a
// rule that fails one of the hand checks — the loop notice, an empty
// library under Always, an Always pay auto-pay cannot cover — is marked
// asked by hand on the way and never looked at again.
//
// "An answer the enumerator would list now" is legal.choiceMoves's
// condition: the game is active, the opening roll and the mulligan are
// over, and the chooser is still in the game. Every prompt it lists for
// a seat is answerable in queue order, which is the order this takes.
//
// Takes the write lock (the mark is a write).
func (g *Game) NextAutoAnswer() (choiceID, chooser uuid.UUID, ok bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.State != StateActive || g.OpeningRoll != nil || g.MulligansOpen {
		return uuid.Nil, uuid.Nil, false
	}
	for _, c := range g.PendingChoices {
		answer, live := g.autoAnswerRuleLocked(c)
		if !live {
			continue
		}
		if reason := g.autoAnswerHandReasonLocked(c, answer); reason != "" {
			c.AskedByHand = reason
			continue
		}
		return c.ID, c.Chooser, true
	}
	return uuid.Nil, uuid.Nil, false
}

// autoAnswerRuleLocked is the chooser's standing answer to c, and
// whether one applies at all: c has a key, its chooser is a human seat
// still in the game with a rule for that key, and it is not asked by
// hand. Three answers need no rule: a "never" seat's trigger order (#6721),
// a pay-unless its chooser can't pay (#6804) and a trigger's only legal
// target (#7492). Caller must hold g.mu in write mode.
func (g *Game) autoAnswerRuleLocked(c *PendingChoice) (AutoAnswer, bool) {
	// #7468: a prompt that waits for an earlier player isn't asked yet.
	if g.ChoiceWaitsFor(c) != uuid.Nil {
		return "", false
	}
	if g.triggerOrderSuggestedLocked(c) {
		return autoAnswerSuggested, true
	}
	// #6804: a pay-unless the chooser can't pay, whether or not it can
	// take a standing answer. A Never rule declines it as the rule does,
	// and an Always has nothing to ask about.
	if g.cantPayPromptLocked(c) && !g.declinedByRuleLocked(c) {
		return autoAnswerCantPay, true
	}
	if _, ok := g.onlyTargetLocked(c); ok {
		return autoAnswerOnlyTarget, true
	}
	if c == nil || c.AutoAnswerKey == "" || c.AskedByHand != "" {
		return "", false
	}
	p := g.playerByIDLocked(c.Chooser)
	if p == nil || p.Eliminated || p.IsBot {
		return "", false
	}
	// ADR 0018's eighth amendment: a trigger order's rule is a
	// remembered order, which is game state rather than a setting.
	if c.Kind == PendingChoiceTriggerOrder {
		if _, ok := p.TriggerOrderMemory[c.AutoAnswerKey]; !ok {
			return "", false
		}
		return autoAnswerRemembered, true
	}
	answer, ok := p.AutoAnswers[c.AutoAnswerKey]
	if !ok || !answer.Valid() {
		return "", false
	}
	return answer, true
}

// declinedByRuleLocked reports whether c's chooser has a Never rule for
// it, which declines it whether or not they can pay. Caller must hold
// g.mu.
func (g *Game) declinedByRuleLocked(c *PendingChoice) bool {
	p := g.playerByIDLocked(c.Chooser)
	return p != nil && c.AutoAnswerKey != "" && p.AutoAnswers[c.AutoAnswerKey] == AutoAnswerNever
}

// autoAnswerHandReasonLocked is why c must be asked by hand despite its
// rule, or "" when the rule may answer it. Caller must hold g.mu.
func (g *Game) autoAnswerHandReasonLocked(c *PendingChoice, answer AutoAnswer) AskedByHand {
	// ADR 0167 §4: a controlled chooser's prompt is the controller's to
	// answer, so the chooser's standing answer never answers it.
	if g.ControllerOfPlayerLocked(c.Chooser) != c.Chooser {
		return AskedByHandControlled
	}
	if g.LoopNotice != nil {
		return AskedByHandLoop
	}
	if answer == autoAnswerRemembered {
		return g.triggerOrderHandReasonLocked(c)
	}
	if answer == autoAnswerSuggested {
		if _, ok := g.pendingTriggersByIDLocked(c.TriggerOrderIDs); !ok {
			return AskedByHandChanged
		}
		return ""
	}
	if answer != AutoAnswerAlways {
		return ""
	}
	// ADR 0188 Decision 12: "use my skip" draws nothing and pays
	// nothing, so neither hand check below is about it.
	if c.Kind == PendingChoiceTurnSkipOrder {
		return ""
	}
	p := g.playerByIDLocked(c.Chooser)
	if p == nil || p.Library == nil || p.Library.Size() == 0 {
		return AskedByHandEmptyLibrary
	}
	if c.Kind == PendingChoicePayUnless {
		if f := payUnlessFrameOf(c); f == nil || !g.canPayCostLocked(p, f.cost, c.Source) {
			return AskedByHandNoMana
		}
	}
	return ""
}

// MarkAskedByHand marks an open prompt to be asked by hand, so the room
// does not answer it automatically again — the room calls it when the
// chooser undoes an automatic answer (ADR 0127 §6). A prompt no longer
// open is ignored. Takes the write lock.
func (g *Game) MarkAskedByHand(choiceID uuid.UUID, reason AskedByHand) {
	g.mu.Lock()
	defer g.mu.Unlock()
	// #6721: a "never" seat's trigger order has no key, and is marked
	// so an undo of its automatic answer asks the player by hand. #6804:
	// so is a pay-unless declined because it couldn't be paid. #7492: and
	// a trigger's target picked because it was the only one.
	if _, c := g.findChoiceLocked(choiceID); c != nil &&
		(c.AutoAnswerKey != "" || c.Kind == PendingChoiceTriggerOrder || c.Kind == PendingChoicePayUnless ||
			c.Kind == PendingChoicePickTarget) {
		c.AskedByHand = reason
	}
}

// AutoAnswer answers the prompt NextAutoAnswer named, with its
// chooser's standing answer (ADR 0127 §4). It checks the prompt again,
// writes the EventAutoAnswer line, and answers through the kind's own
// resolver body — except that the prompt leaves the queue without
// counting as a player decision, so the CR 732 loop run is not
// restarted (§7). It returns the Seq of the EventAutoAnswer it wrote,
// which the room stamps on the chooser's view while that answer is the
// top undo entry (the owner's 2026-10-07 amendment). Takes the write
// lock.
func (g *Game) AutoAnswer(choiceID uuid.UUID) (uint64, error) {
	return g.AutoAnswerTriggerOrder(choiceID, nil)
}

// AutoAnswerTriggerOrder is AutoAnswer with the order a "never" seat's
// trigger-order prompt is answered with (#6721): the room passes the
// view's suggestion (protocol.SuggestedTriggerOrder), in resolution
// order, the first resolving first. An order that is not exactly the
// prompt's items, nil included, answers it in the order the batch
// triggered, which is how a "never" batch went on the stack before.
// order is ignored for every other prompt. Takes the write lock.
func (g *Game) AutoAnswerTriggerOrder(choiceID uuid.UUID, order []uuid.UUID) (uint64, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.State != StateActive {
		return 0, ErrGameNotActive
	}
	idx, c := g.findChoiceLocked(choiceID)
	if idx < 0 {
		return 0, ErrPendingChoiceNotFound
	}
	answer, live := g.autoAnswerRuleLocked(c)
	if !live || g.autoAnswerHandReasonLocked(c, answer) != "" {
		return 0, ErrNotAutoAnswerable
	}
	yes := answer == AutoAnswerAlways
	ev := Event{Kind: EventAutoAnswer, Actor: c.Chooser, Source: c.Source, AnswerKey: c.AutoAnswerKey}
	switch c.Kind {
	case PendingChoicePickTarget:
		// #7492: the only legal target. No rule answered, so no key.
		pick, ok := g.onlyTargetLocked(c)
		if !ok {
			return 0, ErrNotAutoAnswerable
		}
		ev.Call, ev.Target = AutoAnswerCallTarget, pick.ID
		g.EmitEvent(ev)
		seq := g.eventSeq
		return seq, g.answerPickTargetsLocked(idx, c, c.Chooser, []TargetRef{pick}, nil, true)
	case PendingChoicePayUnless:
		ev.Call = AutoAnswerCallDontPay
		if yes {
			ev.Call = AutoAnswerCallPay
			ev.Label = c.PayCost
		}
		if answer == autoAnswerCantPay {
			// No rule answered, so there is no key: the chooser's notice
			// has nothing to offer "Ask me next time" for.
			ev.Call, ev.Label, ev.AnswerKey = AutoAnswerCallCantPay, c.PayCost, ""
			if c.LifeCost > 0 {
				// #9049: the life is part of what couldn't be paid.
				if ev.Label != "" {
					ev.Label += " and "
				}
				ev.Label += strconv.Itoa(c.LifeCost) + " life"
			}
		}
	case PendingChoiceTriggerPrompt:
		ev.Call = AutoAnswerCallNo
		if yes {
			ev.Call = AutoAnswerCallYes
		}
		if c.triggerResume != nil {
			ev.Label = c.triggerResume.ability.Key
		}
		// #2494: a "you may" asked at resolution names its item.
		if item := g.optionalResolvingItemLocked(c.OptionalItem); item != nil {
			ev.Label = item.Label
		}
	case PendingChoiceConfirm:
		ev.Call = AutoAnswerCallNo
		if yes {
			ev.Call = AutoAnswerCallYes
		}
	case PendingChoiceTurnSkipOrder:
		// ADR 0188 Decision 12: Always is answer 0, "use my skip"; Never
		// is answer 1. Label names the other effect for the log line.
		ev.Call = AutoAnswerCallNo
		if yes {
			ev.Call = AutoAnswerCallYes
		}
		if o := c.TurnSkipOrder; o != nil && len(o.Others) > 0 {
			ev.Label = o.Others[0]
		}
	case PendingChoiceTriggerOrder:
		if answer == autoAnswerSuggested {
			return g.autoAnswerSuggestedOrderLocked(idx, c, order, ev), nil
		}
		// ADR 0018's eighth amendment: the remembered ranking, applied
		// by a stable sort. Label names the rows in the order they will
		// resolve, as the stack is about to show them.
		mem := g.playerByIDLocked(c.Chooser).TriggerOrderMemory[c.AutoAnswerKey]
		order, labels, ok := g.rememberedTriggerOrderLocked(c, mem)
		if !ok {
			return 0, ErrNotAutoAnswerable
		}
		ev.Call = AutoAnswerCallOrder
		ev.Label = strings.Join(labels, TriggerOrderLabelJoin)
		g.EmitEvent(ev)
		seq := g.eventSeq
		// Applying it makes it the most recently used (owner decision 7).
		p := g.playerByIDLocked(c.Chooser)
		g.storeTriggerOrderLocked(p, c.AutoAnswerKey, mem.Rows)
		g.applyTriggerOrderLocked(idx, order, true)
		return seq, nil
	default:
		return 0, ErrNotAutoAnswerable
	}
	g.EmitEvent(ev)
	seq := g.eventSeq
	switch c.Kind {
	case PendingChoicePayUnless:
		g.answerPayUnlessLocked(idx, c, c.Chooser, yes, nil, nil, 0, false, true, nil)
	case PendingChoiceTriggerPrompt:
		g.answerTriggerPromptLocked(idx, c, yes, true)
	case PendingChoiceConfirm:
		g.answerConfirmLocked(idx, c, c.Chooser, yes, true)
	case PendingChoiceTurnSkipOrder:
		g.answerTurnSkipOrderLocked(idx, c, yes, true)
	}
	return seq, nil
}

// The four answers an EventAutoAnswer records, in Event.Call, beside
// AutoAnswerCallOrder, AutoAnswerCallCantPay and AutoAnswerCallTarget.
const (
	AutoAnswerCallPay     = "pay"
	AutoAnswerCallDontPay = "dont_pay"
	AutoAnswerCallYes     = "yes"
	AutoAnswerCallNo      = "no"
)

// answerChoiceLocked takes an answered prompt out of the queue. A
// player's answer is a decision and restarts the CR 732 loop run
// (dequeueChoiceLocked); an automatic one is not (ADR 0127 §7), though
// it is a choice standing in a loop, so a loop holding one is never
// CR 732.4's draw (#2506). Caller must hold g.mu.
func (g *Game) answerChoiceLocked(idx int, auto bool) {
	if auto {
		g.removeChoiceAtLocked(idx)
		g.noteLoopAutoAnswerLocked()
		return
	}
	g.dequeueChoiceLocked(idx)
}

// --- §5: can Always pay pay it? ---------------------------------------

// canPayCostLocked reports whether payCostLocked would pay cost for p
// now: the same spend context, the same cost-as-paid rules and the same
// planner with its pool top-up. It asks by paying on a throwaway clone,
// so the answer is payCostLocked's own and the live game is untouched.
// Caller must hold g.mu.
func (g *Game) canPayCostLocked(p *Player, cost ParsedCost, source uuid.UUID) bool {
	if p == nil {
		return false
	}
	trial, lent := g.cloneForTrialLocked()
	defer g.returnTrialLog(lent)
	tp := trial.playerByIDLocked(p.ID)
	if tp == nil {
		return false
	}
	return trial.payCostLocked(tp, cost, source, nil)
}

// EventAutoAnswer records that the server answered a prompt with its
// chooser's standing answer (ADR 0127 §6). Actor is the chooser, Source
// the card that asked, Call the answer (AutoAnswerCall*), and Label the
// cost paid ("{1}") on a pay, or the trigger's stack label on an
// optional trigger. Target is the target picked, on an
// AutoAnswerCallTarget. Projected to the public log as LogAutoAnswer,
// marked "(automatic)": CR 732.1a asks that the table understand each
// player's shortcut.
const EventAutoAnswer EventKind = "auto_answer"

// --- #6721: a "never" seat's trigger order ------------------------------

// triggerOrderSuggestedLocked reports whether c is a trigger-order
// prompt the room answers with the suggested order: its chooser's mode
// is TriggerOrderNever and neverSeatGetsSuggestionLocked holds, and it
// is not asked by hand. Caller must hold g.mu.
func (g *Game) triggerOrderSuggestedLocked(c *PendingChoice) bool {
	if c == nil || c.Kind != PendingChoiceTriggerOrder || c.AskedByHand != "" {
		return false
	}
	p := g.playerByIDLocked(c.Chooser)
	return p != nil && !p.Eliminated && p.TriggerOrder == TriggerOrderNever && g.neverSeatGetsSuggestionLocked(p)
}

// neverSeatGetsSuggestionLocked reports whether p, a seat in "never"
// mode, has its order-sensitive batches answered with the suggested
// order (#6721) rather than placed in the order they triggered: p is a
// human seat no one else controls (ADR 0167 §4: the controller's own
// mode decides, and the order is theirs), and no loop notice is up
// (ADR 0127 §7: nothing is answered automatically then). Caller must
// hold g.mu.
func (g *Game) neverSeatGetsSuggestionLocked(p *Player) bool {
	return p != nil && !p.IsBot && g.LoopNotice == nil && g.ControllerOfPlayerLocked(p.ID) == p.ID
}

// TriggerOrderSuggested reports whether choiceID is a trigger-order
// prompt the room answers with the view's suggested order (#6721), so
// the room computes the suggestion before AutoAnswerTriggerOrder. Takes
// the read lock.
func (g *Game) TriggerOrderSuggested(choiceID uuid.UUID) bool {
	g.mu.RLock()
	defer g.mu.RUnlock()
	_, c := g.findChoiceLocked(choiceID)
	return g.triggerOrderSuggestedLocked(c)
}

// autoAnswerSuggestedOrderLocked answers c, a "never" seat's
// trigger-order prompt at idx, with order (resolution order), or with
// the order the batch triggered when order is not a permutation of its
// items. ev is the EventAutoAnswer AutoAnswer built; it is written with
// Call AutoAnswerCallOrder, no key (no standing answer was filed, so
// there is no "Ask me next time" to offer) and the items' labels in
// resolution order, a run of one label named once. It returns the
// event's Seq. Caller must hold g.mu.
func (g *Game) autoAnswerSuggestedOrderLocked(idx int, c *PendingChoice, order []uuid.UUID, ev Event) uint64 {
	if !samePermutation(order, c.TriggerOrderIDs) {
		// The order it triggered: placement order is the queue order,
		// so the last collected resolves first.
		order = make([]uuid.UUID, len(c.TriggerOrderIDs))
		for i, id := range c.TriggerOrderIDs {
			order[len(order)-1-i] = id
		}
	}
	items, _ := g.pendingTriggersByIDLocked(order)
	var labels []string
	for i, t := range items {
		if i == 0 || items[i-1].Label != t.Label {
			labels = append(labels, t.Label)
		}
	}
	ev.Call = AutoAnswerCallOrder
	ev.AnswerKey = ""
	ev.Label = strings.Join(labels, TriggerOrderLabelJoin)
	g.EmitEvent(ev)
	seq := g.eventSeq
	g.applyTriggerOrderLocked(idx, order, true)
	return seq
}

// samePermutation reports whether a holds exactly b's IDs, each once.
func samePermutation(a, b []uuid.UUID) bool {
	if len(a) != len(b) {
		return false
	}
	want := make(map[uuid.UUID]int, len(b))
	for _, id := range b {
		want[id]++
	}
	for _, id := range a {
		if want[id] == 0 {
			return false
		}
		want[id]--
	}
	return true
}
