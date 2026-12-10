package game

import (
	"errors"
	"fmt"
	"slices"
	"sync"

	"github.com/google/uuid"
)

// entry_card_choice.go — a CARD choice inside an entry replacement
// (CR 614.1a / 614.1c / 614.12a / 614.13). Three printed shapes, one
// mechanism:
//
//	"As this land enters, you may reveal an Island or Swamp card from
//	 your hand. If you don't, this land enters tapped."   (the ten
//	 reveal-lands, #1198, ADR 0013 §5z)
//	"If this artifact would enter, you may discard a land card instead.
//	 If you do, put this artifact onto the battlefield. If you don't,
//	 put it into its owner's graveyard."                   (Mox Diamond,
//	 #1744, ADR 0098)
//	"If this land would enter, sacrifice a Forest instead. If you do,
//	 put this land onto the battlefield. If you don't, put it into its
//	 owner's graveyard."                                   (Heart of
//	 Yavimaya and six more, ADR 0098 Decision 11)
//
// entry_choice.go's sibling, and deliberately its mirror image: the
// same replacement with a decision inside it, the same pre-push pause,
// the same resume — with a CARD where the shockland has a number. The
// declaration's Replace is always the "you didn't" branch (enters
// tapped; goes to the graveyard); naming cards is what AVOIDS it. That
// inversion is EntryLifeCost's, and it is why declineIsReplace
// (replacements.go) lists both.
//
// ADR 0170 adds a fourth shape: a choice of OTHER permanents that the
// engine does nothing to. The declaration's Then acts on them instead:
//
//	"As this creature enters, put a phylactery counter on an artifact
//	 you control."                                         (Phylactery
//	 Lich, #1893)
//	"As Sin enters, remove all counters from any number of artifacts,
//	 creatures, and enchantments. Sin enters with X +1/+1 counters on
//	 it, where X is twice the number of counters removed this way."
//	                                                       (Sin,
//	 Unending Cataclysm)
//
// Everything here runs PRE-push, so what is replaced is the
// permanent's entry itself: a Mox Diamond that is not paid for never
// enters (its 2008-05-01 ruling), triggers nothing that watches an
// entry, and is never tappable in response.
//
// # What the action does
//
//   - Reveal moves nothing (CR 701.20b). The card is still in hand when
//     the land finishes entering.
//   - Discard goes through discardCardsLocked with DiscardCauseEffect
//     (CR 701.9a; Library of Leng's 2004-10-04 ruling: its replacement
//     applies "any time a spell or ability has you discard as part of
//     its effect"). So RepEventDiscard opens and EventDiscardCard fires.
//   - Sacrifice goes through SacrificeAllKeyedForEffect: one simultaneous
//     exit, EventSacrifice for each permanent.
//
// A discard or a sacrifice can PAUSE — Library of Leng's "may", an
// ordering between two discard replacements, CR 903.9 on a commander.
// The paused ENTRY is carried across that pause in a frozen copy
// (freezeEntryChoiceLocked), cloned again each time the continuation runs,
// so an undo into the inner prompt replays the entry rather than
// sharing it with the live game (ADR 0098 Decision 3).

// PendingChoiceEntryRevealFromHand is the "as this enters, you may
// reveal a card from your hand" prompt (#1198).
//
// The three entry kinds carry the CHOOSE-CARDS payload — {card_ids},
// ChooseMin / ChooseMax, and a live zone their kind names (liveZone) — so
// checkChooseCardsPicksLocked (#1017) stays the one copy of "would
// this answer be accepted", shared with the submit path and with the
// enumerator through ChooseCardsPickLegalLocked. All three are
// isCardSetPickKind members.
//
// They are separate KINDS rather than one kind with a flag, because
// the SIGN differs for a bot: a revealed card is kept, so any reveal
// beats none; a discarded or sacrificed card is spent. The client's
// sentence differs too, and the kind is what it renders from.
const PendingChoiceEntryRevealFromHand PendingChoiceKind = "entry_reveal_from_hand"

// PendingChoiceEntryDiscardFromHand is "if this would enter, you may
// discard <a card> instead" (Mox Diamond, ADR 0098). Its floor is
// zero: an empty answer is the decline, which puts the permanent into
// its owner's graveyard.
const PendingChoiceEntryDiscardFromHand PendingChoiceKind = "entry_discard_from_hand"

// PendingChoiceEntrySacrifice is "if this would enter, sacrifice
// <N permanents> instead" (Heart of Yavimaya, Lotus Vale, ADR 0098
// Decision 11). It is not a "may": its floor and ceiling are both N,
// and the only way not to sacrifice is to be unable to, which the
// offer settles inline without asking. Its candidates are public
// permanents, so it is not redacted.
const PendingChoiceEntrySacrifice PendingChoiceKind = "entry_sacrifice"

// PendingChoiceEntryChoosePermanents is "as this enters, <do something
// to> <permanents you choose>" (ADR 0170, #1893): Phylactery Lich's
// artifact, Sin's any number of artifacts, creatures and enchantments.
// The engine does nothing to what is named; the declaration's Then
// does, before the permanent is on the battlefield. Its candidates are
// public permanents, so it is not redacted, and ChooseSuggested carries
// the declaration's recommended answer for the client and the bot.
const PendingChoiceEntryChoosePermanents PendingChoiceKind = "entry_choose_permanents"

// PendingChoiceEntryExileToGraveyard is "as this enters, you may put
// <N> cards your opponents own from exile into their owners'
// graveyards. If you do, ..." (Ulamog's Despoiler, ADR 0170 amendment
// 2026-11-30). Its candidates are cards in exile, a public zone shared
// by every player (CR 400.1), so it is not redacted.
const PendingChoiceEntryExileToGraveyard PendingChoiceKind = "entry_exile_to_graveyard"

// PendingChoiceEntryExileFromGraveyard is "as this creature enters,
// exile X creature cards from your graveyard. If you can't, put this
// creature into its owner's graveyard instead" (Frankenstein's Monster,
// ADR 0170 amendment 2026-12-01). Not a "may": its floor and ceiling are
// both X, and with fewer than X candidates the offer applies Replace
// without asking, as a sacrifice's does. Its candidates are cards in the
// chooser's own graveyard, a public zone (CR 404.2), so it is not
// redacted.
const PendingChoiceEntryExileFromGraveyard PendingChoiceKind = "entry_exile_from_graveyard"

