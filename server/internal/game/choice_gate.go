package game

import (
	"errors"

	"github.com/google/uuid"
)

// choice_gate.go holds one rule (#730): while a prompt nobody has
// answered is sitting in Game.PendingChoices, the table does not move
// on. The turn-structure verbs — advance_step, pass_priority,
// pass_turn — are refused, and the prompt's chooser answers it first.
//
// Why the engine and not just the client. `internal/legal` already
// models this for bots: a seat that owes a choice is offered that
// choice's answers and nothing else, and while a BLOCKING choice is
// open no seat is offered anything (legal.anyBlockingChoiceOpen, which
// asks ChoiceBlocksTable below — #794). The client mirrors it in its
// own way. Neither is enforcement — a hand-built frame, a
// stale tab, or an admin clicking "next step" walks the cursor past
// the prompt, and the continuation then resumes against a game that
// has moved on. #701 and #725 each had to teach one resume path to
// recognise its own stale frame and drop it; #651 reports the same
// shape for effect discards. Those tolerances are still worth having
// — a prompt can go stale without anyone advancing the step — but
// they are the second line, not the first.
//
// Deny by default. A pending choice blocks unless choiceGateDecisions
// below classifies its kind as non-blocking. That direction is
// deliberate: a kind added later (choose_color arrived in #742 while
// this was being written) blocks without its author having to find
// this file, and the failure mode of the wrong default is a table that
// waits, not a table that silently loses a decision.

// ErrChoicePending is the sentinel behind every refusal from this
// gate. Callers discriminate with errors.Is; the concrete
// *ChoicePendingError carries which prompt is owed.
var ErrChoicePending = errors.New("game: an unanswered prompt is blocking the table")

// ChoicePendingError is what the gated verbs actually return: the
// sentinel plus enough of the outstanding choice for the wire message
// to say what is owed and for a client to match it against the
// prompt it is already showing.
type ChoicePendingError struct {
	// ChoiceID is the PendingChoice.ID the table is waiting on.
	ChoiceID uuid.UUID
	// Kind is that choice's kind ("sacrifice_choice", "scry", ...).
	Kind PendingChoiceKind
	// Chooser is the seat that owes the answer.
	Chooser uuid.UUID
	// Reason is the prompt's own header text ("Braids, Cabal
	// Minion"), empty for choices queued without one.
	Reason string
}

func (e *ChoicePendingError) Error() string {
	label := string(e.Kind)
	if e.Reason != "" {
		label = e.Reason + " (" + string(e.Kind) + ")"
	}
	// The "game: " prefix is stripped by ws.classifyActionError, so
	// what the player reads is the sentence after it.
	return "game: waiting on an unanswered prompt — " + label + " [" + e.ChoiceID.String() + "]"
}

// Unwrap lets errors.Is(err, ErrChoicePending) match.
func (e *ChoicePendingError) Unwrap() error { return ErrChoicePending }