// PendingChoiceEntryExileFromGraveyardOrHand is "as this enters, you may
// exile a <card> from your graveyard or hand. If you do, ..." (Werewhat,
// S82 GAP12). A "may": its floor is zero, and the empty answer is the
// decline. Its candidates are cards in the chooser's own graveyard (public)
// and hand (hidden), so it is redacted for every other seat as a hand pick
// is.
const PendingChoiceEntryExileFromGraveyardOrHand PendingChoiceKind = "entry_exile_from_graveyard_or_hand"

// isEntryCardChoiceKind reports the six kinds whose continuation is
// a paused CR 614 ENTRY. The stale-candidate prune and the chained
// resolver both leave them alone: dropping one would strand the entry
// it is pausing, and none of them can need the prune (see
// pruneCardSetChoicesLocked).
func isEntryCardChoiceKind(kind PendingChoiceKind) bool {
	switch kind {
	case PendingChoiceEntryRevealFromHand, PendingChoiceEntryDiscardFromHand, PendingChoiceEntrySacrifice,
		PendingChoiceEntryChoosePermanents, PendingChoiceEntryExileToGraveyard, PendingChoiceEntryExileFromGraveyard,
		PendingChoiceEntryExileFromGraveyardOrHand:
		return true
	}
	return false
}

// EntryCardAction is what an EntryCardChoice does with the cards it
// names. The zero value is a reveal, so the ten reveal-lands declare
// nothing new.
type EntryCardAction string

const (
	// EntryCardReveal shows a card from the chooser's hand
	// (CR 701.20). Nothing moves.
	EntryCardReveal EntryCardAction = ""
	// EntryCardDiscard discards cards from the chooser's hand
	// (CR 701.9a), as an effect.
	EntryCardDiscard EntryCardAction = "discard"
	// EntryCardSacrifice sacrifices permanents the chooser controls
	// (CR 701.21a), as an effect.
	EntryCardSacrifice EntryCardAction = "sacrifice"
	// EntryCardChoose names permanents on the battlefield and does
	// nothing to them itself (ADR 0170). Then is the whole effect
	// ("put a phylactery counter on", "remove all counters from").
	// There is no "if you don't": Replace is normally nil, and an empty
	// answer (or no candidates) skips Then.
	EntryCardChoose EntryCardAction = "choose"
	// EntryCardExileToGraveyard puts cards from exile into their owners'
	// graveyards (ADR 0170 amendment 2026-11-30, Ulamog's Despoiler), as
	// one simultaneous move. It can pause on a replacement's prompt, so
	// "if you do" is decided by the cards that really reached a
	// graveyard, as a discard's is.
	EntryCardExileToGraveyard EntryCardAction = "exile_to_graveyard"
	// EntryCardExileFromGraveyard exiles cards from the chooser's own
	// graveyard (CR 701.13a; ADR 0170 amendment 2026-12-01, Frankenstein's
	// Monster), as one simultaneous move. Not a "may": Min == Max, and a
	// shortfall is decided by the offer before any prompt exists, as a
	// sacrifice's is. The cards that really reached exile are "exiled
	// this way": one a replacement sent elsewhere is not.
	EntryCardExileFromGraveyard EntryCardAction = "exile_from_graveyard"
	// EntryCardExileFromGraveyardOrHand exiles cards from the chooser's own
	// graveyard or hand (CR 701.13a; S82 GAP12, Werewhat's "you may exile a
	// creature card from your graveyard or hand"). A "may": 0..Max. The
	// cards that really reached exile are "exiled this way", and
	// ReplacementEvent.EntryExiledFromHand says how many of the named ones
	// were in the hand.
	EntryCardExileFromGraveyardOrHand EntryCardAction = "exile_from_graveyard_or_hand"
)

// EntryCardChoice is the declaration on ReplacementEffect: "as this
// permanent enters (or: if it would enter), <Action> <Min..Max cards
// matching Matches>; if you don't, <Replace>."
//
// The inversion is EntryLifeCost's and it is why this is not
// Optional: an Optional "yes" APPLIES the replacement, and here naming
// cards is what AVOIDS it.
type EntryCardChoice struct {
	// Action is what happens to the named cards. The zero value is a
	// reveal.
	Action EntryCardAction

	// Matches is the clause's filter — "an Island or Swamp card",
	// "a land card", "an untapped Mountain". Nil admits every
	// candidate.
	//
	// A function of the CARD and of nothing else, which is
	// ChooseCardsPrompt.Validate's rule for its reason: the predicate
	// runs on the submit path under the write lock and, through
	// ChooseCardsPickLegalLocked, inside legal.EnumerateFor under the
	// READ lock. It must not write through the Card it is handed and
	// must not capture a *Game or a pointer into a zone.
	//
	// For a reveal or a discard it reads a card in a HAND, where no
	// layer has been applied, so it sees printed characteristics. For
	// a sacrifice it reads a permanent, so Card.IsLand / HasSubtype
	// answer from its effective characteristics: an Urborg-made Swamp
	// is a Swamp for Lake of the Dead.
	Matches func(c Card) bool

	// TreatedSubtype also admits a token the chooser treats as a token
	// of this subtype (S82 GAP12, token_treatment.go): "Devour Food 3"
	// under Bin Chicken's "treat Junk tokens as though they were Food
	// tokens". Empty admits nothing more than Matches does. Data, read
	// with the chooser in hand as the candidates are listed.
	TreatedSubtype string

	// Min and Max bound the answer. A reveal or a discard is "you MAY
	// … a card": 0..1, and the zero floor makes the empty answer the
	// enumerator's AlwaysLegal move. A sacrifice is not a "may": Min
	// == Max == N, and with fewer than Min candidates the offer applies
	// Replace without asking (Lotus Vale with one untapped land).
	//
	// Max <= 0 is read as 1.
	Min, Max int

	// Question is the prompt's header — the card's own sentence.
	// Falls back to ReplacementEffect.PromptQuestion and then Label.
	Question string

	// Then, when set, runs after the action has happened and before
	// the apply-loop is re-entered, with the cards it named in the
	// order the chooser submitted them. Never called for a decline.
	// For a discard or a sacrifice it is handed the cards that really
	// left (discardedThisWayLocked / sacrificedThisWayLocked).
	//
	// `ev` is the paused ENTRY (ADR 0170). Then may change how the
	// permanent enters (ev.AddCounterAtETB for "it enters with X +1/+1
	// counters"), and since nothing has seen the permanent yet, those
	// counters are on it as it arrives (CR 614.1c, 614.12).
	//
	// Then runs while the entry is paused, so whatever it does to OTHER
	// objects must settle inline: use the MustSettleNow forms
	// (AddCounterByMustSettleNowForEffect). A primitive that can pause
	// here would let the entry finish before its own prompt is
	// answered.
	//
	// Runs with g.mu held.
	Then func(g *Game, ev *ReplacementEvent, picked []uuid.UUID) error

	// AnyController widens an EntryCardChoose's candidates from the
	// permanents the chooser controls to every permanent on the
	// battlefield ("any number of artifacts, creatures, and
	// enchantments"). Only meaningful for EntryCardChoose.
	AnyController bool

	// Bounce makes an EntryCardChoose "as this enters, you may return a
	// <permanent> you control to its owner's hand. If you do, ..." (Rescuer
	// Sphinx): the named permanents are returned like a sacrifice is (a hand
	// is a CR 903.9 destination, so the return can pause and the entry waits
	// for it), and Then runs only when every one of them really reached a
	// hand. A return that did not happen is the decline branch, so there is
	// no "if you do" payoff.
	Bounce bool

	// SuggestKey, when set, names an EntryChoiceSuggestion filed with
	// RegisterEntryChoiceSuggestion: the declaration's recommended
	// answer to an EntryCardChoose prompt. It rides the prompt as
	// ChooseSuggested (proliferate's field, #2525): the client
	// pre-selects it, the enumerator always offers it, and the
	// heuristic bot answers with it. A default, never a rule.
	//
	// A KEY rather than a func (state triggers' reason, ADR 0107 §1):
	// the declaration gains no closure for the ADR 0041 ratchet.
	SuggestKey string

	// AnyNumber makes this a sacrifice of "any number of" matching
	// permanents, zero included (CR 702.82a, devour): the floor is Min
	// (normally 0), the ceiling is however many candidates exist, and
	// "if you do" does not apply — whatever really left is what counts.
	// An empty answer, or no candidates, declines without running
	// Replace beyond whatever the declaration set (devour sets none).
	// Only meaningful for EntryCardSacrifice.
	AnyNumber bool

	// Devour is CR 702.82a's N: when positive, every creature really
	// sacrificed adds N +1/+1 counters to the ENTRY (ev.AddCounterAtETB,
	// so Doubling Season and Hardened Scales see them) and one to
	// ReplacementEvent.EntersDevoured, which the landing copies onto
	// Card.Devoured for CR 702.82b. It is data, not a hook, so the
	// declaration carries no closure a restore point would have to
	// rebuild. Only meaningful with AnyNumber.
	Devour int

	// DevourX is "Devour X, where X is the number of creatures devoured
	// this way" (Thromok the Insatiable, #6267): N is the number of
	// creatures really sacrificed, so k creatures buy k*k +1/+1 counters
	// (CR 702.82a). Data for Devour's reason; Devour is ignored beside
	// it. Only meaningful with AnyNumber.
	DevourX bool

	// DevourDraw and DevourLife are what a creature's own "for each
	// creature it devoured" ability pays per sacrificed creature
	// (Skullmulcher draws one, Marrow Chomper gains two). They do
	// nothing in the engine, whose trigger reads Card.Devoured; they
	// are on the declaration so the prompt can say what each creature
	// is worth (PendingChoice.DevourOffer) to a seat that cannot read
	// the entering card's text. Only meaningful with Devour.
	DevourDraw, DevourLife int

	// OpponentsOwn narrows an EntryCardExileToGraveyard's candidates to
	// the exiled cards an opponent of the chooser owns ("two cards your
	// opponents own from exile"). Every other player is an opponent in a
	// free-for-all game. Only meaningful for
	// EntryCardExileToGraveyard.
	OpponentsOwn bool

	// AllOrNone makes a "may" whose only answers are none or exactly Max
	// ("you may put TWO cards ..."): a partial answer is refused, and with
	// fewer than Max candidates the offer declines without asking. The
	// floor of the prompt stays zero, so declining is still the
	// enumerator's AlwaysLegal answer.
	AllOrNone bool

	// CountIsX makes the clause's count the X of the spell the permanent
	// was as it resolved ("exile X creature cards from your graveyard"):
	// Min and Max are both that X (CR 107.3m: an entry replacement that
	// refers to X uses the spell's X). An entry that was not a resolving
	// spell has X = 0 (CR 107.3g), and a count of zero asks nothing and
	// applies neither branch: exiling no cards is always possible. Only
	// meaningful for EntryCardExileFromGraveyard.
	CountIsX bool

	// CounterPerCard is "for each card <acted on> this way, this permanent
	// enters with a <one of these> counter on it" (Frankenstein's Monster's
	// "+2/+0, +1/+1, or +0/+2 counter"): after the action, the chooser picks
	// one of these counter kinds once per card that really moved, each
	// answer its own entry_counter_kind prompt, and the entry waits on the
	// whole chain (CR 614.1c, 614.12). Each name must be a P/T counter
	// (ParsePTCounter). Data, not a closure. Only meaningful for
	// EntryCardExileFromGraveyard.
	CounterPerCard []string

	// DevourTally is a creature type whose devoured creatures are counted
	// apart from the rest (Voracious Dragon's "the number of Goblins it
	// devoured"): each creature sacrificed to the devour that has the type
	// adds one to ReplacementEvent.EntersDevouredTally, which the landing
	// copies onto Card.DevouredTally. Data, read with DevouredTallyBy. Only
	// meaningful with Devour; empty tallies nothing.
	DevourTally string
}