// nonBlockingChoiceKinds is the allowlist: the ONLY kinds a table may
// walk past. Everything else — sacrifice, discard, pick-target,
// trigger prompts and ordering, search / choose-cards, scry, surveil,
// look-at-top, replacement order and optional replacements, creature
// type, colour choice, copy target, may-cast, mana pick, legend rule,
// battle protector, entry pay-life, the CR 732 loop shortcut — blocks,
// including any kind added after this comment was written.
//
// One kind is classified `false` today:
//
//	pay_unless — ADR 0018 §6 accepted the looseness on purpose.
//	Rhystic Study asks a DIFFERENT player a question after the
//	trigger has already resolved and left the stack; the table plays
//	it the way paper does ("you paying for that?" while the next
//	spell is already being cast), and a modal lockstep across four
//	browsers is worse. Nothing downstream of the prompt depends on
//	the cursor: the answer spends from the chooser's pool or runs
//	OnDecline, neither of which reads the step.
//
//	#5793 retired that latitude for every pay_unless a resolution
//	asks (ADR 0018's 2026-11-20 amendment): CR 118.12 makes the
//	payment part of the resolution, and CR 117.3b gives priority only
//	after it. The row stays `false` because it is still the answer for
//	a prompt asked OUTSIDE a resolution, and the halt is derived on
//	the prompt (OwedInStep, below), not on the kind.
//
// That row is about the KIND, and it is not the whole answer for a
// PROMPT of that kind. Two narrowings sit on top of it, both read by
// Game.ChoicePromptBlocksTable below, and neither able to loosen the
// gate for anything:
//
//   - #951: a prompt whose decline counters an object still on the
//     stack blocks while that object is there
//     (PendingChoice.GuardsStackItem, counter_unless_paid.go). Ward
//     borrows Rhystic Study's prompt and none of §6's reasoning
//     survives the move: resolving the guarded spell ANSWERS the
//     question by doing it, for free and against the payer.
//   - #997: a prompt the payer owes before the step they are standing
//     in can end blocks while the cursor is still there
//     (PendingChoice.OwedInStep, upkeep_pay_unless.go). Stasis, Pact
//     of Negation and every cumulative upkeep ask the ACTIVE player,
//     during their OWN upkeep, about whether a permanent — or the
//     player — is still in the game for the rest of the turn. CR
//     117.3 does not pass priority on with a required action
//     outstanding and CR 500.2 does not end the step until it is
//     taken. Since #5793 the engine also stamps it on every pay_unless
//     a resolution asks (resolution_pay_unless.go): the payment is a
//     cost paid as the spell or ability resolves (CR 118.12), so the
//     resolution, and the table, wait for it.
//
// Both are DERIVED by the engine from what the prompt is about rather
// than declared by each card. #951 earned that: six
// counter-unless-pays cards shipped before it and all six were wrong
// the same way. #997 earned it twice over — #567 answered the upkeep
// question with a per-card "please block" boolean, and the two cards
// written after it with the same sentence printed on them (Stasis,
// Pact of Negation) both missed the switch. A card says what its text
// says; the engine works out what that means for the cursor.
//
// mana_pick is deliberately NOT one of them, though it looks like a
// candidate. The engine does not treat it as a background decision:
// legal offers nothing else while it is open, and the auto-tapper
// skips multi-option slots precisely because its contract is "no
// further player decisions required" (materializePlanLocked). An
// unanswered mana_pick is mana that has not entered the pool yet, so
// advancing past it would quietly discard the ability the player just
// activated.
//
// #794: this table used to be a bare allowlist read only from inside
// this file, and `internal/legal` kept its own, stricter copy — a seat
// was offered nothing at all while ANY prompt was open, `pay_unless`
// included. The two disagreed for the whole life of the allowlist, so
// a bot idled until a human answered a Rhystic tax, which is the
// opposite of what §6 decided. The map is now a full classification —
// every kind, an explicit true or false — read through
// ChoiceBlocksTable by the engine AND by the enumerator, so there is
// one answer to "does this prompt stop the table" and no second list
// to drift from.
var choiceGateDecisions = map[PendingChoiceKind]bool{
	// The ADR 0018 §6 allowlist, entire — and a statement about the
	// KIND only. A pay_unless prompt still blocks when its decline
	// counters an object on the stack (GuardsStackItem, #951) or when
	// the payer owes it before the current step can end (OwedInStep,
	// #997), which every pay_unless a resolution asks is (#5793); see
	// the doc block above, counter_unless_paid.go, upkeep_pay_unless.go
	// and resolution_pay_unless.go.
	PendingChoicePayUnless: false,

	// Everything else stops the table.
	PendingChoiceDiscardFromHand: true,
	// #2115: the revealed-hand pick's variants block for the reason
	// the plain pick does: the resolution waits on the answer.
	PendingChoiceRevealedHandPick: true,
	// ADR 0166: Word of Command's forced play is the rest of its
	// resolution.
	PendingChoiceControlledPlay: true,
	// #2947, CR 608.2g: casting a copy during the resolution that made
	// it is the rest of that resolution, and no player receives
	// priority until it is done.
	PendingChoiceResolutionCast:      true,
	PendingChoiceMana:                true,
	PendingChoiceReplacementOrder:    true,
	PendingChoiceOptionalReplacement: true,
	PendingChoiceDamageAssignment:    true,
	PendingChoiceTriggerPrompt:       true,
	PendingChoiceTriggerOrder:        true,
	// #764 CR 603.3c: a trigger's mode is chosen as it is put on the
	// stack. Nothing may happen until it is — the ability is not on
	// the stack yet, and the targets it asks for next depend on the
	// answer.
	PendingChoiceModePick: true,

	PendingChoicePickTarget: true,
	// #1196, CR 115.7. The retargeting spell is mid-resolution and
	// the item it is redirecting is still on the stack waiting to
	// find out what it points at; a table that could walk past the
	// question would resolve the redirected spell at its old target,
	// which is the question answered by doing.
	PendingChoiceRetarget:  true,
	PendingChoiceSacrifice: true,
	PendingChoiceScry:      true,
	PendingChoiceSurveil:   true,
	PendingChoiceLookAtTop: true,

	// #5458: "then reorder your graveyard as you choose" (Fossil Find)
	// is asked while the spell resolves; the table waits, as it does for
	// look_at_top.
	PendingChoiceGraveyardOrder: true,

	// #5537: "redistribute any number of players' life totals" (Reverse
	// the Sands) is asked while the spell resolves; the table waits.
	PendingChoiceRedistributeLife: true,

	// ADR 0088: the ordered placement. The effect that asked is
	// paused mid-resolution with the pile still where it was, and the
	// rest of the card (Brainstorm's nothing, Ponder-likes' draw)
	// hangs off the answer.
	PendingChoicePutInLibrary:  true,
	PendingChoiceSearchLibrary: true,
	// ADR 0198: a pick from the card database is a sideboard pick by
	// another route. The wish is paused mid-resolution and its "exile
	// this" waits on the answer.
	PendingChoiceOutsideCollection: true,
	PendingChoiceMayCast:           true,
	PendingChoiceCoinCall:          true,
	PendingChoiceChooseProtector:   true,
	PendingChoiceLegendRule:        true,
	PendingChoiceColor:             true,
	PendingChoiceConfirm:           true,
	PendingChoiceChooseCards:       true,
	PendingChoiceEntryPayLife:      true,
	PendingChoiceCopyTarget:        true,
	PendingChoiceCreatureType:      true,
	// #1210, CR 614.12. "As this enters, choose a card name" — the
	// as-enters family's fourth member, blocking for the reason the
	// other three block: the permanent is on the battlefield with the
	// answer outstanding, and a table that could walk past the
	// question would be answering it by doing.
	PendingChoiceCardName: true,
	// S8-35: "choose an artist" / "choose a word", as-enters or mid-
	// resolution; blocks for the card-name prompt's reasons.
	PendingChoiceWord: true,
	// #568. "Choose one of the following", addressed to any seat —
	// Torment of Hailfire's three-way question, and the second half
	// of a Fact or Fiction pile split. It blocks for the reason every
	// resolution-time prompt does: the effect that asked it is paused
	// mid-resolution and its continuation is the rest of the card.
	PendingChoiceOptionPick: true,
	// #1214, CR 608.2. The three resolution-time picks over cards and
	// permanents (resolution_pick.go). All three block for option_pick's
	// reason, stated once: the effect that asked is paused
	// mid-resolution and its continuation is the rest of the card, so a
	// table that could walk past the question would be answering it by
	// doing. their_permanents is the one worth naming out loud — it is
	// asked of somebody who is not the permanents' controller, which
	// LOOKS like pay_unless's background question and is not: nothing
	// about a Rhystic tax is holding a spell half-resolved.
	PendingChoiceRevealPick:      true,
	PendingChoiceTheirPermanents: true,
	PendingChoiceOwnPermanents:   true,
	// ADR 0107 §6, CR 609.7a. "Choose a source" is asked as a
	// prevention shield is created, mid-resolution, and the shield is
	// the rest of the card: it blocks for option_pick's reason.
	PendingChoiceChooseSource: true,
	// ADR 0114 §4, CR 701.54a. "Choose your Ring-bearer" is asked
	// mid-resolution, and the rest of the tempting spell or ability
	// (the designation, the "whenever the Ring tempts you" event and
	// the rest of the card's sentence) waits on it: it blocks for
	// option_pick's reason.
	PendingChoiceRingBearer: true,
	// #2525, CR 701.34a. "Choose any number of permanents and/or
	// players" is asked mid-resolution and the counters are the rest of
	// the card: it blocks for ring_bearer's reason, a table that could
	// walk past the question would be answering it by doing.
	PendingChoiceProliferate: true,
	// ADR 0108 §7, CR 615.7. "Divide this shield among the damage" holds
	// an instance's damage events, which are dealt once it is answered:
	// a table that could walk past the question would be dealing the
	// damage by doing.
	PendingChoiceDivideShield: true,
	// ADR 0129 §3, CR 118.12. "You may pay any amount of {E}" is a cost
	// paid as the spell resolves, and the rest of the card (Harnessed
	// Lightning's damage) is the amount paid: it blocks for option_pick's
	// reason.
	PendingChoicePayAmount: true,
	// #804, CR 732. The one kind whose blocking is worth arguing
	// about, since ADR 0055 §4 was careful that the loop breaker
	// refuse no passes. It blocks: the shortcut is proposed while the
	// loop's trigger is still on the stack, and what the answer
	// decides is how many times that trigger resolves next. A table
	// that could pass through the question would be answering it by
	// doing. The prompt is never queued to a seat that has left, so
	// blocking cannot wedge a table (queueLoopShortcutLocked).
	PendingChoiceLoopShortcut: true,
	// ADR 0193 §4, CR 732.2b. Each other player's accept-or-shorten
	// answer to a demonstrated loop blocks for loop_shortcut's reason:
	// it decides what the next N iterations are, and a table that could
	// act through the question would be answering it by doing. It is
	// only ever queued to a seat still in the game.
	PendingChoiceLoopProposal: true,
	// #826, CR 502.3. The untap step's own determination. It blocks
	// for the reason the step it pauses grants nobody priority: CR
	// 502.3 happens before anything else in the turn, and a table that
	// could walk past the question would be answering it by doing.
	// (Deny-by-default would have said the same; the row is here
	// because the gate demands every kind be classified out loud.)
	PendingChoiceUntapChoice: true,
	// #1198, CR 614.1c. "As this land enters, you may reveal an
	// Island or Swamp card from your hand." It blocks for
	// entry_pay_life's reason rather than choose_cards': the
	// permanent is mid-entry and the whole CR 614 pipeline is
	// suspended on the answer, so a table that could walk past the
	// question would be answering it by entering.
	PendingChoiceEntryRevealFromHand: true,
	// ADR 0102, CR 614.12a. "Enters under the control of an opponent
	// of your choice." It blocks for entry_reveal_from_hand's reason:
	// the permanent is mid-entry and the CR 614 pipeline is suspended on
	// the answer, so a table that could walk past the question would be
	// answering it by entering — and Xantcha's ruling is that nobody may
	// act while it is on the battlefield before an opponent controls it.
	PendingChoiceEntryController: true,
	// CR 303.4f, #3158. What an Aura put onto the battlefield enchants
	// is chosen as it enters, with the CR 614 pipeline suspended on the
	// answer: entry_controller's reason.
	PendingChoiceAuraHost: true,
	// ADR 0109 §10, CR 614.12a. Riot's "a +1/+1 counter or haste" is
	// asked before the permanent enters, with the CR 614 pipeline
	// suspended on the answer: entry_controller's reason.
	PendingChoiceEntryRiot: true,
	// CR 702.155b, #2123. Read ahead's starting chapter is chosen as
	// the Saga enters, with the CR 614 pipeline suspended on the
	// answer: entry_riot's reason.
	PendingChoiceEntryReadAhead: true,
	// CR 508.4, CR 614.12a. What a creature put onto the battlefield
	// attacking attacks is chosen as it enters, with the CR 614
	// pipeline suspended on the answer: entry_read_ahead's reason.
	PendingChoiceEntryAttackTarget: true,
	// ADR 0098: "if this would enter, you may discard a land card
	// instead" and "sacrifice a Forest instead". The same reason: the
	// entry is suspended on the answer.
	PendingChoiceEntryDiscardFromHand: true,
	PendingChoiceEntrySacrifice:       true,
	// ADR 0170: "as this enters, put a counter on an artifact you
	// control" (Phylactery Lich). The entry is suspended on the answer.
	PendingChoiceEntryChoosePermanents: true,
	// ADR 0170 amendment 2026-11-30: "as this enters, you may put two
	// cards your opponents own from exile into their owners'
	// graveyards" (Ulamog's Despoiler). The entry is suspended on the
	// answer.
	PendingChoiceEntryExileToGraveyard: true,
	// ADR 0170 amendment 2026-12-01: "as this creature enters, exile X
	// creature cards from your graveyard" and the per-card counter
	// question that follows it (Frankenstein's Monster). The entry is
	// suspended on each answer.
	PendingChoiceEntryExileFromGraveyard: true,
	// S82 GAP12: "you may exile a creature card from your graveyard or
	// hand" (Werewhat). The entry is suspended on the answer.
	PendingChoiceEntryExileFromGraveyardOrHand: true,
	PendingChoiceEntryCounterKind:              true,
	// ADR 0115 decision 3, CR 704.3. The CR 903.9a question is a
	// state-based action, and CR 704.3 performs every state-based
	// action before any player gets priority, so the table waits.
	PendingChoiceCommanderReturn: true,
	// ADR 0188 Decision 12, CR 616.1. The which-skip question pauses
	// the turn change itself: the old turn is over and the next has not
	// begun, so there is nothing a table could walk on to.
	PendingChoiceTurnSkipOrder: true,
	// #6101: the chosen player's colour is the rest of the activator's
	// mana ability, as a mana_pick's is.
	PendingChoiceManaForPlayer: true,
}