// zone is where the choice's candidates live.
func (s *EntryCardChoice) zone() ZoneKind {
	if s.Action == EntryCardSacrifice || s.Action == EntryCardChoose {
		return ZoneBattlefield
	}
	if s.Action == EntryCardExileToGraveyard {
		return ZoneExile
	}
	if s.Action == EntryCardExileFromGraveyard || s.Action == EntryCardExileFromGraveyardOrHand {
		// The or-hand pick's live zone is the graveyard; its hand
		// candidates are accepted beside it (pickStillInPickZoneLocked).
		return ZoneGraveyard
	}
	return ZoneHand
}

// kind is the prompt kind the choice queues.
func (s *EntryCardChoice) kind() PendingChoiceKind {
	switch s.Action {
	case EntryCardDiscard:
		return PendingChoiceEntryDiscardFromHand
	case EntryCardSacrifice:
		return PendingChoiceEntrySacrifice
	case EntryCardChoose:
		return PendingChoiceEntryChoosePermanents
	case EntryCardExileToGraveyard:
		return PendingChoiceEntryExileToGraveyard
	case EntryCardExileFromGraveyard:
		return PendingChoiceEntryExileFromGraveyard
	case EntryCardExileFromGraveyardOrHand:
		return PendingChoiceEntryExileFromGraveyardOrHand
	}
	return PendingChoiceEntryRevealFromHand
}

// maxOrOne is Max with Bounds' reading of a non-positive Max.
func (s *EntryCardChoice) maxOrOne() int {
	if s.Max <= 0 {
		return 1
	}
	return s.Max
}

// bounds normalises Min and Max against the candidate count.
func (s *EntryCardChoice) bounds(candidates int) (lo, hi int) {
	hi = s.Max
	if hi <= 0 {
		hi = 1
	}
	lo = s.Min
	if lo < 0 {
		lo = 0
	}
	if (s.Action == EntryCardSacrifice || s.Action == EntryCardChoose) && s.AnyNumber {
		return lo, candidates
	}
	if s.Action == EntryCardSacrifice || s.Action == EntryCardExileFromGraveyard {
		// Not a "may": the count is fixed, and a shortfall is decided
		// by the offer before any prompt exists.
		return lo, hi
	}
	if hi > candidates {
		hi = candidates
	}
	if lo > hi {
		lo = hi
	}
	return lo, hi
}

// offerEntryCardChoiceLocked handles an applicable replacement whose
// decline condition is "you didn't <reveal / discard / sacrifice>".
// Returns true when a prompt was queued and the caller should bail
// with errReplacementPending.
//
// Returns false when no prompt is possible, and applies Replace — the
// "you didn't" branch — inline. The cases are
// offerEntryLifePaymentLocked's one for one:
//
//   - nothing the clause admits, or (for a sacrifice) fewer than it
//     needs. Asking a question whose only answer is "no" is worse than
//     not asking.
//   - the entry can't be resumed (ReplacementEvent.entryResumable) —
//     since #1322 only the sandbox move_card verb. ADR 0098 owner
//     decision 6: a Mox Diamond dragged onto the battlefield goes to
//     its owner's graveyard, as a reveal-land dragged there enters
//     tapped.
//   - the chooser can't be identified, or has left the game
//     (CR 800.4a).
//
// Caller must hold g.mu.
func (g *Game) offerEntryCardChoiceLocked(ev *ReplacementEvent, chosen activeReplacement) bool {
	spec := chosen.effect.EntryCardChoice
	if spec != nil && spec.CountIsX {
		x := g.EntryCastCountsForEffect(ev).X
		if x <= 0 {
			// CR 107.3m, 107.3g: X is 0, so the clause names no card.
			// Exiling none is always possible: neither branch applies.
			g.markReplacementAppliedLocked(ev, chosen.id)
			return false
		}
		fixed := *spec
		fixed.Min, fixed.Max = x, x
		spec = &fixed
	}
	chooser := g.entryChoicePlayerLocked(ev, chosen)
	if spec != nil && ev.entryResumable && !g.chooserGoneLocked(chooser) {
		candidates := g.entryChoiceCandidatesLocked(ev, spec, chooser)
		lo, _ := spec.bounds(len(candidates))
		if spec.AllOrNone && len(candidates) < spec.maxOrOne() {
			// "You may put two": with one candidate it can't be done,
			// and the only answer is the decline.
			candidates = nil
		}
		if len(candidates) > 0 && len(candidates) >= lo {
			if g.queueEntryCardChoicePromptLocked(ev, chosen, spec, chooser, candidates) {
				return true
			}
		}
	}
	g.markReplacementAppliedLocked(ev, chosen.id)
	g.runEntryChoiceDeclineLocked(ev, chosen)
	return false
}

// runEntryChoiceDeclineLocked runs the effect's Replace — the "you
// didn't" branch — and logs rather than returns its error, the way
// every inline Replace in the apply-loop does.
//
// Caller must hold g.mu.
func (g *Game) runEntryChoiceDeclineLocked(ev *ReplacementEvent, chosen activeReplacement) {
	if chosen.effect.Replace == nil {
		return
	}
	if err := chosen.effect.Replace(ev, g, chosen.source); err != nil {
		g.EmitEvent(Event{Kind: EventEffectError, ErrorMsg: err.Error()})
	}
}

// entryChoiceCandidatesLocked is every card the clause admits, in zone
// order: the chooser's hand for a reveal or a discard, the permanents
// the chooser controls for a sacrifice or a choose, and every permanent
// for a choose with AnyController (ADR 0170).
//
// CR 614.13a: "You can't choose the object that will become that
// permanent or any other object entering the battlefield at the same
// time as that object." So the entering card and every other member of
// its simultaneous entry are excluded. (A land put from a hand together
// with Mox Diamond cannot be the land it discards.)
//
// The list is FROZEN here and re-checked against the live zone on
// submit (pickStillInPickZoneLocked). Nothing can move a candidate
// while the prompt is open — an open choice stops priority — so the
// re-check is the backstop rather than the mechanism.
//
// Caller must hold g.mu.
func (g *Game) entryChoiceCandidatesLocked(ev *ReplacementEvent, spec *EntryCardChoice, chooser uuid.UUID) []uuid.UUID {
	entering := map[uuid.UUID]bool{ev.CardID: true}
	if ev.entryTail != nil && ev.entryTail.batch != nil {
		for _, m := range ev.entryTail.batch.members {
			entering[m.cardID] = true
		}
	}
	var pool []Card
	if spec.zone() == ZoneBattlefield {
		for _, c := range g.Battlefield.Cards {
			if c.Controller == chooser || (spec.Action == EntryCardChoose && spec.AnyController) {
				pool = append(pool, c)
			}
		}
	} else if spec.zone() == ZoneExile {
		// CR 400.1: one exile zone, shared by all players. "Your opponents own" is read
		// off Owner, never Controller: a card in exile has no controller.
		if g.Exile != nil {
			for _, c := range g.Exile.Cards {
				if !spec.OpponentsOwn || (c.Owner != chooser && c.Owner != uuid.Nil) {
					pool = append(pool, c)
				}
			}
		}
	} else if spec.zone() == ZoneGraveyard {
		// "From your graveyard": the chooser's own pile only.
		if p := g.playerByIDLocked(chooser); p != nil && p.Graveyard != nil {
			pool = append(pool, p.Graveyard.Cards...)
		}
		// "From your graveyard or hand" (S82 GAP12): and the hand after it.
		if p := g.playerByIDLocked(chooser); spec.Action == EntryCardExileFromGraveyardOrHand && p != nil && p.Hand != nil {
			pool = append(pool, p.Hand.Cards...)
		}
	} else if p := g.playerByIDLocked(chooser); p != nil && p.Hand != nil {
		pool = p.Hand.Cards
	}
	out := make([]uuid.UUID, 0, len(pool))
	for _, c := range pool {
		if entering[c.InstanceID] {
			continue
		}
		if spec.Matches != nil && !spec.Matches(c) &&
			(spec.TreatedSubtype == "" || !g.TokenTreatedAsForEffect(chooser, c, spec.TreatedSubtype)) {
			continue
		}
		out = append(out, c.InstanceID)
	}
	return out
}

// queueEntryCardChoicePromptLocked queues the pick and stashes the
// continuation frame the resume path re-enters with. Reports whether
// anything was queued — QueueChoiceForEffect refuses a chooser who has
// left the game (#864), and a caller that believed it would leave the
// entry paused forever.
//
// Caller must hold g.mu.
func (g *Game) queueEntryCardChoicePromptLocked(
	ev *ReplacementEvent,
	chosen activeReplacement,
	spec *EntryCardChoice,
	chooser uuid.UUID,
	candidates []uuid.UUID,
) bool {
	lo, hi := spec.bounds(len(candidates))
	question := spec.Question
	if question == "" {
		question = chosen.effect.PromptQuestion
	}
	if question == "" {
		question = chosen.effect.Label
	}
	var source uuid.UUID
	if chosen.source != nil {
		source = chosen.source.InstanceID
	}
	var suggested []uuid.UUID
	if spec.Action == EntryCardChoose {
		if suggest, ok := EntryChoiceSuggestionFor(spec.SuggestKey); ok {
			suggested = keepCandidates(suggest(g, chooser, append([]uuid.UUID(nil), candidates...)), candidates)
		}
	}
	return g.QueueChoiceForEffect(PendingChoice{
		Kind:    spec.kind(),
		Chooser: chooser,
		// FromPlayer is the chooser too — the hand, or the permanents,
		// are their own. It is what filterPendingChoices and the
		// departure sweep read to tell a question about somebody
		// else's material from one about the asker's own (#961).
		FromPlayer:      chooser,
		Count:           hi,
		Source:          source,
		Reason:          question,
		ChooseCards:     append([]uuid.UUID(nil), candidates...),
		ChooseMin:       lo,
		ChooseMax:       hi,
		ChooseSuggested: suggested,
		// No card-set frame (#4361 S7b): the continuation of this prompt
		// is a paused replacement event, run by ResolveEntryCardChoice
		// rather than by resolveCardSetPick, and the live-zone re-check
		// reads the zone off the kind (liveZone), so
		// ChooseCardsPickLegalLocked reaches the same rule the resolver
		// does.
		ReplacementEffectIDs: []ReplacementEffectID{chosen.id},
		replacementResume: &replacementResumeFrame{
			ev:         ev,
			applicable: []activeReplacement{chosen},
		},
	}) != uuid.Nil
}

// EntryChoiceSuggestion is an EntryCardChoose declaration's recommended
// answer: a subset of `candidates` for `chooser`. Called once, as the
// prompt is queued, under the write lock. It may read the game and must
// not change it.
type EntryChoiceSuggestion func(g *Game, chooser uuid.UUID, candidates []uuid.UUID) []uuid.UUID

var entryChoiceSuggestions struct {
	sync.RWMutex
	m map[string]EntryChoiceSuggestion
}

// RegisterEntryChoiceSuggestion files `fn` under `key` for an
// EntryCardChoice.SuggestKey to name. Call it at init, from a card's
// declaration. Panics on an empty key, a nil func or a key already
// taken, as RegisterStateCondition does.
func RegisterEntryChoiceSuggestion(key string, fn EntryChoiceSuggestion) {
	if key == "" {
		panic("game: an entry-choice suggestion needs a key")
	}
	if fn == nil {
		panic(fmt.Sprintf("game: entry-choice suggestion %q has no function", key))
	}
	entryChoiceSuggestions.Lock()
	defer entryChoiceSuggestions.Unlock()
	if entryChoiceSuggestions.m == nil {
		entryChoiceSuggestions.m = make(map[string]EntryChoiceSuggestion)
	}
	if _, dup := entryChoiceSuggestions.m[key]; dup {
		panic(fmt.Sprintf("game: entry-choice suggestion %q is already registered", key))
	}
	entryChoiceSuggestions.m[key] = fn
}

// EntryChoiceSuggestionFor is the suggestion registered under key.
// False for an empty or unknown key, which suggests nothing.
func EntryChoiceSuggestionFor(key string) (EntryChoiceSuggestion, bool) {
	if key == "" {
		return nil, false
	}
	entryChoiceSuggestions.RLock()
	defer entryChoiceSuggestions.RUnlock()
	fn, ok := entryChoiceSuggestions.m[key]
	return fn, ok
}

// keepCandidates is `ids` with every member that is not in `candidates`
// dropped, and duplicates dropped, in the order `ids` gave. A
// declaration's suggestion can only recommend what the prompt offers.
func keepCandidates(ids, candidates []uuid.UUID) []uuid.UUID {
	in := make(map[uuid.UUID]bool, len(candidates))
	for _, id := range candidates {
		in[id] = true
	}
	var out []uuid.UUID
	for _, id := range ids {
		if in[id] {
			out = append(out, id)
			delete(in, id)
		}
	}
	return out
}