// ChoiceBlocksTable is THE question "does an unanswered prompt of this
// kind stop the table?", and the only place it is answered. The engine
// gates advance_step / pass_priority / pass_turn on it
// (blockingChoiceLocked, below) and `internal/legal` decides whether to
// enumerate a seat's ordinary moves with it
// (legal.anyBlockingChoiceOpen). A second copy of this judgement is
// what #794 was.
//
// Deny by default: a kind missing from choiceGateDecisions blocks. The
// failure mode of the wrong default is a table that waits, not a table
// that silently loses a decision — and
// TestEveryChoiceKindIsClassifiedAndEnumerated (internal/legal) fails
// until the new kind is given a row here anyway.
func ChoiceBlocksTable(kind PendingChoiceKind) bool {
	blocks, ok := choiceGateDecisions[kind]
	return !ok || blocks
}

// ChoicePromptBlocksTable is ChoiceBlocksTable for one live prompt:
// the kind's answer, unless the prompt is guarding an object still on
// the stack (#951) or is owed before the current step can end (#997).
//
// Everything that asks "does this stop the table" about an OUTSTANDING
// choice goes through here (blockingChoiceLocked below, and
// legal.anyBlockingChoiceOpen), so the per-prompt narrowings cannot
// drift from the kind's answer the way #794's second list did.
// ChoiceBlocksTable stays the answer for a KIND, which is what the
// classification gate tests and what an author reasons about.
//
// Both narrowings are ONE-WAY: they can only make a prompt block, so
// the deny-by-default direction is intact and a kind classified
// `true` is unaffected by anything either of them says.
//
// A method on *Game since #951, because both narrowings are questions
// about the BOARD — is the guarded object still on the stack, is the
// cursor still in the step that asked? — and the answers have to be
// re-read rather than frozen at the moment the prompt was queued.
// That is also what stops either of them wedging a table: a halt that
// cannot outlive the thing it is about cannot outlive its answer
// either. Keeping them inside this one predicate is the whole of
// #794's lesson: the engine gate and `internal/legal` must not each
// work it out.
func (g *Game) ChoicePromptBlocksTable(c *PendingChoice) bool {
	if c == nil {
		return false
	}
	if ChoiceBlocksTable(c.Kind) {
		return true
	}
	return g.choiceGuardsALiveStackItem(c) || g.choiceOwedBeforeTheStepEnds(c)
}