// ResolveEntryRevealFromHand is ResolveEntryCardChoice under the name
// #1198 gave it.
//
// Caller must NOT hold g.mu.
func (g *Game) ResolveEntryRevealFromHand(choiceID, chooserID uuid.UUID, picks []uuid.UUID) error {
	return g.ResolveEntryCardChoice(choiceID, chooserID, picks)
}

// ResolveEntryCardChoice processes a resolve_choice action for any of
// the five entry card-choice kinds. `picks` are the cards the chooser
// names:
//
//	none        — declined; the replacement fires (enters tapped, or
//	              goes to its owner's graveyard). Legal only where the
//	              floor is zero.
//	one or more — revealed, discarded or sacrificed; the replacement
//	              fires only if a discard or sacrifice did not really
//	              happen (ADR 0098 owner decision 5: "if you do" is
//	              "the card left").
//
// Validation runs BEFORE the dequeue, so a client that submits a card
// that has left the zone gets an error and can try again rather than
// losing the prompt — ResolveChooseCards' contract, through the same
// function.
//
// Either way the apply-loop is re-entered so CR 616.1f can pick up
// anything newly applicable, and the settled event is then pushed
// through the shared finisher, which puts the permanent onto the
// battlefield or — if Replace redirected it — wherever it now goes.
//
// Caller must NOT hold g.mu.
func (g *Game) ResolveEntryCardChoice(choiceID, chooserID uuid.UUID, picks []uuid.UUID) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.State != StateActive {
		return ErrGameNotActive
	}
	idx, choice := g.findChoiceLocked(choiceID)
	if idx < 0 {
		return ErrPendingChoiceNotFound
	}
	if !isEntryCardChoiceKind(choice.Kind) {
		return ErrInvalidParam
	}
	if choice.Chooser != chooserID {
		return ErrNotTheChooser
	}
	if err := g.checkChooseCardsPicksLocked(choice, picks); err != nil {
		return err
	}
	frame := choice.replacementResume
	reason := choice.Reason
	source := choice.Source
	g.dequeueChoiceLocked(idx)
	if frame == nil || frame.ev == nil || len(frame.applicable) == 0 {
		return ErrInvalidParam
	}

	ev := frame.ev
	chosen := frame.applicable[0]
	spec := chosen.effect.EntryCardChoice
	// The decision is made once per event either way, so the effect
	// is marked applied before anything else — an answer must not
	// leave the effect eligible to be gathered again on the next
	// iteration (CR 614.5).
	g.markReplacementAppliedLocked(ev, chosen.id)

	switch {
	case len(picks) == 0:
		g.runEntryChoiceDeclineLocked(ev, chosen)
	case spec != nil && spec.Action == EntryCardDiscard:
		g.freezeEntryChoiceLocked(ev, chosen)
		return g.discardCardsKeyedLocked(chooserID, append([]uuid.UUID(nil), picks...), DiscardCauseEffect, source, entryChoiceActedTail(ev, picks))
	case spec != nil && spec.Action == EntryCardSacrifice:
		g.freezeEntryChoiceLocked(ev, chosen)
		if spec.Devour > 0 || spec.DevourX {
			// S8-30: the creatures are devoured (Kresh the Bloodbraided
			// Avatar), read before they leave.
			g.emitDevouredLocked(source, picks)
		}
		return g.SacrificeAllKeyedForEffect(source, append([]uuid.UUID(nil), picks...), entryChoiceActedTail(ev, picks))
	case spec != nil && spec.Action == EntryCardExileToGraveyard:
		// ADR 0170 amendment 2026-11-30: one simultaneous move from exile
		// to the owners' graveyards. A replacement (Rest in Peace) can
		// keep a card in exile, and then "if you do" fails.
		g.freezeEntryChoiceLocked(ev, chosen)
		return g.PutCardsIntoGraveyardKeyedForEffect(append([]uuid.UUID(nil), picks...), entryChoiceActedTail(ev, picks))
	case spec != nil && spec.Action == EntryCardExileFromGraveyard:
		// ADR 0170 amendment 2026-12-01: one simultaneous move from the
		// chooser's graveyard to exile (CR 701.13a). A card a replacement
		// sends elsewhere is not "exiled this way"; a commander does reach
		// exile (CR 903.9a's return is a later state-based action).
		g.freezeEntryChoiceLocked(ev, chosen)
		return g.ExileCardsKeyedForEffect(append([]uuid.UUID(nil), picks...), entryChoiceActedTail(ev, picks))
	case spec != nil && spec.Action == EntryCardExileFromGraveyardOrHand:
		// S82 GAP12: the same simultaneous exile, from the graveyard or the
		// hand. Which zone each named card was in is read now, before it
		// moves, for "if you exiled a card from your hand this way".
		ev.EntryExiledFromHand = 0
		for _, id := range picks {
			if z := g.findCardZoneLocked(id); z != nil && z.Kind == ZoneHand {
				ev.EntryExiledFromHand++
			}
		}
		g.freezeEntryChoiceLocked(ev, chosen)
		return g.ExileCardsKeyedForEffect(append([]uuid.UUID(nil), picks...), entryChoiceActedTail(ev, picks))
	case spec != nil && spec.Action == EntryCardChoose && spec.Bounce:
		g.freezeEntryChoiceLocked(ev, chosen)
		return g.BounceCardsToHandKeyedForEffect(append([]uuid.UUID(nil), picks...), entryChoiceActedTail(ev, picks))
	case spec != nil && spec.Action == EntryCardChoose:
		// ADR 0170: nothing happens to the named permanents except what
		// Then does to them, inline, before the entry resumes.
		g.runEntryThenLocked(spec, ev, picks)
	default:
		// CR 701.20: the table sees them and is entitled to remember.
		// Through the one reveal primitive, so the knower set and the
		// grouped EventRevealCards run are the ones every other
		// reveal in the engine produces.
		g.RevealForEffect(RevealSpec{
			Player: chooserID,
			Source: source,
			Reason: reason,
			Cards:  picks,
		})
		if spec != nil {
			g.runEntryThenLocked(spec, ev, picks)
		}
	}
	return g.continueEntryAfterChoiceLocked(ev)
}