// KnownChoiceKind reports whether this binary knows a pending-choice
// kind: whether the gate classifies it, which
// TestEveryChoiceKindIsClassifiedAndEnumerated (internal/legal) holds
// true of every kind declared in this package. A restore point naming
// any other kind was written by a newer binary and is refused
// (ErrUnknownEffectKey, ADR 0115 §8): a prompt nobody here can answer
// would wedge the table.
func KnownChoiceKind(kind PendingChoiceKind) bool {
	_, ok := choiceGateDecisions[kind]
	return ok
}

// ClassifiedChoiceKinds lists every kind the gate has an explicit
// decision for, so a test can hold that list against the kinds
// declared in this package and fail on one that was never classified.
// Order is unspecified.
func ClassifiedChoiceKinds() []PendingChoiceKind {
	out := make([]PendingChoiceKind, 0, len(choiceGateDecisions))
	for kind := range choiceGateDecisions {
		out = append(out, kind)
	}
	return out
}

// blockingChoiceLocked returns the first outstanding choice whose kind
// blocks the table, or nil when the table is free to move. Queue
// order, so the error names the prompt that has been waiting longest.
// Caller must hold g.mu.
func (g *Game) blockingChoiceLocked() *PendingChoice {
	for _, c := range g.PendingChoices {
		if c == nil {
			continue
		}
		if !g.ChoicePromptBlocksTable(c) {
			continue
		}
		return c
	}
	return nil
}