// entryChoiceAllOrNoneRefuses reports whether `picks` is a partial answer
// to an AllOrNone entry choice ("you may put two cards"): more than none
// and fewer than the clause's count. Read off the paused entry's own
// declaration, which a restored prompt regathers (frozenEntryKeyable).
func entryChoiceAllOrNoneRefuses(choice *PendingChoice, picks []uuid.UUID) bool {
	if len(picks) == 0 || choice.replacementResume == nil || len(choice.replacementResume.applicable) == 0 {
		return false
	}
	spec := choice.replacementResume.applicable[0].effect.EntryCardChoice
	return spec != nil && spec.AllOrNone && len(picks) != spec.maxOrOne()
}

// freezeEntryChoiceLocked takes an immutable copy of a paused entry and
// the effect that paused it, for a continuation that runs after an
// action that can itself pause (a discard, a sacrifice), and holds it on
// Game.frozenEntries under the event's ID until that action's keyed tail
// (entryChoiceActed) takes it back.
//
// The copy is made with cloneReplacementResume, the clone every undo
// snapshot gives a resume frame, and it is cloned AGAIN each time the
// continuation runs (thaw). So the continuation never shares a mutable
// event with the game it is running in: an undo into Library of Leng's
// prompt re-answers against a fresh copy, which is the undo contract
// every continuation in the engine keeps (ADR 0098 Decision 3).
//
// #4361 S17 (owner decision D4): the frame is data. Its event is written
// through the replacement-event mirror and its effect by
// ReplacementEffectID (GameSnapshot.FrozenEntries), so a table paused on
// the action is a restore point; before this the frame rode the action's
// closure continuation and was not.
//
// Caller must hold g.mu.
func (g *Game) freezeEntryChoiceLocked(ev *ReplacementEvent, chosen activeReplacement) {
	f := cloneReplacementResume(&replacementResumeFrame{
		ev:         ev,
		applicable: []activeReplacement{chosen},
	})
	next := make([]*replacementResumeFrame, 0, len(g.frozenEntries))
	for _, old := range g.frozenEntries {
		if old.ev.ID != ev.ID {
			next = append(next, old)
		}
	}
	g.frozenEntries = append(next, f)
}

// takeFrozenEntryLocked removes and returns the entry frozen under id, or
// nil when there is none. Copy on write: an undo snapshot sharing the
// slice keeps its own.
//
// Caller must hold g.mu.
func (g *Game) takeFrozenEntryLocked(id ReplacementEventID) *replacementResumeFrame {
	var found *replacementResumeFrame
	next := make([]*replacementResumeFrame, 0, len(g.frozenEntries))
	for _, f := range g.frozenEntries {
		if found == nil && f.ev.ID == id {
			found = f
			continue
		}
		next = append(next, f)
	}
	if found == nil {
		return nil
	}
	if len(next) == 0 {
		next = nil
	}
	g.frozenEntries = next
	return found
}

// entryChoiceActedTail is the discard's or the sacrifice's continuation:
// the frozen entry's event ID (N) and the cards named (Carry), so "if you
// do" is every named card really leaving.
func entryChoiceActedTail(ev *ReplacementEvent, picks []uuid.UUID) KeyedTail {
	return KeyedTail{Ref: entryChoiceActed, N: int(ev.ID), Carry: copyUUIDs(picks)}
}

// entryChoiceActed resumes the entry frozen under the event ID N once its
// discard or sacrifice has settled, told the cards that really moved.
var entryChoiceActed = RegisterTail("engine/entry-choice-acted", func(g *Game, o TailOutcome) error {
	frozen := g.takeFrozenEntryLocked(ReplacementEventID(o.Tail.N))
	if frozen == nil {
		return nil
	}
	return g.resumeEntryAfterActionLocked(frozen, len(o.IDs) == len(o.Tail.Carry), o.IDs)
})

// frozenEntryKeyable reports whether a frozen entry is data: its event
// is (replacementEventKeyable) and its effect can be gathered again.
//
// Caller must hold g.mu (a read lock is enough).
func (g *Game) frozenEntryKeyable(f *replacementResumeFrame) bool {
	return f != nil && f.ev != nil && len(f.applicable) == 1 &&
		applicableRegathered(f.applicable) && g.replacementEventKeyable(f.ev) &&
		// #4404: a frozen entry is named by its action's tail, not by a
		// resume key, so a batch whose kind has a key of its own (created
		// tokens, an Attraction's open) is not written frozen: a binary
		// that knows frozen entries but not those batches would restore
		// it wrong. It stays counted.
		(f.ev.entryTail == nil || entryBatchOwnKey(f.ev.entryTail.batch) == "")
}

// snapshotFrozenEntriesLocked writes Game.frozenEntries. One that is not
// data is counted instead.
//
// Caller must hold g.mu (a read lock is enough).
func (g *Game) snapshotFrozenEntriesLocked(cen *ContinuationCensus) []replacementResumeSnapshot {
	var out []replacementResumeSnapshot
	for _, f := range g.frozenEntries {
		if !g.frozenEntryKeyable(f) {
			cen.ChoiceResumeFrames++
			cen.note("an entry frozen behind its discard or sacrifice is not data")
			continue
		}
		out = append(out, *g.snapshotReplacementResume(f, cen))
	}
	return out
}

// rebuildFrozenEntryLocked is snapshotFrozenEntriesLocked's inverse for
// one frame. The effect that asked has already applied to the event (CR
// 614.5), and a gather skips an applied effect, so it is gathered with
// that mark lifted and the mark is put back.
//
// Caller must hold g.mu (write).
func (g *Game) rebuildFrozenEntryLocked(s *replacementResumeSnapshot) *replacementResumeFrame {
	open := *s
	open.Applied = nil
	for _, id := range s.Applied {
		if !slices.Contains(s.Applicable, id) {
			open.Applied = append(open.Applied, id)
		}
	}
	f := g.rebuildReplacementResumeLocked(&open)
	marks := g.replacementsAppliedThisEvent[f.ev.ID]
	for _, id := range s.Applied {
		marks[id] = true
	}
	return f
}

// thawEntryChoiceLocked returns a fresh copy of a frozen entry and its
// effect. The effect's source is re-read live: the frozen pointer
// points into a zone slice that the discard or the sacrifice may have
// shifted, and a stale *Card is the one thing a continuation must
// never dereference.
//
// Caller must hold g.mu.
func (g *Game) thawEntryChoiceLocked(frozen *replacementResumeFrame) (*ReplacementEvent, activeReplacement) {
	f := cloneReplacementResume(frozen)
	chosen := f.applicable[0]
	if chosen.source != nil {
		if c, ok := g.LookupCardForEffect(chosen.source.InstanceID); ok {
			live := c
			chosen.source = &live
		}
	}
	return f.ev, chosen
}

// resumeEntryAfterActionLocked is the continuation of a discard or a
// sacrifice an entry choice started. `done` is "if you do": every named
// card really left its zone. When it did not, Replace runs — the "you
// didn't" branch. Then the entry resumes from a fresh copy of the frozen
// event.
//
// Caller must hold g.mu.
func (g *Game) resumeEntryAfterActionLocked(frozen *replacementResumeFrame, done bool, moved []uuid.UUID) error {
	ev, chosen := g.thawEntryChoiceLocked(frozen)
	spec := chosen.effect.EntryCardChoice
	if spec != nil && (spec.AnyNumber || spec.Action == EntryCardExileFromGraveyard) {
		// "Any number of": nothing to fail at, and no "if you don't"
		// branch. What really left is the count. An exile from the
		// graveyard is the same once it is asked: "if you can't" was
		// settled by the offer (fewer than X candidates), and "for each
		// card exiled this way" counts what really reached exile.
		done = true
	}
	if !done {
		g.runEntryChoiceDeclineLocked(ev, chosen)
	} else if spec != nil {
		g.runEntryThenLocked(spec, ev, moved)
		if len(spec.CounterPerCard) > 0 && len(moved) > 0 && g.offerEntryCounterKindLocked(ev, chosen, spec.CounterPerCard, len(moved)) {
			return nil
		}
	}
	return g.continueEntryAfterChoiceLocked(ev)
}

// continueEntryAfterChoiceLocked re-enters the apply-loop for an entry
// whose own question has been answered, and settles it through the
// shared finisher — the one the other entry resumes use (#478), so a
// fetched reveal-land's search still gets its shuffle and its caller's
// Then, and a redirected Mox Diamond is moved by
// moveRedirectedEntryLocked.
//
// Caller must hold g.mu.
func (g *Game) continueEntryAfterChoiceLocked(ev *ReplacementEvent) error {
	out, err := g.applyReplacementsLocked(ev)
	if errors.Is(err, errReplacementPending) {
		// Another branch-point; the chain keeps unrolling.
		return nil
	}
	if err != nil && !errors.Is(err, ErrReplacementIterationExceeded) {
		g.clearReplacementEventLocked(ev.ID)
		return err
	}
	defer g.clearReplacementEventLocked(ev.ID)
	return g.finishSettledReplacementLocked(ev, out)
}

// applyEntersDevouredLocked is the battlefield landing's half of
// ReplacementEvent.EntersDevoured (CR 702.82a): the permanent that has
// just arrived records how many creatures it devoured, for CR 702.82b.
//
// Caller must hold g.mu in write mode.
func (g *Game) applyEntersDevouredLocked(cardID uuid.UUID, n int) {
	if n <= 0 {
		return
	}
	if c := findBattlefieldCard(g, cardID); c != nil {
		c.Devoured = n
	}
}

// applyEntersDevouredTallyLocked is applyEntersDevouredLocked's twin for the
// tallied creature type (EntryCardChoice.DevourTally).
//
// Caller must hold g.mu in write mode.
func (g *Game) applyEntersDevouredTallyLocked(cardID uuid.UUID, n int) {
	if n <= 0 {
		return
	}
	if c := findBattlefieldCard(g, cardID); c != nil {
		c.DevouredTally = n
	}
}

// DevouredTallyBy returns how many of the creatures the permanent devoured as
// it entered had the type its devour clause tallies (Voracious Dragon's
// Goblins): zero for a permanent that is not on the battlefield or tallied
// none.
//
// Caller must hold either lock.
func (g *Game) DevouredTallyBy(sourceID uuid.UUID) int {
	if c := findBattlefieldCard(g, sourceID); c != nil {
		return c.DevouredTally
	}
	return 0
}

// DevouredBy returns how many creatures the permanent devoured as it
// entered (CR 702.82b): zero for a permanent that is not on the
// battlefield or devoured nothing.
//
// Caller must hold either lock.
func (g *Game) DevouredBy(sourceID uuid.UUID) int {
	if c := findBattlefieldCard(g, sourceID); c != nil {
		return c.Devoured
	}
	return 0
}

// runEntryThenLocked runs a choice's Then and applies its devour with
// the cards that really moved. Errors are logged, not returned, like every
// other inline hook of the apply-loop. Devour is skipped when
// nothing moved.
//
// Caller must hold g.mu.
func (g *Game) runEntryThenLocked(spec *EntryCardChoice, ev *ReplacementEvent, moved []uuid.UUID) {
	if spec.Then != nil {
		if err := spec.Then(g, ev, append([]uuid.UUID(nil), moved...)); err != nil {
			g.EmitEvent(Event{Kind: EventEffectError, ErrorMsg: err.Error()})
		}
	}
	if n := spec.devourPer(len(moved)); n > 0 && len(moved) > 0 {
		ev.EntersDevoured += len(moved)
		if spec.DevourTally != "" {
			for _, id := range moved {
				if z, pos := g.locateCardLocked(id); z != nil && pos >= 0 && z.Cards[pos].HasSubtypeWord(spec.DevourTally) {
					ev.EntersDevouredTally++
				}
			}
		}
		ev.AddCounterAtETB(CounterPlusOne, n*len(moved))
	}
}

// devourPer is CR 702.82a's N for a devour that sacrificed `k`
// creatures: the declared N, or k itself for Devour X (#6267). Zero for
// a choice that is not a devour.
func (s *EntryCardChoice) devourPer(k int) int {
	if s.DevourX {
		return k
	}
	return s.Devour
}