// choicePendingErrorLocked builds the refusal for an outstanding
// choice. Caller must hold g.mu (it reads the choice in place).
func choicePendingErrorLocked(c *PendingChoice) error {
	return &ChoicePendingError{
		ChoiceID: c.ID,
		Kind:     c.Kind,
		Chooser:  c.Chooser,
		Reason:   c.Reason,
	}
}

// refuseWhileTriggersWaitLocked is the gate's answer for a cast, a land
// play and a non-mana activation (#9885): refused, nothing paid, while
// a triggered ability is still waiting to be put on the stack behind a
// prompt that blocks the table — a trigger_order prompt above all.
//
// CR 117.5: each time a player would receive priority, the triggered
// abilities that have triggered are put on the stack first, and CR
// 603.3b's ordering is part of putting them there. Until that is done
// nobody has priority, so nobody may cast or activate (CR 117.1a,
// CR 602.2). Before #9885 a fetch land cracked while the order prompt
// was showing was paid and put on the stack at once, and the landfall
// triggers it was answering then went ABOVE it: it resolved last.
//
// Both halves are needed. A blocking prompt with nothing pending is a
// resolution-time question, which has its own gates (search_activate,
// scry_cast, the resolution cast routes) and the deliberate looseness
// of the parks (#1397, assist); pending triggers with no prompt open
// are put on the stack before anyone acts anyway. Mana abilities are
// not asked: they use no stack and may be activated while paying
// (CR 605.3a).
//
// Caller must hold g.mu.
func (g *Game) refuseWhileTriggersWaitLocked() error {
	if len(g.PendingTriggers) == 0 {
		return nil
	}
	if c := g.blockingChoiceLocked(); c != nil {
		return choicePendingErrorLocked(c)
	}
	return nil
}
