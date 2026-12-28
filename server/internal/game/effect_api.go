package game

import (
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/google/uuid"
)

// effect_api.go is the exported "locked-context" API that the
// server/internal/cards/effects package calls from inside an
// already-locked mutation frame (the resolution path holds g.mu
// write). Every method here assumes the caller holds g.mu — calling
// a public locking mutator from within a resolution would deadlock.
//
// The naming convention is `XxxForEffectLocked`. Each method is a
// thin wrapper over existing internal helpers that also emits the
// right Event so consumers of Game.Events see primitive-grained
// mutations without having to pattern-match on paired ZoneMove +
// counter events.
//
// Added in S14 sub-PR 2 as the surface the declarative card catalog
// reaches through. Not part of the external HTTP/WS API — the
// resolution path and unit tests are the only callers.

// PlayerByIDForEffect looks up a player by ID without touching the
// lock. Returns nil if no player with that ID is seated. Used by
// primitives to verify target legality and route graveyard moves.
func (g *Game) PlayerByIDForEffect(id uuid.UUID) *Player {
	return g.playerByIDLocked(id)
}

// InSameSimultaneousExitForEffect reports whether both cards belong to
// the currently published battlefield exit. Event.Batch spans an entire
// resolution, so it cannot answer this question for graveyard watchers.
// Both IDs are checked because an outer exit can stay published while
// its continuation performs a later instruction. Caller must hold g.mu.
func (g *Game) InSameSimultaneousExitForEffect(a, b uuid.UUID) bool {
	_, first := g.simultaneousExitCardLocked(a)
	_, second := g.simultaneousExitCardLocked(b)
	return first && second
}

// TurnsBegunFor reports the per-seat turn count from an already-locked
// effect callback. It is the card-facing meaning of "your Nth turn".
func (g *Game) TurnsBegunFor(player uuid.UUID) int {
	return g.turnsBegunForLocked(player)
}

// IsExtraTurn reports whether the current turn came from an effect.
// Like the rest of this file, it is for already-locked card callbacks.
func (g *Game) IsExtraTurn() bool { return g.Turn.Extra }

// StackItemForEffect looks up a stack item by its ID. Returns nil
// if no such item is on the stack. Used by effects that need to
// peek at a countered spell's controller / owner before
// CounterTarget deletes the StackMeta entry (Swan Song).
func (g *Game) StackItemForEffect(id uuid.UUID) *StackItem {
	if g.StackMeta == nil {
		return nil
	}
	return g.StackMeta[id]
}

// StackItemPaidForEffect is what the announcement that put `id` on
// the stack actually paid (#761), and whether the engine charged at
// all. The zero PaidCost for an item that is not on the stack — which
// reads as "nothing was spent, and that is known", the right answer
// for an object that was never cast.
//
// The read a CAST TRIGGER needs: for a spell, the stack item's ID IS
// the card's instance ID, so EventCast.CardID is already the key.
// Vexing Bauble's "whenever a player casts a spell, if no mana was
// spent to cast it" is this accessor and PaidCost.NoManaSpent, and
// nothing else.
//
// A value, not the item, deliberately: a trigger has no business
// mutating the spell it is watching, and the record is small.
func (g *Game) StackItemPaidForEffect(id uuid.UUID) PaidCost {
	if item := g.StackItemForEffect(id); item != nil {
		return item.Paid
	}
	return PaidCost{}
}

// LookupCardForEffect returns a value copy of the card with the
// given instance ID from whichever zone holds it, plus ok=true.
// Empty Card and ok=false when the card isn't in any tracked zone.
// Used by effects that need to read a target's printed
// characteristics BEFORE moving it (Swords to Plowshares → read
// power before exile; Path to Exile → read controller before
// exile to drive the search clause).
//
// During a resolution a permanent's characteristics are current
// (#4909): under the write lock, stale layers are recomputed before the
// copy is taken, so a read sees every earlier step of the resolution it
// is part of (CR 608.2). See freshForEffectLocked.
func (g *Game) LookupCardForEffect(cardID uuid.UUID) (Card, bool) {
	z, pos := g.locateCardLocked(cardID)
	if z != nil && z.Kind == ZoneBattlefield && g.freshForEffectLocked() {
		// A pass moves no card, but it emits control changes, and
		// nothing promises their listeners leave the zone as it was.
		z, pos = g.locateCardLocked(cardID)
	}
	if z == nil {
		// #762: a token whose entry window is open is in no zone at
		// all — it is minted and not yet pushed. An entry replacement
		// reads the entering permanent through this function
		// (Urabrask the Hidden, Kismet, Thalia), so it has to be able
		// to see one. See Game.enteringTokens.
		return g.enteringTokenLocked(cardID)
	}
	if g.entryView != nil && z.Kind != ZoneBattlefield {
		// ADR 0210, CR 614.12: an entry replacement asking what the
		// entering card is reads it as it would exist on the battlefield.
		return g.viewEnteringCardLocked(z.Cards[pos]), true
	}
	return z.Cards[pos], true
}

// LastKnownCountersForEffect is the CR 603.10 LKI reader for a
// departing card's COUNTERS (#1218) — The Ozolith's "if it had
// counters on it": by the time a "creature you control leaves the
// battlefield" trigger is judged (whether it is the leaving
// permanent's OWN trigger, read off `sourceLKI`, or a BYSTANDER's,
// like Ozolith watching a permanent that is not itself), MoveCard has
// already zeroed Card.Counters on the departing card, so
// LookupCardForEffect(cardID).Counters answers "none" unconditionally
// (see zone.go). This answers what the card actually had, snapshotted
// by snapshotLKILocked in the same beat lastKnownBattlefield is.
//
// That snapshot is cleared once the exit's triggers are gathered. An
// ability that resolves later asks the same question (CR 608.2h: "the
// number of growth counters on this enchantment", #9347), so from then
// until the end of the turn the answer is the permanent's own record,
// written in the same beat (lastKnownPermanents). A card that left more
// than once this turn answers as it last left.
//
// Returns nil for a card that had no counters or was never snapshotted.
// A card still on the battlefield is not what this answers; read
// Card.Counters directly for that. Callers must not write to the map.
//
// Caller must hold g.mu.
func (g *Game) LastKnownCountersForEffect(cardID uuid.UUID) map[string]int {
	if counters, ok := g.lastKnownCounters[cardID]; ok {
		return counters
	}
	info, _ := g.LastKnownPermanentForEffect(cardID)
	return info.Counters
}

// RevealHandForEffect marks every card in the named player's hand
// as known to all seated players. Used by Thoughtseize / Duress
// style "reveals hand" effects. No-op if the player isn't seated
// or is eliminated.
func (g *Game) RevealHandForEffect(playerID uuid.UUID) {
	p := g.playerByIDLocked(playerID)
	if p == nil {
		return
	}
	for i := range p.Hand.Cards {
		for _, viewer := range g.Seats {
			p.Hand.Cards[i].AddKnower(viewer.ID)
		}
	}
}

// DiscardPrompt is the queue-side description of an effect discard —
// "target player discards two cards", "draw a card, then discard a
// card", "each opponent discards a card." A struct rather than
// positional arguments because everything except Player and N is
// optional in different combinations.
type DiscardPrompt struct {
	// Player is the discarding player, who is also the CHOOSER: per
	// CR 701.9a the player discarding picks the cards, unless the
	// effect says "at random" (DiscardRandomForEffect) or names them.
	// Thoughtseize, where a DIFFERENT player picks, is the other
	// system — QueueDiscardFromRevealedHand, see ADR 0010 §10.
	Player uuid.UUID
	// Source is the card asking. Empty is legal (test harnesses); it
	// is what names the prompt when Question is empty.
	Source uuid.UUID
	// N is the printed count.
	N int
	// HalfHand makes the count half the cards in the discarding player's
	// hand, rounded down, read as that player is asked (Pox Plague's
	// "discards half the cards in their hand"). N is ignored. Plain data,
	// so a run over several seats gives each its own count.
	HalfHand bool
	// NonlandGreatestManaValue narrows the pick to "a nonland card with
	// the greatest mana value among cards in their hand" (Citystalker
	// Connoisseur): the discarding player still chooses, among the
	// nonland cards whose mana value ties for the hand's greatest. Plain
	// data. A hand with no such card discards nothing.
	NonlandGreatestManaValue bool
	// HalfHandUp is HalfHand rounded UP (Fraying Omnipotence's "discards
	// half the cards in their hand ... Round up each time"). N is ignored.
	// Plain data, like HalfHand.
	HalfHandUp bool
	// ThirdHandUp makes the count a third of the cards in the discarding
	// player's hand, rounded up, read as that player is asked (Pox's
	// "discards a third of the cards in their hand"). N is ignored. Plain
	// data, like HalfHand.
	ThirdHandUp bool
	// UpTo makes N a ceiling rather than an exact count ("discard up
	// to two cards"), which is the difference between a floor of N
	// and a floor of zero on the underlying pick.
	UpTo bool
	// Min is the floor on the pick for the one shape where the
	// COUNT is not the whole rule: "discard two cards UNLESS you
	// discard a creature card" (Teferi Akosa of Zhalfir) accepts a
	// single card when that card is a creature, so its floor is one
	// and the set rule registered with the keyed discard-then
	// (RegisterDiscardThenRule) refuses the one-card sets that are not.
	//
	// Zero — the usual case — leaves the floor at N, or at zero with
	// UpTo. A Min above N is clamped to N, because the hand may be
	// smaller than the printed count (CR 701.9a). Min and UpTo do
	// not compose; Min wins, and no printed clause wants both.
	//
	// It exists only alongside a registered set rule. A floor below N
	// with nothing judging the SET would simply be a weaker discard, and
	// that is what UpTo is for.
	Min int
	// Question is the prompt's header. Empty composes one from the
	// source card's name, so an ordinary "discard a card" caller
	// stays a one-liner.
	Question string
	// The closure set rule and per-prompt "then" (Validate, Then) are
	// gone (#4361 S7b): a rule about the SET that no count can express
	// ("discard two cards unless you discard a creature card") is
	// registered with a keyed discard-then (RegisterDiscardThenRule), and
	// the rest of the card is that registered continuation
	// (PlayerDiscardsThenKeyedForEffect) or a run's
	// (PlayerDiscardsThenKeyedForEffect's two siblings, with a per-seat
	// tail registered by RegisterPromptRunThenLeg).

	// keyed and carry are a keyed discard-then's continuation and its
	// plain data (PlayerDiscardsThenKeyedForEffect, discard_run_keyed.go,
	// #4256). Unexported because the one entry point sets them.
	keyed ChooseCardsThen
	carry []uuid.UUID

	// Asked is the asking stack item as data (NewAskedItem, #4253), for a
	// keyed discard-then whose rest reads the item that asked: its source
	// object, its targets, its trigger. It rides the prompt and comes back
	// as DiscardsDone.Item. Ignored without PlayerDiscardsThenKeyedForEffect.
	Asked *AskedItem

	// runThen is a keyed run's key, whose per-seat tail runs at once for a
	// seat asked nothing (#4290). Every prompt that is not a keyed
	// discard-then is a keyed leg (a choose_cards pick under the engine's
	// own discard continuation, choose-cards/discard-leg), so the
	// keyedLeg marker is gone (#4361 S7b). Unexported because
	// discardRunKeyedLocked sets it.
	runThen string
}

// QueueDiscardChoiceForEffect queues a discard the discarding player
// chooses, and returns the prompt's ID (uuid.Nil when it queued
// nothing).
//
// #651: this used to bump Game.DiscardPending, the cleanup step's
// hand-size map, and that was wrong twice over. Nothing waited for
// the discard — DiscardPending is not a PendingChoice, so priority
// and the step cursor walked straight past a Mind Rot that was still
// owed — and entering cleanup calls populateDiscardPendingLocked,
// which RESETS that map, so an owed effect discard was erased. An
// effect's discard is part of the resolving effect (CR 608.2c), so it
// is a real prompt now: #791's gate refuses advance_step /
// pass_priority / pass_turn while it is open, for free, and
// DiscardPending is back to being only what CR 514.1 uses it for.
//
// The prompt is a PendingChoiceChooseCards over the player's own hand
// with Zone: ZoneHand — the same pick Sylvan Library and
// PutFromHandOntoBattlefield already use — rather than a third
// discard system. The live-zone re-check, the set-level Validate
// hook, the bot enumerator case and the client's ChoicePromptModal
// all come with it; what makes it a DISCARD is the continuation,
// which hands the picks to discardCardsLocked — the one discard path
// (discard.go) — and lets it run Then once they have landed.
//
// Two things it deliberately does not do. It does not prompt for a
// random discard (CR 701.9b — DiscardRandomForEffect stays a
// synchronous move) and it does not prompt for "discard your hand,"
// where there is nothing to choose. And it queues NOTHING for an
// empty hand: CR 701.9a discards as many as you can, and a prompt
// with no candidates and a floor of one is a prompt nobody can
// answer, holding the whole table (#544).
//
// THE FIRE-AND-FORGET FORM since #1027, and what it returns is the
// prompt's ID rather than an outcome: nothing has left the hand when
// it returns, and a clause on the next line pays out for a discard
// nobody has chosen yet. A card with anything hanging off the answer —
// "you draw a card for each card discarded this way", or simply a
// clause printed AFTER the discard, which is Archon of Cruelty's bug —
// uses PlayerDiscardsThenKeyedForEffect and its two siblings
// (discard_run.go, ADR 0013 §5y).
//
// Caller must hold g.mu.
func (g *Game) QueueDiscardChoiceForEffect(p DiscardPrompt) uuid.UUID {
	return g.queueDiscardPromptLocked(p, uuid.Nil)
}

// queueDiscardPromptLocked queues ONE discard prompt and returns its
// ID (uuid.Nil when nothing went up). `run` is the prompted-discard
// run the prompt is one leg of (prompt_run.go), or uuid.Nil for a
// prompt nothing is waiting on.
//
// THE one place a discard prompt is created, so the run link cannot be
// forgotten by a new caller — queueSacrificePromptLocked's shape, and
// for the same reason.
//
// Caller must hold g.mu.
func (g *Game) queueDiscardPromptLocked(p DiscardPrompt, run uuid.UUID) uuid.UUID {
	// A prompt addressed to a seat that has left the game can never
	// be answered. Unlike the empty-hand case, Then does NOT run:
	// "each other player discards a card, then you draw a card for
	// each card discarded this way" draws nothing for a player who is
	// no longer there. The RUN is not told about the seat either — it
	// was never asked — which reads the same as a seat that was asked
	// and discarded nothing, and is the right answer for both.
	if p.Player == uuid.Nil || g.chooserGoneLocked(p.Player) {
		return uuid.Nil
	}
	player := g.playerByIDLocked(p.Player)
	n := p.N
	if p.HalfHand {
		// "half the cards in their hand, rounded down" (Pox Plague), read as
		// this seat is asked, so a run asks each seat for its own count.
		n = player.Hand.Size() / 2
	}
	if p.HalfHandUp {
		// "half the cards in their hand, round up" (Fraying Omnipotence).
		n = (player.Hand.Size() + 1) / 2
	}
	if p.ThirdHandUp {
		// "a third of the cards in their hand, round up" (Pox).
		n = (player.Hand.Size() + 2) / 3
	}
	if g.effectDiscardBlockedLocked(p.Player) {
		// #2178: an opponent's spell or ability can't make this player
		// discard, so nothing is asked and nothing is discarded; the
		// rest of the effect still runs, as for an empty hand below.
		n = 0
	}
	if n > player.Hand.Size() {
		// CR 701.9a — you discard as many as you can.
		n = player.Hand.Size()
	}
	if n <= 0 {
		// Nothing to pitch, but "then draw three" still happens.
		//
		// The RUN is not told, and the seat gets no entry in the
		// answer: no prompt went up, so there is no leg to settle and
		// nothing was owed. That reads the same to a continuation as a
		// seat that was asked and discarded nothing — both discarded
		// nothing — which is the rule PromptedSacrifices states for a
		// seat CR 701.21a excused.
		// #4290: a keyed run's per-seat tail is that Then, by key.
		g.runLegTailLocked(p.runThen, p.Player, p.Source, nil, p.carry)
		return uuid.Nil
	}
	hand := make([]uuid.UUID, 0, player.Hand.Size())
	for _, c := range player.Hand.Cards {
		hand = append(hand, c.InstanceID)
	}
	if p.NonlandGreatestManaValue {
		hand = nonlandGreatestManaValueIDs(player.Hand.Cards)
		if n > len(hand) {
			n = len(hand)
		}
		if n <= 0 {
			g.runLegTailLocked(p.runThen, p.Player, p.Source, nil, p.carry)
			return uuid.Nil
		}
	}
	lo := n
	if p.UpTo {
		lo = 0
	}
	if p.Min > 0 {
		lo = min(p.Min, n)
	}
	question := p.Question
	if question == "" {
		question = g.discardQuestionLocked(p.Source, n, p.UpTo)
	}
	if p.keyed.key != "" {
		// #4256: a keyed discard-then. The prompt holds no closure and
		// no run link, so a table waiting on it is a restore point; the
		// continuation discards the picks and runs the rest of the card
		// (discard_run_keyed.go).
		return g.QueueChooseCardsForEffect(ChooseCardsPrompt{
			Chooser:    p.Player,
			FromPlayer: p.Player,
			Source:     p.Source,
			Question:   question,
			Cards:      hand,
			Min:        lo,
			Max:        n,
			ThenKey:    p.keyed,
			Carry:      p.carry,
			Asked:      copyAskedItem(p.Asked),
		})
	}
	// #4290: a keyed leg. The engine's discard continuation discards the
	// picks, runs the run's per-seat tail and settles the leg
	// (discard_run_keyed.go); the prompt holds no closure. Since #4361 S7b
	// this is every discard prompt that is not a keyed discard-then: the
	// fire-and-forget prompt (QueueDiscardChoiceForEffect, no run) is one
	// too, and its continuation only discards.
	return g.QueueChooseCardsForEffect(ChooseCardsPrompt{
		Chooser:    p.Player,
		FromPlayer: p.Player,
		Source:     p.Source,
		Question:   question,
		Cards:      hand,
		Min:        lo,
		Max:        n,
		ThenKey:    discardLegThen,
		Carry:      p.carry,
		// The live-zone re-check and prune (#4291).
		LiveZone:  ZoneHand,
		promptRun: run,
	})
}

// discardQuestionLocked composes a prompt header for a discard that
// did not supply one: the source card's name plus the printed count,
// so the client modal and the bot's move label both read the way the
// card does. Caller must hold g.mu.
func (g *Game) discardQuestionLocked(source uuid.UUID, n int, upTo bool) string {
	var what string
	switch {
	case upTo && n == 1:
		what = "up to one card"
	case upTo:
		what = "up to " + strconv.Itoa(n) + " cards"
	case n == 1:
		what = "a card"
	default:
		what = strconv.Itoa(n) + " cards"
	}
	if source != uuid.Nil {
		if card, ok := g.LookupCardForEffect(source); ok && card.Name != "" {
			return card.Name + " — discard " + what
		}
	}
	return "Discard " + what
}

// DiscardChoiceForEffect is the plain "this player discards n cards"
// form of QueueDiscardChoiceForEffect, kept because it is the call
// every card in the catalog made before #651 and the one most of them
// still want. A card that needs the source's name on the prompt, an
// "up to", a set-level rule or an instruction after "then" uses the
// struct form.
//
// Caller must hold g.mu.
func (g *Game) DiscardChoiceForEffect(playerID uuid.UUID, n int) {
	// CR 801.10: out of the resolving effect's range of influence, nothing happens.
	if !g.effectReachesLocked(playerID) {
		return
	}
	g.QueueDiscardChoiceForEffect(DiscardPrompt{Player: playerID, N: n})
}

// FindCardZoneForEffect returns the zone a card currently lives in,
// or nil if the card is in none of the tracked zones. Lock-free —
// caller must hold g.mu. Used by primitives for the CR 608.2b
// per-slot existence re-check.
func (g *Game) FindCardZoneForEffect(cardID uuid.UUID) *Zone {
	return g.findCardZoneLocked(cardID)
}

// ObjectEpochForEffect reads Card.ObjectEpoch (CR 400.7) off whichever
// zone holds the card, or -1 when none does. A trigger that stamped the
// epoch when it fired compares it here at resolution to learn whether
// "that card" is still the same object. Caller must hold g.mu.
func (g *Game) ObjectEpochForEffect(cardID uuid.UUID) int {
	return g.cardObjectEpochLocked(cardID)
}

// BattlefieldCardsForEffect returns the current battlefield card
// slice (by value — mutating it has no effect on the game). Used
// by iterated primitives such as Wrath-of-God's "for each creature
// on battlefield: destroy." Safe because Card carries maps
// (Counters, KnownBy) by reference, but no primitive in S14
// mutates those via this slice.
func (g *Game) BattlefieldCardsForEffect() []Card {
	if g.Battlefield == nil {
		return nil
	}
	// #4909: current characteristics, as LookupCardForEffect.
	g.freshForEffectLocked()
	out := make([]Card, len(g.Battlefield.Cards))
	copy(out, g.Battlefield.Cards)
	return out
}

// ChangePlayerLifeForEffect adjusts a player's life by delta and
// emits EventChangeLife. Lock-free.
//
// #482: routed through the CR 614 replacement window, the way
// DealDamageToPlayerForEffect has been since S22. Before this, every
// catalog GainLife, every drain and every "pay N life" cost wrote the
// total directly, so a life-change replacement — Rhox Faithmender's
// "you gain twice that much life instead" — only ever saw a life total
// typed in by hand through the public sandbox verb, which is the one
// path a game never takes. See life_tail.go.
//
// A CR 616 ordering prompt (two life replacements on one event)
// returns nil with the change not yet applied; it lands from the
// resume when the affected player answers. This entry point is the
// FIRE-AND-FORGET form and that is fine for it: a caller that only
// says "gain 3" has nothing left to do. A caller that needs to know how
// much actually moved — "you gain life equal to the life lost this
// way" — must use ChangePlayerLifeKeyedForEffect or
// LoseLifeEachKeyedForEffect instead, because reading the life total
// back on the next line reads it before the prompt is answered (#793).
func (g *Game) ChangePlayerLifeForEffect(source, playerID uuid.UUID, delta int) error {
	// CR 801.10: out of the resolving effect's range of influence, nothing happens.
	if !g.effectReachesLocked(playerID) {
		return nil
	}
	return g.changePlayerLifeWithTailLocked(source, playerID, delta, nil)
}

// ChangePlayerLifeKeyedForEffect is a life change with a CONTINUATION
// (#793), as data (#4253 slice 3): `then` is a registered tail
// (RegisterTail), told the amount that actually moved as
// TailOutcome.Amount, once the CR 614 window has settled it. A CR 616
// ordering prompt over the change is then a restore point. #4361 S9
// deleted the closure form, ChangePlayerLifeThenForEffect.
//
// WHAT `then` IS TOLD. The post-replacement delta, signed the way the
// event is: -3 for three life lost, +6 for a gain of three under Rhox
// Faithmender. Zero means nothing moved — the change was replaced away
// (CR 614.10, "your life total can't change") or the player has left
// the game. `then` is told either way, because a caller adding up what
// several players lost would otherwise wait forever on the one that
// lost nothing.
//
// WHEN IT RUNS. Immediately, on the ordinary path, before this function
// returns; after the affected player answers the CR 616 ordering prompt
// when two different life replacements apply to one event. Either way it
// runs with g.mu held and with the change's own EventChangeLife already
// emitted, so it may start the next life change or queue the next
// prompt itself.
//
// Caller must hold g.mu.
func (g *Game) ChangePlayerLifeKeyedForEffect(source, playerID uuid.UUID, delta int, then KeyedTail) error {
	var tail *lifeTail
	if !then.IsZero() {
		tail = &lifeTail{keyed: then}
	}
	if !g.effectReachesLocked(playerID) {
		// CR 801.10: out of the resolving effect's range of influence
		// nothing happens, and the continuation is told zero, as for a
		// player who has left the game.
		return g.runLifeTailLocked(&ReplacementEvent{lifeTail: tail}, 0)
	}
	return g.changePlayerLifeWithTailLocked(source, playerID, delta, tail)
}

// changePlayerLifeWithTailLocked is the one body of the doors above.
//
// Caller must hold g.mu.
func (g *Game) changePlayerLifeWithTailLocked(source, playerID uuid.UUID, delta int, tail *lifeTail) error {
	p := g.playerByIDLocked(playerID)
	if p == nil {
		return ErrPlayerNotFound
	}
	if p.Eliminated {
		// #808, CR 800.4a: a player who has left the game neither gains
		// nor loses life, and there is no event for a replacement to
		// see. Not an error — an effect reaching for a seat that
		// conceded mid-resolution has done nothing wrong — but still a
		// terminal outcome, so the continuation is told zero.
		return g.runLifeTailLocked(&ReplacementEvent{lifeTail: tail}, 0)
	}
	// The event is built before the pipeline runs and carries
	// everything the tail needs — the continuation included — because a
	// CR 616 ordering prompt returns below without changing anything
	// and the resume has nothing else to go on.
	ev := &ReplacementEvent{
		Kind:       RepEventLife,
		Source:     source,
		LifePlayer: playerID,
		LifeDelta:  delta,
		lifeTail:   tail,
	}
	_, err := g.changeLifeThroughReplacementsLocked(ev)
	return err
}

// LoseLifeEachKeyedForEffect is the batch form: each of `players` loses
// `amount` life, and then `then` runs with the TOTAL actually lost —
// "each opponent loses X life. You gain life equal to the life lost
// this way" (Exsanguinate, Debt to the Deathless, Gray Merchant of
// Asphodel, Kokusho). Lock-free.
//
// The total is the sum of what each player really lost after their own
// replacements, not amount × len(players): a player under a life-loss
// doubler loses more, a player whose life total can't change loses
// nothing, and the gain follows. It is reported POSITIVE, so the
// continuation reads the way the card does.
//
// Built on the keyed life change (ChangePlayerLifeKeyedForEffect) rather than beside it, so
// there is one place that knows how to wait rather than one per card.
// The players are drained IN SEQUENCE, each from the previous one's
// continuation: that is what makes the running total a plain value
// carried forward instead of a shared accumulator, which is what makes
// an undo across the prompt land where a clean run would. A player who
// has left the game — never seated, or eliminated (CR 800.4a), which
// is the case that actually happens because an eliminated seat stays
// in g.Seats — is skipped and adds nothing to the total (#808).
//
// The sequencing is observable only when a loss pauses: with two
// different life replacements on the first opponent, the second
// opponent's loss happens when the CR 616 prompt is answered rather
// than before it. The losses are simultaneous in the rules (CR 101.4)
// and sequential in this engine either way; doing them all on the far
// side of the prompt is the closer of the two, and it is the only one
// that can report a true total.
//
// `then` is a registered tail (RegisterTail, #4253 slice 3), told the
// total actually lost as TailOutcome.Amount. The batch walks the players
// on a data tail (lifeEachRun), so a CR 616 ordering prompt over one
// player's loss is a restore point. (The closure form,
// LoseLifeEachThenForEffect, was deleted in #4253's last part once only
// tests called it.)
//
// Caller must hold g.mu.
func (g *Game) LoseLifeEachKeyedForEffect(source uuid.UUID, players []uuid.UUID, amount int, then KeyedTail) error {
	return g.loseLifeEachKeyedStepLocked(&lifeEachRun{
		// CR 801.10: a player out of the resolving effect's range of
		// influence loses nothing; the rest of the walk goes on.
		Source: source, Rest: copyUUIDs(g.effectReachesAllLocked(players)), Amount: amount, Then: snapshotKeyedTail(then),
	})
}

// PayLifeForEffect pays `amount` life as a COST (CR 118.3) — a spell's
// additional or alternative cost, an activated ability's {T}, Pay 2
// life, a ward's "unless that player pays N life", a shockland's "as
// this enters, you may pay 2 life". Lock-free.
//
// CR 119.4 makes paying life the same as losing that much life, so this
// runs the same CR 614 window every other life change runs and a
// life-loss replacement sees it. What it will not do is PAUSE: a cost
// is paid as one indivisible step of casting or activating (CR 601.2h,
// CR 602.2b), so the window settles without a prompt. The full argument
// and what the affected player gives up for it are in
// payLifeAsCostLocked (life_tail.go) and ADR 0013 §5b.
//
// Returns ErrInvalidParam when the payment cannot be made: from the
// payer's life total (CR 119.4), or at all because the window cancelled
// it — a player who can't lose life can't pay life (CR 119.8,
// CR 614.17b; #808). Callers validate the first before they start
// paying; this is the backstop.
func (g *Game) PayLifeForEffect(source, playerID uuid.UUID, amount int) error {
	return g.payLifeAsCostLocked(source, playerID, amount)
}

// DealDamageToPlayerForEffect writes amount damage to a player's
// life (via ChangeLife -amount) and emits an EventDealDamage. The
// damage is recorded before the life change so the event log reads
// "damage dealt → life changed." SBA check fires via the caller
// (effects run inside resolveTopOfStackLocked, which pairs with
// runStateChecks on the surrounding priority boundary).
//
// #711: CR 702.15b lifelink applies here. "Damage dealt by a source
// with lifelink also causes that source's controller to gain that much
// life" says nothing about combat, so a lifelinker's ping or Chandra's
// Ignition pays its controller exactly as a swing does. A source that
// is not a battlefield permanent (a spell, an emblem, uuid.Nil) has no
// lifelink to read, so Lightning Bolt still just deals 3.
//
// This is the FIRE-AND-FORGET form, and that is fine for it: a card
// that only says "deal 3 damage to target player" has nothing left to
// do. A caller that needs to know how much actually landed — "you gain
// life equal to the damage dealt this way" — must use
// DealDamageToPlayerKeyedForEffect or DealDamageEachKeyedForEffect
// instead, because a damage event can pause on a CR 616 ordering prompt
// and reading the life total back on the next line reads it before the
// prompt is answered (#807).
func (g *Game) DealDamageToPlayerForEffect(source, playerID uuid.UUID, amount int) error {
	return g.dealDamageToPlayerLocked(source, nil, playerID, amount, DamageMarks{})
}

// dealDamageToPlayerLocked is damage to a player with no continuation,
// with the source OBJECT when the caller knows it (#1396,
// DealDamageFromObjectForEffect). obj only changes where the tail reads
// the source's lifelink from; see effectDamageTailLocked.
//
// The call is its own instruction (ADR 0108 PR 0): the open
// DamageInstanceForEffect scope's instance, or a new one this event ends.
// An Each walk's legs, which join the walk's instance, go through
// dealDamageToPlayerTailLocked (damage_each_keyed.go).
func (g *Game) dealDamageToPlayerLocked(source uuid.UUID, obj *ObjectRef, playerID uuid.UUID, amount int, marks DamageMarks) error {
	return g.dealDamageToPlayerTailLocked(source, obj, playerID, amount, marks, 0, damageThen{})
}

// dealDamageToPlayerTailLocked is dealDamageToPlayerLocked with the
// caller's continuation in either of its forms (damageThen): a registered
// tail (damageTail.keyed, #4253) or the rest of a keyed Each walk
// (damageTail.each). A keyed tail is told the player as TailOutcome.IDs and
// the damage dealt as its Amount, on every terminal outcome.
func (g *Game) dealDamageToPlayerTailLocked(source uuid.UUID, obj *ObjectRef, playerID uuid.UUID, amount int, marks DamageMarks, inst DamageInstance, then damageThen) error {
	nothingDealt := func() error { return g.runDamageThenNowLocked(then, playerID, 0) }
	if amount <= 0 {
		// Not an event at all — "deals 0 damage" deals no damage
		// (CR 120.8) and fires no window. The continuation is still an
		// outcome, and it is zero. Checked before the seat, so a
		// zero-damage deal at a player who has left stays the no-op it
		// has always been rather than becoming an error.
		return nothingDealt()
	}
	p := g.playerByIDLocked(playerID)
	if p == nil {
		return ErrPlayerNotFound
	}
	if p.Eliminated {
		// #808, CR 800.4a: no damage reaches a player who has left the
		// game. A terminal outcome with nothing dealt, like the
		// zero-damage case above.
		return nothingDealt()
	}
	// S22: route through the CR 614 replacement pipeline, the way
	// combat damage to a player already did. Before this, damage
	// dealt to a PLAYER by a spell or ability skipped replacements
	// entirely — so a damage doubler (Angrath's Marauders) or a
	// prevention shield could never see a Lightning Bolt, only
	// combat damage and damage marked on creatures. The three other
	// damage entry points were already routed; this was the hole.
	ev := &ReplacementEvent{
		Kind:         RepEventDamage,
		Source:       source,
		DamageSource: source,
		DamageTarget: playerID,
		DamageAmount: amount,
		// #694: the tail goes on BEFORE the pipeline runs, because a
		// CR 616 ordering prompt returns below without landing the
		// damage and the resume has nothing else to go on. #807: the
		// caller's continuation rides the same tail for the same
		// reason.
		//
		// #711: it carries the source's CR 702.15b lifelink, read
		// here rather than when the damage lands, so a prompt
		// answered after the source has left still credits the life
		// it dealt. Still no actor and no CR 903.10a commander tally:
		// those are combat-damage business.
		damageTail: g.effectDamageTailLocked(damageTailPlayer, source, obj),
	}
	g.stampEffectDamageInstanceLocked(ev, inst)
	ev.damageTail.marks = marks
	then.onto(ev.damageTail)
	_, err := g.damageThroughReplacementsLocked(ev)
	return err
}

// DealDamageToCreatureForEffect marks amount damage on a
// battlefield creature. Emits EventDealDamage. The SBA pass fires
// on the surrounding priority boundary (resolution path already
// bookends with runStateChecks), so lethal damage routes the card
// via the normal SBA loop rather than a bespoke kill-now path.
//
// S30: routed through the CR 614 replacement pipeline. This was the
// last unrouted damage entry point — the sibling comment on
// DealDamageToPlayerForEffect claims the other three were already
// covered, and it was right about three of them. A Lightning Bolt
// aimed at a CREATURE reached DamageMarked directly, so neither a
// prevention shield nor a damage doubler could see it, while the
// same Bolt aimed at a player went through the pipeline. That
// asymmetry is invisible until a card exists that cares, and S30's
// prevention shields are that card.
// DealDamageToCreatureForEffect deals amount damage to a battlefield
// PERMANENT. Emits EventDealDamage. The SBA pass fires on the
// surrounding priority boundary (the resolution path already bookends
// with runStateChecks), so lethal damage routes the card via the
// normal SBA loop rather than a bespoke kill-now path.
//
// The name says "creature" for history's sake and is now a
// misnomer — every damage-dealing card in the catalog calls it, and
// since S27 (#406) the target may equally be a planeswalker or a
// battle. What the damage does is decided by CR 120.3 in
// applyDamageToPermanentLocked: marked on a creature, loyalty off a
// planeswalker, defense off a battle, and all of those at once for a
// permanent that is more than one of them. Before that split, a
// Lightning Bolt aimed at a planeswalker incremented a number nothing
// read — a two-mana no-op that looked like it had worked.
//
// #711: deathtouch and lifelink ARE applied here. CR 702.2b and
// CR 702.15b are about the source, not about combat — a fight between
// a Wurmcoil Engine and anything is lethal and gains eight life, and a
// Basilisk Collar makes a one-damage ping lethal. The keywords ride
// the damageTail, so the paused CR 616 path applies them identically;
// a source that is not a battlefield permanent (a spell, an emblem,
// uuid.Nil) has neither.
//
// The FIRE-AND-FORGET form. Use DealDamageToCreatureKeyedForEffect when
// the card goes on to say something about how much was dealt (#807).
func (g *Game) DealDamageToCreatureForEffect(source, cardID uuid.UUID, amount int) error {
	return g.dealDamageToPermanentLocked(source, nil, cardID, amount, DamageMarks{})
}

// dealDamageToPermanentLocked is damage to a battlefield permanent, with
// the source OBJECT when the caller knows it (#1396). The sibling of
// dealDamageToPlayerLocked: its own instruction.
func (g *Game) dealDamageToPermanentLocked(source uuid.UUID, obj *ObjectRef, cardID uuid.UUID, amount int, marks DamageMarks) error {
	return g.dealDamageToPermanentTailLocked(source, obj, cardID, amount, marks, 0, damageThen{})
}

// dealDamageToPermanentTailLocked is dealDamageToPermanentLocked with the
// caller's continuation in any of its forms (damageThen), as
// dealDamageToPlayerTailLocked takes it.
func (g *Game) dealDamageToPermanentTailLocked(source uuid.UUID, obj *ObjectRef, cardID uuid.UUID, amount int, marks DamageMarks, inst DamageInstance, then damageThen) error {
	if amount <= 0 {
		return g.runDamageThenNowLocked(then, cardID, 0)
	}
	ev := &ReplacementEvent{
		Kind:         RepEventDamage,
		Source:       source,
		DamageSource: source,
		DamageTarget: cardID,
		DamageAmount: amount,
		// #694: the tail goes on BEFORE the pipeline runs, because a
		// CR 616 ordering prompt returns below without landing the
		// damage and the resume has nothing else to go on. #807: the
		// caller's continuation rides the same tail for the same
		// reason.
		//
		// #711: it carries the source's CR 702.2b deathtouch and
		// CR 702.15b lifelink, snapshotted here so a prompt answered
		// after the source has died still applies what it dealt with.
		damageTail: g.effectDamageTailLocked(damageTailPermanent, source, obj),
	}
	g.stampEffectDamageInstanceLocked(ev, inst)
	ev.damageTail.marks = marks
	then.onto(ev.damageTail)
	// Through the permanent-aware tail: a creature marks damage, a
	// planeswalker loses loyalty (CR 120.3c, the #406 fix) and a
	// battle loses defence. The old inline loop here only ever
	// incremented DamageMarked, which is why damage could not kill a
	// planeswalker.
	_, err := g.damageThroughReplacementsLocked(ev)
	return err
}

// DealDamageFromObjectForEffect deals damage from a named permanent
// OBJECT (#1396, CR 400.7 / 608.2h) to a player or to a battlefield
// permanent — the target is dispatched exactly as the effects package's
// DealDamage primitive does, and a target that is neither deals nothing.
//
// The difference from the instance-ID entry points is only where the
// source's lifelink and deathtouch come from. While `source` is still
// on the battlefield as that object, they are read live. Once it has
// left, they are read off that object's last-known record — even if
// the card has since come back, because the permanent on the
// battlefield then is a new object that dealt nothing. Warstorm Surge
// is the case: the creature that entered is blinked in response, and
// the damage is the departed creature's, with the departed creature's
// keywords.
//
// Use it whenever the damage source is an object the effect already
// names by ref (effects.Context.Trigger().Object.Ref()). An instance ID
// alone keeps using DealDamageToPlayerForEffect /
// DealDamageToCreatureForEffect, which read the most recent departed
// object instead (departedDamageSourceLocked).
//
// Caller must hold g.mu in write mode.
func (g *Game) DealDamageFromObjectForEffect(source ObjectRef, target uuid.UUID, amount int) error {
	if g.playerByIDLocked(target) != nil {
		return g.dealDamageToPlayerLocked(source.ID, &source, target, amount, DamageMarks{})
	}
	if findBattlefieldCard(g, target) != nil {
		return g.dealDamageToPermanentLocked(source.ID, &source, target, amount, DamageMarks{})
	}
	return nil
}

// DealMarkedDamageForEffect is the DealDamage primitive's entry point
// for a damage instruction that carries its own CR 615.12 riders (ADR
// 0107 §5): "the damage can't be prevented" (Combust, Pinpoint
// Avalanche, Banefire with X of 5 or more) and Lava Burst's "or dealt
// instead to another permanent or player". `source` deals `amount` to
// `target`, a player or a battlefield permanent; anything else deals
// nothing, as DealDamageFromObjectForEffect does. `obj`, when set,
// names the source OBJECT (#1396). Fire-and-forget.
//
// The marks ride this one event's tail and nothing else: "the damage
// can't be prevented" is about the damage this instruction deals, not
// about the source's later damage (CR 615.12).
//
// Caller must hold g.mu in write mode.
func (g *Game) DealMarkedDamageForEffect(source uuid.UUID, obj *ObjectRef, target uuid.UUID, amount int, marks DamageMarks) error {
	if obj != nil {
		source = obj.ID
	}
	if g.playerByIDLocked(target) != nil {
		return g.dealDamageToPlayerLocked(source, obj, target, amount, marks)
	}
	if findBattlefieldCard(g, target) != nil {
		return g.dealDamageToPermanentLocked(source, obj, target, amount, marks)
	}
	return nil
}

// DealDamageEachKeyedForEffect is the batch form: `source` deals
// `amount` damage to each of `targets`, and then `then`, a registered
// tail (RegisterTail), runs told the TOTAL actually dealt as its
// TailOutcome.Amount (and no IDs) — "this creature deals 1 damage to each
// opponent. You gain life equal to the damage dealt this way" (Creeping
// Bloodsucker). Lock-free.
//
// The total is the sum of what each target really took after its own
// replacements, not amount × len(targets): a target under a damage
// doubler takes more, one behind a prevention shield takes less or
// nothing, and the gain follows.
//
// Each target is damaged as the kind of thing it is, the way the
// DealDamage primitive already routes: a seated player takes life loss
// through the CR 120.3 player path, a battlefield permanent takes the
// CR 120.3 permanent split, and anything that is neither any more is
// skipped exactly as a fire-and-forget loop would skip it.
//
// Built on the single forms rather than beside them, so there is one
// place that knows how to wait rather than one per card. The targets
// are damaged IN SEQUENCE, each from the previous one's continuation:
// that is what makes the running total a plain value carried forward
// instead of a shared accumulator, which is what makes an undo across
// the prompt land where a clean run would.
//
// The sequencing is observable only when a leg pauses: with two
// different damage replacements on the first opponent, the second
// opponent's damage happens when the CR 616 prompt is answered rather
// than before it. The damage is simultaneous in the rules (CR 101.4)
// and sequential in this engine either way; doing the rest on the far
// side of the prompt is the closer of the two, and it is the only one
// that can report a true total. Same trade LoseLifeEachKeyedForEffect
// makes, for the same reason.
//
// ONE INSTANCE (ADR 0108 PR 0). The whole walk is one damage instruction,
// so every leg's event carries the same DamageInstance, carried leg to leg
// by value across a pause, and the instance ends at the base case, before
// `then` (CR 615.5, 615.8).
//
// AS DATA (#4253, damage_each_keyed.go). The walk rides each leg's damage
// tail as data (damageTail.each), so a CR 616 ordering prompt over one
// leg's damage is a restore point; the closure form it replaced, which
// walked on closures, is gone.
//
// Caller must hold g.mu.
func (g *Game) DealDamageEachKeyedForEffect(source uuid.UUID, targets []uuid.UUID, amount int, then KeyedTail) error {
	return g.DealDamageEachEachKeyedForEffect(source, targets, amount, KeyedTail{}, then)
}

// DealDamageEachEachKeyedForEffect is DealDamageEachKeyedForEffect with a
// PER-RECIPIENT continuation as well (ADR 0108 §1 decision 4), both as
// data (#4253): `each`, a registered tail, is told every recipient that was
// dealt the damage's event as TailOutcome.IDs and the amount it actually
// took as its Amount, as soon as its own CR 614 window has settled, before
// the next recipient is damaged. "Anger of the Gods deals 3 damage to each
// creature. If a creature dealt damage this way would die this turn, exile
// it instead" reads the recipient off `each`. `then`, when set, runs last
// with the total, as it does for the batch form. A recipient that is gone
// before its damage is skipped by both. The walk is one damage instance,
// as the batch form's is. Either tail may be zero.
//
// Caller must hold g.mu.
func (g *Game) DealDamageEachEachKeyedForEffect(source uuid.UUID, targets []uuid.UUID, amount int, each, then KeyedTail) error {
	inst, owned := g.damageInstructionLocked()
	run := &damageEachRun{
		Source: source, Rest: copyUUIDs(targets), Amount: amount,
		Instance: inst, Owned: owned, Then: snapshotKeyedTail(then), Each: snapshotKeyedTail(each),
	}
	needs := g.shieldDivisionNeedsLocked(g.walkDivisionEventsLocked(source, targets, amount, inst))
	if len(needs) == 0 {
		return g.dealDamageEachKeyedStepLocked(run)
	}
	return g.askShieldDivisionsLocked(needs, divideShieldLand{walk: cloneDamageEachRun(run)})
}

// DrawNForEffect draws n cards for the given player, emitting one
// EventDrawCard per card (drawCardLocked already emits). Returns
// an error only on the first failure — partial draws are allowed
// (ErrZoneEmpty on the Nth card sets AttemptedEmptyDraw for the loss
// on the next SBA pass, which is already the drawCardLocked
// behaviour).
func (g *Game) DrawNForEffect(playerID uuid.UUID, n int) error {
	// CR 801.10: out of the resolving effect's range of influence, nothing happens.
	if !g.effectReachesLocked(playerID) {
		return nil
	}
	// One loop in drawRunLocked, so a draw that pauses for a prompt (a
	// dredge offer, Underrealm Lich's pick) holds the rest of the
	// instruction behind it (CR 121.6b) instead of the later draws
	// racing ahead of the question.
	if err := g.drawInstructionRunLocked(playerID, n, DrawThen{}); err != nil {
		if err == ErrZoneEmpty {
			// Flag set, stop drawing. SBA loop will handle the loss.
			return nil
		}
		return err
	}
	return nil
}

// DiscardRandomForEffect discards n cards from playerID's hand,
// chosen at random (CR 701.9b). Emits one EventDiscardCard per card
// and no EventZoneMove, through the one discard path (discard.go).
// If the hand has fewer than n cards, discards all of them.
//
// The cards are one pick on the discarding player's "pick" stream
// (ADR 0054 Decision 5), so an undone random discard redoes with the
// same cards. There is no "first card when the game has no RNG"
// branch any more: every game draws from a key (rng.go).
//
// THE FIRE-AND-FORGET FORM. A discard is an exit (ADR 0013 §5g) and a
// replacement's prompt can pause the batch (a discarded commander no
// longer does: it reaches the graveyard first, CR 903.9a, ADR 0115),
// so nil means "no error", never "the cards are in the graveyard". A card with a
// clause hanging off the discard uses DiscardRandomKeyedForEffect (the
// closure form, DiscardRandomThenForEffect, was deleted in #4361 S11c once
// only tests called it).
func (g *Game) DiscardRandomForEffect(playerID uuid.UUID, n int) error {
	// CR 801.10: out of the resolving effect's range of influence, nothing happens.
	if !g.effectReachesLocked(playerID) {
		return nil
	}
	return g.DiscardRandomKeyedForEffect(playerID, n, KeyedTail{})
}

// MillNForEffect moves n cards from the top of playerID's library
// to their graveyard. Emits EventMill per card. A library holding
// fewer than n mills what it has (CR 701.17b) and nobody loses for
// it — see MillToZoneForEffect.
func (g *Game) MillNForEffect(playerID uuid.UUID, n int) error {
	_, err := g.MillToZoneForEffect(playerID, n, ZoneGraveyard)
	return err
}

// MillToZoneForEffect is the general form: move cards off the top of
// playerID's library into `dest`, which is ZoneGraveyard (an ordinary
// mill) or ZoneExile ("exile the top N cards of your library").
//
// Returns the cards that LANDED in `dest`, in the order they came off
// the top. Callers that need to act on them — "exile all cards milled
// this way", "you may cast one of them this turn", a payoff that
// counts them — read the slice rather than diffing zones, which is the
// difference between this and MillNForEffect.
//
// The FIRE-AND-FORGET form, and since #893 its slice means what
// ExileCardsForEffect's count has meant since #866: the CR 400.7
// arrived-object reading (landedInZoneLocked). A card a replacement
// sent somewhere else is not in it — "if a card would be put into a
// graveyard from anywhere, exile it instead" moved the card to exile
// — and neither is a leg the CR 614 window cancelled. A milled
// commander IS in it: it reaches the graveyard before its owner is
// offered the command zone (CR 903.9a, ADR 0115). A leg that merely
// PAUSED on a replacement's prompt cannot be in it, because nothing
// has moved yet; that is what MillToZoneKeyedForEffect is for, and a caller that
// reads the slice should use it.
//
// There is NO `until` clause on this form, and #1161 took the
// parameter away rather than documenting a rule about it. A run that
// ends on what LANDED has to wait for each leg to land, and this form
// is the one that does not wait: a leg paused on a replacement's
// prompt has not arrived when the loop asks, so the run walks past it. With
// a "stop after the first creature card" that costs one card; with
// Helm of Obedience's "or X cards", where the bound itself counts
// arrivals (#1161), it costs the whole library. So the clause lives
// on MillToZoneKeyedForEffect alone, which sequences, and the bad
// combination is not a rule the mill enforces — it is a function
// signature that cannot spell it. #1176 kept that property and
// strengthened it: a run is a loop over repetitions now, so no routing
// loop can be handed an early stop either.
//
// Running the library out stops the run, with no error and NO loss.
// CR 701.17b: a player instructed to mill more cards than their
// library holds "mill[s] as many as possible", and only an attempt to
// DRAW from an empty library loses the game (CR 704.5b, CR 121.4).
// The same holds for "exile the top N cards" and for the keyed form's
// `until` run that never finds its card — both simply end when the
// library does, exactly as ExileTopFaceDownForEffect stops on an
// empty library.
// (#767: this used to set the empty-draw flag, then named
// LosesAtNextSBA, so Glimpse the Unthinkable on a nine-card library
// eliminated its target.)
//
// Mill COSTS are the other half of CR 701.17b — "can't pay a cost
// that includes milling a number of cards greater than the number of
// cards in their library" — and they are not this function's
// business: they are the AbilityCost.Mill component (#3845), whose
// validator is MillCostShortfall and whose payer calls this function.
//
// The error is the up-front one — an unseated player, a destination
// that is neither a graveyard nor exile. A leg that cannot move is
// skipped by the batch body rather than failing the mill.
//
// #569: the AMOUNT is replaceable. A mill into a graveyard opens a
// RepEventMill window on n before any card moves, so Bruvac the
// Grandiloquent doubles the instruction; an exile of the top N is not a
// mill (CR 701.17a) and opens none. That window can PAUSE, on a CR 616
// ordering prompt between two amount replacements, and then this
// returns an EMPTY slice with the mill still owed — the contract
// CreateTokensForEffect's empty ID slice already carries, and the
// reason a caller that reads the list should use the keyed form.
//
// Caller must hold g.mu.
func (g *Game) MillToZoneForEffect(playerID uuid.UUID, n int, dest ZoneKind) ([]uuid.UUID, error) {
	// CR 801.10: out of the resolving effect's range of influence, nothing happens.
	if !g.effectReachesLocked(playerID) {
		return nil, nil
	}
	return g.millThroughReplacementsTailLocked(playerID, n, dest, &millTail{dest: dest})
}

// millPlanLocked validates a mill and chooses the cards it MAY move,
// top of the library first. Shared by both forms above, so they cannot
// disagree about what a mill of n is.
//
// #529: the cards that will move are chosen UP FRONT, top-down, and
// addressed by ID from there — rather than by repeatedly popping
// whatever is on top.
//
// A queued prompt (a milled commander's was one before ADR 0115) leaves
// that card exactly where it was: still on top of the library.
// Re-reading the top each iteration would hand back the same commander
// every time and mill nothing else. Choosing the set first lets the
// fire-and-forget mill proceed AROUND the paused card, which is both
// what CR 701.17a's simultaneous mill wants and the only version that
// does not silently shorten the mill when a commander is in the way.
//
// It takes no `until` and never did anything useful with one. #1159
// moved the clause out of here because it was being answered against
// the cards that came OFF THE LIBRARY rather than the ones that
// ARRIVED (CR 400.7), and #1176 moved it out of the routing loop too:
// a run is a sequence of one-card mill instructions now, so the only
// number this function ever sees is the amount of ONE instruction,
// after its CR 614 window has settled.
//
// The returned cards are the pre-move copies, in library order (top
// first).
//
// Caller must hold g.mu.
func (g *Game) millPlanLocked(playerID uuid.UUID, n int, dest ZoneKind) ([]Card, error) {
	p := g.playerByIDLocked(playerID)
	if p == nil {
		return nil, ErrPlayerNotFound
	}
	switch dest {
	case ZoneGraveyard, ZoneExile:
	default:
		return nil, ErrInvalidParam
	}
	avail := len(p.Library.Cards)
	want := n
	if want > avail {
		want = avail
	}
	plan := make([]Card, 0, want)
	for i := 0; i < want; i++ {
		plan = append(plan, p.Library.Cards[avail-1-i])
	}
	return plan, nil
}

// DestroyPermanentForEffect destroys a battlefield permanent
// (CR 701.8), routing it to its owner's graveyard — or exile if the
// owner is no longer seated. Exposed so effect primitives can call
// it from an already-locked context.
//
// S25 (#77): this is the catalog's destruction verb, so it is where
// indestructible is honoured. A permanent with indestructible is
// left exactly where it is and nil is returned — see
// indestructible.go for why the check cannot live one level down in
// routeBattlefieldCardToOwnerGraveyardLocked, which sacrifice and
// the zero-counter SBAs share.
//
// #667: it is also where "it can't be regenerated" (CR 701.19c) goes.
// Pass DestroyOptions{CantBeRegenerated: true} — Damnation, Day of
// Judgment, Mortify, Putrefy, Pongify and the rest of the family — and
// the flag rides the destroy route onto the CR 614 event, where the
// regeneration built-in reads it and declines (regeneration.go). The
// rider is variadic so the hundred-odd plain "destroy this" calls stay
// as they were; at most one is meaningful.
func (g *Game) DestroyPermanentForEffect(cardID uuid.UUID, opts ...DestroyOptions) error {
	// CR 801.10: out of the resolving effect's range of influence, nothing happens.
	if !g.effectReachesLocked(cardID) {
		return nil
	}
	return g.destroyBattlefieldPermanentLocked(cardID, firstDestroyOptions(opts))
}

// SacrificePermanentForEffect sacrifices a battlefield permanent on
// behalf of its controller (CR 701.21): EventSacrifice fires while
// the card is still on the battlefield, then it takes the ordinary
// route to its owner's graveyard (emitting ZoneMove + LTB, so
// dies-triggers see it, and the CR 903.9a offer follows once it has
// landed).
//
// Sacrifice is not destruction — no indestructible / regeneration
// check applies, which is why this doesn't reuse the destroy path's
// naming. A card that isn't on the battlefield returns
// ErrCardNotFound and emits nothing.
//
// Caller must hold g.mu. Added in S21 sub-PR 1.
func (g *Game) SacrificePermanentForEffect(cardID uuid.UUID) error {
	// CR 801.10: out of the resolving effect's range of influence, nothing happens.
	if !g.effectReachesLocked(cardID) {
		return nil
	}
	// #2178: an opponent's spell or ability can't make its controller
	// sacrifice it; nothing happens.
	if g.effectSacrificeBlockedLocked(g.controllerOfBattlefieldCardLocked(cardID)) {
		return nil
	}
	// #3275: nor can it sacrifice a permanent that can't be sacrificed
	// (CR 101.2); the instruction does nothing.
	if g.cantBeSacrificedLocked(cardID) {
		return nil
	}
	return g.sacrificePermanentLocked(cardID)
}

// ExileCardForEffect moves a card from whatever zone it's in to
// the shared exile zone. The source zone is found by scanning; if
// the card is already in exile, the call is a no-op.
//
// #529: routed through the shared exit primitive so every
// replacement window sees the move. A commander is exiled like any
// other card and its owner is offered the command zone afterwards
// (CR 903.9a, ADR 0115; #372 asked for the offer, and before ADR 0115
// it was a replacement that queued before the move). When a
// replacement's prompt is queued nothing has moved yet and this
// returns nil.
//
// Which is why this is the FIRE-AND-FORGET form: nil means "no error",
// never "it is in exile". A caller with an "if you do" or a "for each
// card exiled this way" hanging off the move uses
// ExileCardKeyedForEffect (one card) or ExileCardsKeyedForEffect
// (several), which wait for the answer and report what landed (#870).
func (g *Game) ExileCardForEffect(cardID uuid.UUID) error {
	// CR 801.10: out of the resolving effect's range of influence, nothing happens.
	if !g.effectReachesLocked(cardID) {
		return nil
	}
	_, err := g.routeCardToZoneLocked(zoneRoute{CardID: cardID, Dst: ZoneExile})
	return err
}

// ExileTopFaceDownForEffect exiles the top n cards of playerID's
// library FACE DOWN (CR 406.3) and returns them in the order they
// left the library. Necropotence's "exile the top card of your
// library face down" is the card this exists for.
//
// The difference from every other exile in the engine is the one
// line that is missing: there is no markCardKnownInZoneLocked call.
// Exile is a public zone, so the ordinary path marks every seat a
// knower and the wire ships the card's name to the whole table. A
// card exiled face down is one no player may look at — including
// the player who exiled it — so its knowledge set is set to the
// FaceDownExiled row of ADR 0069's viewers table, which is nobody,
// and Card.FaceDown is set. (FaceDownForetold is the row foretell
// uses, and its answer is the owner; the route takes the kind so the
// two cannot be told apart by anything but the rule.) An empty
// knowledge set is what
// the wire keys on: protocol.redactCardForViewer strips every
// identifying field (name, costs, abilities, catalog flags) for a
// non-knower. Card.FaceDown is what the client keys on to draw a
// card back for a face-down card the viewer does not know (#95).
//
// Clearing rather than leaving the set alone matters: a library card
// is not always unknown. A player who has just scryed or used
// Sensei's Divining Top is a knower of their own top card, and
// carrying that marking into exile would let exactly one seat read a
// card the rules say nobody can.
//
// Exiling off an empty library is not an error and is not a draw —
// it moves nothing and does NOT set AttemptedEmptyDraw. Necropotence
// with an empty library charges the life and exiles nothing, which
// is why its controller does not lose on the spot.
//
// Caller must hold g.mu. Added in S22.
func (g *Game) ExileTopFaceDownForEffect(playerID uuid.UUID, n int) ([]uuid.UUID, error) {
	plan, err := g.exileTopFaceDownPlanLocked(playerID, n)
	if err != nil || len(plan) == 0 {
		return nil, err
	}
	// #529, #4245: through the shared exit primitive, one card at a time
	// from the previous card's continuation (exileFaceDownLegsKeyedLocked). A leg
	// that opens a prompt (a CR 616.1 ordering of replacements) leaves its
	// card ON the library and resumes the rest of the batch from the
	// answer, so the cards after it are exiled then rather than never.
	// Looping here and stopping at the pause, as this did, exiled one card
	// of a batch of three.
	//
	// The list is what had landed when the call returned: every card on a
	// clean run, and the cards before the pause on a paused one. A card
	// that is waiting on the prompt is not in it. A caller that must act on
	// the finished batch (Necropotence schedules a delivery of the card)
	// reads ExileTopFaceDownKeyedForEffect's tail instead (#4259).
	//
	// NO production caller reads the list any more (#4262: Doomsday
	// Excruciator was the last, and chains ExileTopFaceDownKeyedForEffect per
	// player). It is unreliable on a paused batch, so a new caller that needs
	// the cards must use the Then form; the list stays for the tests that pin
	// what had landed.
	// #4253 slice 3: the batch's end is read off a report rather than a
	// closure over these locals, so a leg's prompt is a restore point.
	report := &faceDownExileReport{}
	err = g.exileFaceDownLegsKeyedLocked(&faceDownExileRun{Player: playerID, Rest: plan, report: report})
	out, done := report.landed, report.done
	if !done {
		// Paused: the cards before the prompt are already in exile.
		for _, id := range plan {
			if g.landedInZoneLocked(id, ZoneExile, uuid.Nil) {
				out = append(out, id)
			}
		}
	}
	return out, err
}

// exileTopFaceDownPlanLocked chooses the cards a face-down exile of the top n
// takes: up front, top first, so that the answer to a prompt on one of them
// does not shift which cards the rest of the batch names (the millPlanLocked
// argument). The library's top is the LAST element, the same read PopTop and
// ExileTopWithPermissionForEffect use. The list is empty when the exile has
// nothing to take.
//
// Caller must hold g.mu.
func (g *Game) exileTopFaceDownPlanLocked(playerID uuid.UUID, n int) ([]uuid.UUID, error) {
	p := g.playerByIDLocked(playerID)
	if p == nil {
		return nil, ErrPlayerNotFound
	}
	if g.Exile == nil || n <= 0 {
		return nil, nil
	}
	avail := len(p.Library.Cards)
	if n > avail {
		n = avail
	}
	plan := make([]uuid.UUID, 0, n)
	for i := 0; i < n; i++ {
		plan = append(plan, p.Library.Cards[avail-1-i].InstanceID)
	}
	return plan, nil
}

// BounceToHandForEffect moves a card from wherever it is to its
// owner's hand. Used by Unsummon and similar. If the owner is no
// longer seated, the call returns ErrPlayerNotFound without moving
// the card.
//
// #529: routed through the shared exit primitive, so the hand — a CR
// 903.9 destination — offers a commander's owner the command zone.
// The CR 400.7 face-down clear the hand owes happens down there, for
// every destination rather than just this one.
func (g *Game) BounceToHandForEffect(cardID uuid.UUID) error {
	// CR 801.10: out of the resolving effect's range of influence, nothing happens.
	if !g.effectReachesLocked(cardID) {
		return nil
	}
	_, err := g.routeCardToZoneLocked(zoneRoute{CardID: cardID, Dst: ZoneHand})
	return err
}

// PutCommanderIntoHandForEffect is "put your commander into your hand
// from the command zone" (Command Beacon): BounceToHandForEffect without
// the CR 903.9b offer (#8876). Its owner chose to fetch that commander,
// so a "yes" to the command zone would only spend the effect for nothing.
// An effect that takes every commander along with something else
// (Campfire) keeps the offer.
func (g *Game) PutCommanderIntoHandForEffect(cardID uuid.UUID) error {
	// CR 801.10: out of the resolving effect's range of influence, nothing happens.
	if !g.effectReachesLocked(cardID) {
		return nil
	}
	_, err := g.routeCardToZoneLocked(zoneRoute{CardID: cardID, Dst: ZoneHand, commanderAnswer: commanderZoneDecline})
	return err
}

// TuckOptions is WHERE on the library a tuck lands. The zero value is
// the top, which is what "put it on top of its owner's library" and the
// bare "shuffles it into their library" (tuck, then shuffle) both want.
//
// It is one struct rather than two positional arguments because the
// position is a property of the ROUTE — it rides across a CR 903.9
// pause and is applied against the SETTLED destination — and because a
// third position (Depth) already existed on its own entry point. The
// `Then` forms take it once and the fire-and-forget forms build it from
// their older positional arguments, so there is one description of a
// tuck and two ways to ask for one.
//
// ToBottom wins if both are set, matching zoneRoute.
type TuckOptions struct {
	// ToBottom sends the card to the BOTTOM of the library
	// (Condemn, Mistveil Plains).
	ToBottom bool

	// Depth places the card N cards down from the top — the
	// God-Eternals' and Teferi's "third from the top" is 3. Zero and
	// 1 both mean the top. A library shorter than the depth takes the
	// card on the bottom.
	Depth int
}

// TuckToLibraryForEffect moves a card from wherever it is onto its
// owner's library — the top (`toBottom` false) or the bottom.
//
// BounceToHandForEffect with a different destination, and it exists
// for the same reason: "put it on top of its owner's library" is a
// printed instruction (Sensei's Divining Top putting itself back,
// Condemn, Hinder) that no other helper can express. MoveCard always
// pushes to the top of its destination, so the bottom case reorders
// afterwards rather than having its own path.
//
// A card leaving the battlefield emits LKI + EventLTB, so dies- and
// leaves-triggers see it; a card coming from anywhere else emits the
// zone move alone. Library cards have no knowers, so this CLEARS the
// card's knowledge set on the way in — a permanent everyone could
// read becomes a face-down card in a hidden zone, and leaving the
// owner marked would let them see their own top card forever.
//
// Caller must hold g.mu. Added in S22.
//
// #529: routed through the shared exit primitive, so the library — a
// CR 903.9 destination — offers a commander's owner the command zone.
// `toBottom` rides along on the route rather than being applied here,
// which is what lets it survive a queued prompt: a commander tucked
// to the bottom whose owner declines still lands on the bottom.
//
// #783: this is the FIRE-AND-FORGET half of the pair, on the same
// route template (tuckRoute) as TuckCardsToLibraryKeyedForEffect. It returns
// nil whether the card moved or a prompt was queued, which is fine for
// a caller with nothing left to do — Sensei's Divining Top putting
// itself back is the last instruction on its ability — and wrong for
// any caller that reads the card's zone, counts what arrived or asks
// the next question. Those use the `Then` form. The same split the
// mill has, for the same reason.
func (g *Game) TuckToLibraryForEffect(cardID uuid.UUID, toBottom bool) error {
	r := tuckRoute(TuckOptions{ToBottom: toBottom})
	r.CardID = cardID
	_, err := g.routeCardToZoneLocked(r)
	return err
}

// TuckToLibraryAtDepthForEffect is TuckToLibraryForEffect with the
// printed position spelled out: depth 1 is the top, depth 3 is
// "into its owner's library third from the top" (Teferi, Hero of
// Dominaria's −3), and a library shorter than the depth takes the
// card on the bottom.
//
// Everything TuckToLibraryForEffect's comment says applies here —
// the LKI + EventLTB on the way off the battlefield, the cleared
// knowledge set on the way into a hidden zone, and the CR 903.9
// prompt that lets a commander's owner choose the command zone
// instead. The depth rides the route, so a commander whose owner
// declines still lands third from the top.
//
// Caller must hold g.mu.
func (g *Game) TuckToLibraryAtDepthForEffect(cardID uuid.UUID, depth int) error {
	r := tuckRoute(TuckOptions{Depth: depth})
	r.CardID = cardID
	_, err := g.routeCardToZoneLocked(r)
	return err
}

// TapTargetForEffect taps a battlefield card. Wrapper around the
// internal path; emits EventTapCard.
func (g *Game) TapTargetForEffect(cardID uuid.UUID) error {
	// CR 801.10: out of the resolving effect's range of influence, nothing happens.
	if !g.effectReachesLocked(cardID) {
		return nil
	}
	return g.setTapStateLocked(cardID, true)
}

// TapTargetForEffectBy is TapTargetForEffect for a tap an effect's
// controller instructs: the EventTapCard it emits carries that player as
// Event.TappedBy, so "whenever you tap an untapped creature an opponent
// controls" (Icewrought Sentry, Solitary Sanctuary) can tell the tap its
// controller caused from one a rule or a cost made. A zero by is
// TapTargetForEffect.
func (g *Game) TapTargetForEffectBy(cardID, by uuid.UUID) error {
	return g.setTapStateByLocked(cardID, true, by)
}

// UntapTargetForEffect untaps a battlefield card.
func (g *Game) UntapTargetForEffect(cardID uuid.UUID) error {
	// CR 801.10: out of the resolving effect's range of influence, nothing happens.
	if !g.effectReachesLocked(cardID) {
		return nil
	}
	return g.setTapStateLocked(cardID, false)
}

// UntapTargetForEffectBy is UntapTargetForEffect naming the player who
// untaps it (EventUntapCard's UntappedBy, S11-05). A zero by is
// UntapTargetForEffect, which names the resolving effect's controller.
func (g *Game) UntapTargetForEffectBy(cardID, by uuid.UUID) error {
	return g.setTapStateByLocked(cardID, false, by)
}

// setTapStateLocked is the internal helper behind TapCard and the
// TapTarget / UntapTarget effect primitives. Caller must hold g.mu.
//
// Both directions are a CHANGE of state (CR 701.26a / 701.26b): a
// permanent that is already tapped does not become tapped, and one
// that is already untapped does not become untapped. Neither emits,
// and neither is an error — "untap target permanent" pointed at an
// upright permanent is a legal instruction that does nothing. The
// guard is what keeps Mesmeric Orb from milling on a Voltaic Key
// pointed at an untapped rock, and Quest for Renewal from banking a
// counter for a tap that never happened.
//
// The untap leg routes through untap.go's primitive so that every
// untap in the engine — this one, the untap step's, a sandbox click
// — announces through the same line of code.
func (g *Game) setTapStateLocked(cardID uuid.UUID, tapped bool) error {
	return g.setTapStateByLocked(cardID, tapped, uuid.Nil)
}

// setTapStateByLocked is setTapStateLocked naming the player whose effect
// instructed a tap (Event.TappedBy), uuid.Nil when none did.
func (g *Game) setTapStateByLocked(cardID uuid.UUID, tapped bool, by uuid.UUID) error {
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.InstanceID != cardID {
			continue
		}
		if !tapped {
			g.untapPermanentByLocked(c, by)
			return nil
		}
		// S11-06: an effect can't tap a permanent that can't become
		// tapped (Ood Sphere); it simply stays untapped.
		if c.Tapped || g.CantBecomeTappedLocked(c) {
			return nil
		}
		c.Tapped = true
		g.EmitEvent(Event{Kind: EventTapCard, CardID: cardID, TappedBy: by})
		return nil
	}
	return ErrCardNotFound
}

// CounterTargetForEffect counters a stack item. Discriminates
// between spell and ability via the stored StackItem.Kind and
// delegates to the appropriate internal helper. Spell counters
// route to the item's owner's graveyard by default.
func (g *Game) CounterTargetForEffect(stackID uuid.UUID) error {
	item, ok := g.StackMeta[stackID]
	if !ok || item == nil {
		return ErrCardNotOnStack
	}
	switch item.Kind {
	case StackItemSpell:
		// CR 701.6a + the "this spell can't be countered" rider
		// (Supreme Verdict). The spell is still a LEGAL TARGET — a
		// Counterspell aimed at it resolves, and then does nothing.
		// Modelling it as an illegal target would be the easy
		// mistake and the wrong one: the counterspell would fizzle
		// instead of resolving, which is observable to anything
		// watching it resolve. Added in S23.
		if g.spellCantBeCounteredLocked(stackID) {
			slog.Info("counter had no effect: spell can't be countered",
				"spell_id", stackID)
			return nil
		}
		return g.counterSpellByEffectLocked(stackID, nil, TuckOptions{}, KeyedTail{})
	case StackItemActivated, StackItemTriggered:
		// #2014: "Spells and abilities can't be countered" (Spider-Punk).
		// The ability stays a legal target, as a covered spell does.
		if g.abilityCantBeCounteredLocked(item) {
			slog.Info("counter had no effect: ability can't be countered",
				"ability_id", stackID)
			return nil
		}
		return g.counterAbilityLocked(stackID)
	default:
		return ErrCardNotOnStack
	}
}

// CounterTargetToZoneForEffect is CounterTargetForEffect with the
// destination exposed — #1230's "counter target spell; if that spell
// is countered this way, put it into its owner's hand / on top of its
// owner's library / exile it instead of into the graveyard" (Remand,
// Memory Lapse, Dissipate; Devious Cover-Up's exile clause in this
// catalog). `dst.Owner` left uuid.Nil means "its owner", which is what
// every one of those destinations prints.
//
// Same "can't be countered" gate as CounterTargetForEffect — a
// destination override does not change that this IS a counter
// (CR 701.6a), so a spell printed uncounterable is untouched by
// either. A countered ABILITY has no destination to redirect
// (CR 701.6b: it ceases to exist), so this behaves exactly like
// CounterTargetForEffect for one.
func (g *Game) CounterTargetToZoneForEffect(stackID uuid.UUID, dst ZoneRef) error {
	item, ok := g.StackMeta[stackID]
	if !ok || item == nil {
		return ErrCardNotOnStack
	}
	switch item.Kind {
	case StackItemSpell:
		if g.spellCantBeCounteredLocked(stackID) {
			slog.Info("counter had no effect: spell can't be countered",
				"spell_id", stackID)
			return nil
		}
		return g.counterSpellByEffectLocked(stackID, &dst, TuckOptions{}, KeyedTail{})
	case StackItemActivated, StackItemTriggered:
		if g.abilityCantBeCounteredLocked(item) {
			slog.Info("counter had no effect: ability can't be countered",
				"ability_id", stackID)
			return nil
		}
		return g.counterAbilityLocked(stackID)
	default:
		return ErrCardNotOnStack
	}
}

// CounterSpellToLibraryKeyedForEffect is "counter target spell. If that
// spell is countered this way, put it on the bottom of / on top of its
// owner's library instead of into that player's graveyard" — Spell
// Crumple's bottom, and each leg of Hinder's "your choice of the top or
// bottom" once the choice is made (#1298, ADR 0088's 2026-09-23
// amendment). `at` is the position: ToBottom, or Depth from the top.
//
// It is a COUNTER (CR 701.6a) with a destination, so it has
// CounterTargetToZoneForEffect's gates: a spell that can't be countered
// is untouched, and a countered ability simply ceases to exist
// (CR 701.6b) — neither reaches a library. The move is the shared stack
// exit, so CR 903.9 offers a commander the command zone and
// flashback's CR 702.34a exile still wins.
//
// `then` is a registered tail (RegisterTail), told the spell as
// TailOutcome.IDs when it is in its owner's library once the move
// settles (CR 400.7), and no IDs for every outcome above and for a
// commander whose owner took the command zone. It rides the counter's
// route as data (#4361 S11c; the closure form,
// CounterSpellToLibraryThenForEffect, is deleted), so a move paused on a
// CR 616 prompt is a restore point. A zero tail is "no continuation".
//
// Caller must hold g.mu in write mode (resolution frame).
func (g *Game) CounterSpellToLibraryKeyedForEffect(stackID uuid.UUID, at TuckOptions, then KeyedTail) error {
	item, ok := g.StackMeta[stackID]
	if !ok || item == nil {
		return g.runKeyedTailLocked(then, nil, 0)
	}
	if item.Kind == StackItemActivated || item.Kind == StackItemTriggered {
		if g.abilityCantBeCounteredLocked(item) {
			slog.Info("counter had no effect: ability can't be countered", "ability_id", stackID)
			return g.runKeyedTailLocked(then, nil, 0)
		}
		if err := g.counterAbilityLocked(stackID); err != nil {
			return err
		}
		return g.runKeyedTailLocked(then, nil, 0)
	}
	if !g.counterableSpellOnStackLocked(stackID) {
		if item.Kind == StackItemSpell {
			slog.Info("counter had no effect: spell can't be countered", "spell_id", stackID)
		}
		return g.runKeyedTailLocked(then, nil, 0)
	}
	var told KeyedTail
	if !then.IsZero() {
		next := copyKeyedTail(then)
		told = KeyedTail{Ref: counteredToLibrary, Next: &next}
	}
	return g.counterSpellByEffectLocked(stackID, &ZoneRef{Kind: ZoneLibrary, Owner: item.Owner}, at, told)
}

// counteredToLibrary is CounterSpellToLibraryKeyedForEffect's filter on
// what the counter's route reports: the spell only when it is in a
// library (a flashback spell's route lands in exile, CR 702.34a, and that
// is not "put into its owner's library"), then the caller's tail (Next).
// An on-disk key: never renamed, never reused.
var counteredToLibrary = RegisterTail("engine/countered-to-library", func(g *Game, o TailOutcome) error {
	var placed []uuid.UUID
	for _, id := range o.IDs {
		if g.landedInZoneLocked(id, ZoneLibrary, uuid.Nil) {
			placed = append(placed, id)
		}
	}
	return g.runKeyedTailLocked(nextTailValue(o.Tail.Next), placed, 0)
})

// counterableSpellOnStackLocked reports whether `stackID` is a spell on
// the stack that a counter would actually counter — what "if that
// spell is countered this way" can be true of. The put_in_library
// prompt asks it before offering a Hinder'd spell's position, so a
// spell that can't be countered is never asked about.
//
// Caller must hold g.mu.
func (g *Game) counterableSpellOnStackLocked(stackID uuid.UUID) bool {
	item, ok := g.StackMeta[stackID]
	if !ok || item == nil || item.Kind != StackItemSpell {
		return false
	}
	if g.Stack == nil || !g.Stack.Contains(stackID) {
		return false
	}
	return !g.spellCantBeCounteredLocked(stackID)
}

// ReturnSpellToHandForEffect returns a spell on the stack to its
// owner's hand WITHOUT countering it: CR 701.6 never applies, so a
// spell printed "can't be countered" is unaffected and nothing
// watching "whenever a spell is countered" fires. Reprieve; the
// second half of Narset's Reversal, once CopySpell has made the copy.
//
// Shares counterSpellLocked's stack-exit body — exitSpellFromStackLocked
// — with `countered: false` and the owner's hand as the fallback
// destination instead of the graveyard, so S29's flashback override
// and the CR 614 / CR 903.9 window through routeCardToZoneLocked apply
// exactly as they do to a counter: a commander Reprieve'd back to hand
// still gets the CR 903.9 offer, and a flashed-back spell bounced this
// way is still exiled instead (CR 702.34a is unconditional about how
// the spell would otherwise leave the stack).
//
// Caller must hold g.mu.
func (g *Game) ReturnSpellToHandForEffect(stackID uuid.UUID) error {
	return g.exitSpellFromStackLocked(stackID, nil, ZoneHand, false)
}

// ExileSpellForEffect exiles a spell from the stack WITHOUT countering
// it — "exile target spell" (#1318). CR 701.6 never applies, so a
// spell printed "can't be countered" is exiled all the same and
// nothing watching "whenever a spell is countered" fires. The third
// verb over exitSpellFromStackLocked, beside the counter and the
// return to hand, and it exists for the reason those two share one
// body: a spell leaving the stack owes the CR 903.9 window, the
// CR 608.2h last-known record and the retirement of its stack record,
// and three spellings of that drift.
//
// Before this there was no exported way to say it, so the one card
// that needed it — airbend, which targets "a creature or spell" —
// went through ExileCardForEffect, and that route did not retire the
// StackMeta entry. The spell's card went to exile, its record stayed,
// and the table could never resolve past it. The route now retires the
// record by source zone (zone_route.go), so both spellings are
// correct; this one is the one that SAYS spell, and refuses anything
// else.
//
// Returns ErrCardNotOnStack for an ID that is not a spell on the
// stack, like its siblings.
//
// Caller must hold g.mu.
func (g *Game) ExileSpellForEffect(stackID uuid.UUID) error {
	return g.exitSpellFromStackLocked(stackID, &ZoneRef{Kind: ZoneExile}, ZoneExile, false)
}

// counterSpellLocked is the lock-free body of CounterSpell. Caller
// must hold g.mu.
//
// #529 folded the two into one body. They had drifted: the public
// CounterSpell honoured flashback's CR 702.34a "exile this card
// instead of putting it anywhere else any time it would leave the
// stack" and this one did not, so a flashed-back spell answered by a
// CATALOG counterspell went to the graveyard while the same spell
// answered from the admin action was exiled. One body, one answer.
//
// The move goes through the shared exit primitive, so a countered
// commander gets the CR 903.9 command-zone choice — #364. When the
// prompt is queued nothing has moved, the stack item is still
// registered, and both complete when the owner answers.
//
// The sandbox action takes no battlefield destination: only an effect's
// counter puts the card there (#5931, CounterTargetToZoneForEffect), with
// the entry window and the controller its card names.
func (g *Game) counterSpellLocked(spellID uuid.UUID, dst *ZoneRef) error {
	if dst != nil && dst.Kind == ZoneBattlefield {
		return ErrInvalidStackDestination
	}
	return g.exitSpellFromStackLocked(spellID, dst, ZoneGraveyard, true)
}

// exitSpellFromStackLocked is the shared body behind counterSpellLocked
// and ReturnSpellToHandForEffect (#1230): CR 701.6a's counter and a
// plain "return target spell to its owner's hand" both remove a spell
// from the stack without letting it resolve, through the same
// destination resolution and the same routeCardToZoneLocked call —
// they differ only in the destination and in whether the move counts
// as a COUNTER for CR 701.6-keyed triggers and for "can't be
// countered" (checked by the caller, not here).
//
// `fallback` is the destination when the caller names none (dst ==
// nil) and no S29 override applies — the owner's graveyard for a
// counter, the owner's hand for a bounce. `countered` sets
// zoneRoute.Countered, which is what actually decides EventCounterSpell
// vs. an ordinary zone move; it is the one bit the two callers
// disagree about.
//
// A caller with a continuation carries it on the route as data, as
// ExileSpellKeyedForEffect and the counter verbs (counter_spell.go) do:
// they build the route with spellExitRouteLocked. (#4361 S11c deleted the
// closure continuation this took, once the counter-instead exile, its
// last caller, was keyed.)
//
// Caller must hold g.mu.
func (g *Game) exitSpellFromStackLocked(spellID uuid.UUID, dst *ZoneRef, fallback ZoneKind, countered bool) error {
	r, err := g.spellExitRouteLocked(spellID, dst, fallback, countered, TuckOptions{})
	if err != nil {
		return err
	}
	_, err = g.routeCardToZoneLocked(r)
	return err
}

// spellExitRouteLocked is exitSpellFromStackLocked's first half: the
// route that takes a spell off the stack, destination resolved and
// every stack-exit override (flashback's CR 702.34a exile, #3863's
// graveyard-to-exile) applied, but nothing moved. The counter verbs
// build it, open the CR 614 window on the counter itself
// (counter_spell.go, #4056) and only then route it, so a replacement of
// the counter sees the move the counter would have made.
//
// `at` is a library POSITION: it rides the route exactly as it does on a
// tuck, so a library destination can be the bottom or N from the top. It
// exists for #1298's counters — Spell Crumple's "put it on the bottom of
// its owner's library" and Hinder's "your choice of the top or bottom" —
// and is ignored for every other destination. The position rides the
// route rather than being applied afterwards for the reason
// zoneRoute.Depth gives: a commander whose owner declines CR 903.9's
// offer still lands where the counter said.
//
// Caller must hold g.mu.
func (g *Game) spellExitRouteLocked(spellID uuid.UUID, dst *ZoneRef, fallback ZoneKind, countered bool, at TuckOptions) (zoneRoute, error) {
	item, ok := g.StackMeta[spellID]
	if !ok || item == nil || item.Kind != StackItemSpell {
		return zoneRoute{}, ErrCardNotOnStack
	}
	if g.Stack == nil || !g.Stack.Contains(spellID) {
		return zoneRoute{}, ErrCardNotOnStack
	}
	// Resolve the destination. nil → the fallback at the spell's
	// owner (a countered spell's graveyard, a returned spell's hand),
	// or exile when that player has left the game (the primitive's
	// own fallback). The stack is illegal, and so is the battlefield for
	// anything but a counter (#5931): either verb MUST move the spell off
	// the stack.
	destKind, destOwner := fallback, item.Owner
	if dst != nil {
		if dst.Kind == ZoneStack || (dst.Kind == ZoneBattlefield && !countered) {
			return zoneRoute{}, ErrInvalidStackDestination
		}
		switch {
		case dst.Kind == ZoneBattlefield:
			// #5931: a COUNTER that puts the card onto the battlefield
			// instead of into its owner's graveyard (Desertion). The
			// route's DstOwner names the controller it enters under;
			// routeCardToZoneLocked hands it to the entry pipeline
			// (counter_onto_battlefield.go). Only a counter: a bounce or
			// a plain exit onto the battlefield is still refused above.
			destKind, destOwner = ZoneBattlefield, dst.Owner
		case g.zoneFromRefLocked(*dst) == nil:
			return zoneRoute{}, ErrZoneNotFound
		default:
			destKind, destOwner = dst.Kind, dst.Owner
		}
	}
	// S29 flashback: "exile this card instead of putting it anywhere
	// else ANY TIME it would leave the stack" (CR 702.34a). It beats
	// the chosen destination whichever verb is asking, so a
	// flashed-back spell answered by Hinder OR by Reprieve is exiled
	// rather than shuffled away — which is the whole difference
	// between a replacement effect and an exile bolted onto the
	// resolution, and the only place in the engine where it is
	// observable.
	for _, c := range g.Stack.Cards {
		if c.InstanceID == spellID && g.altCostExilesFromStackLocked(c, item) {
			destKind, destOwner = ZoneExile, uuid.Nil
			break
		}
	}
	// #3863: the narrower "if that spell would be put into your
	// graveyard, exile it instead" replaces only a graveyard
	// destination; a spell returned to a hand or put into a library
	// goes there.
	if destKind == ZoneGraveyard && exilesInsteadOfGraveyard(item) {
		destKind, destOwner = ZoneExile, uuid.Nil
	}
	// The same clause with the owner's library bottom as the destination
	// (Quintorius, Loremaster).
	bottomInstead := destKind == ZoneGraveyard && bottomsInsteadOfGraveyard(item)
	if bottomInstead {
		destKind, destOwner = ZoneLibrary, uuid.Nil
	}
	r := zoneRoute{
		CardID:    spellID,
		Dst:       destKind,
		DstOwner:  destOwner,
		Countered: countered,
	}
	if destKind == ZoneLibrary {
		r.ToBottom, r.Depth = at.ToBottom, at.Depth
	}
	if bottomInstead {
		r.ToBottom, r.Depth = true, 0
	}
	return r, nil
}

// counterAbilityLocked is the lock-free body of CounterAbility, and
// the ONE place an ability leaves the stack without resolving.
//
// CR 701.6a: "an ability that's countered doesn't go anywhere" — it is
// a DELETION, not a zone change. There is no routeCardToZoneLocked
// call here and there must not be one: the ability's source permanent
// is standing on the battlefield and stays there, the item itself has
// no card, and so none of the exits a countered SPELL contends with
// (the CR 903.9 commander window, flashback's CR 702.34a exile, a
// destination override) has anything to act on. That is also why
// CounterTargetToZoneForEffect's `dst` is meaningless for an ability
// and routes here unchanged.
//
// Caller must hold g.mu.
func (g *Game) counterAbilityLocked(abilityID uuid.UUID) error {
	item, ok := g.StackMeta[abilityID]
	if !ok || item == nil {
		return ErrCardNotOnStack
	}
	if item.Kind != StackItemActivated && item.Kind != StackItemTriggered {
		return ErrCardNotOnStack
	}
	source, controller, label := item.SourceCardID, item.Controller, item.Label
	// #9429, CR 608.2h: for "copy that ability", which doesn't target it.
	g.rememberAbilityLocked(item)
	delete(g.StackMeta, abilityID)
	g.recomputeSplitSecondLocked()
	// #1211: the event shape events.go documents — Source is THE
	// COUNTER, Target is the countered item. This used to put the
	// countered ability's own source card in Source, which the game
	// log reads as "who countered it": the line came out as "Llanowar
	// Elves countered <uuid>", the victim in the attacker's place and
	// an unresolvable stack-item id in the victim's. The emit site
	// does not know the counter (CounterTargetForEffect is called from
	// a resolving effect that has its own item), so Source is left
	// unset exactly as the spell path leaves it, and what the ability
	// CAN say travels instead: the permanent whose ability it was, and
	// the item's label, which is the only name a countered ability has
	// (protocol/log.go renders it).
	out := Event{
		Kind:   EventCounterSpell,
		Actor:  controller,
		CardID: source,
		Target: abilityID,
		Label:  label,
	}
	// #7596: the counter itself is in CauseSource, for the log. The
	// Cause fields stay empty: triggers on "a spell or ability you
	// control counters a spell" read those, and this is no spell.
	g.stampCounterSourceLocked(&out, g.resolutionCauseLocked().Item)
	g.EmitEvent(out)
	return nil
}

// AddCounterForEffect adds (or removes, via negative delta) the
// named counter on a card. Zero deltas are no-ops. Emits
// EventCounterPlaced with the post-change count.
//
// S17 sub-PR 2: routes through the replacement pipeline so a card-
// effect-driven counter placement (Hangarback Walker's ETB,
// Tamiyo's +1 stamping loyalty, …) picks up Doubling Season /
// Hardened Scales like the public AddCounter path. Caller must
// already hold g.mu.
func (g *Game) AddCounterForEffect(cardID uuid.UUID, name string, delta int) error {
	// CR 801.10: out of the resolving effect's range of influence, nothing happens.
	if !g.effectReachesLocked(cardID) {
		return nil
	}
	return g.AddCounterByForEffect(uuid.Nil, cardID, name, delta)
}

// AddCounterByForEffect is AddCounterForEffect with the CR 120.3d
// placer named: `placer` is the player who PUTS the counters, which is
// the proliferating player for CR 701.34 and the damage source's
// controller for an ADR 0056 damage result.
//
// It rides the window on ReplacementEvent.CounterPlacer and lands on
// the emitted EventCounterPlaced as Actor, so "if YOU would put" and
// "whenever YOU put" read a fact. uuid.Nil, which the plain spelling
// above passes, means "whoever the rule says" (#3942,
// counter_placer.go): the controller of the open resolution, which is
// right for every effect that does not say another player puts them.
//
// Caller must already hold g.mu.
func (g *Game) AddCounterByForEffect(placer, cardID uuid.UUID, name string, delta int) error {
	// #1282: one body with the continuation form, so the two cannot
	// drift. A caller that does anything after the placement that reads
	// the counters wants AddCounterByKeyedForEffect instead — this
	// returns nil with NOTHING placed when the window pauses on a
	// CR 616 ordering prompt.
	return g.AddCounterByKeyedForEffect(placer, cardID, name, delta, KeyedTail{})
}

// ReturnFromGraveyardForEffect moves a card from a player's
// graveyard to one of: owner's hand (default), battlefield (for
// Reanimate-style effects), or library top (top-of-library). The
// dest ZoneKind is one of ZoneHand, ZoneBattlefield, ZoneLibrary.
// Errors if the card isn't in a graveyard.
//
// A hand or library return can pause on a commander's owner's CR 903.9b
// choice, so what the effect does next must not read where the card is:
// write it as a later step (ResolveSteps, Do) or as the tail of
// BounceCardsToHandKeyedForEffect / TuckCardsToLibraryKeyedForEffect.
//
// The card lands under its OWNER's control. Reanimation that says
// "under your control" must use
// ReturnFromGraveyardUnderControlForEffect instead — see the note
// there for why the difference is not cosmetic.
func (g *Game) ReturnFromGraveyardForEffect(cardID uuid.UUID, dest ZoneKind) error {
	return g.ReturnFromGraveyardUnderControlForEffect(cardID, dest, uuid.Nil)
}

// ReturnFromGraveyardUnderControlForEffect is
// ReturnFromGraveyardForEffect with an explicit controller for the
// battlefield case: "put target creature card from A GRAVEYARD onto
// the battlefield UNDER YOUR CONTROL" (Reanimate, Portal to
// Phyrexia). uuid.Nil means "under its owner's control", which is
// the older behaviour and what Zombify-style "from your graveyard"
// text wants.
//
// This exists because the two were previously the same thing, and
// that was a real bug the moment a card reached across the table:
// the destination was picked off the graveyard's owner, so
// reanimating an opponent's creature handed the creature back to the
// opponent — the single most valuable line in a reanimator deck,
// silently inverted. Hand / library destinations are unaffected;
// those genuinely do go to the owner's zones, whoever cast the
// spell.
//
// The controller is stamped BEFORE the events fire, not after, so
// the layer listener, the trigger harvester and anything watching
// EventETB all see the permanent under the right control. Actor on
// both events is the new controller for the same reason.
//
// Caller must hold g.mu.
func (g *Game) ReturnFromGraveyardUnderControlForEffect(cardID uuid.UUID, dest ZoneKind, controller uuid.UUID) error {
	_, err := g.returnFromGraveyardLocked(cardID, dest, controller, false)
	return err
}

// ReturnFromGraveyardTappedForEffect is
// ReturnFromGraveyardUnderControlForEffect with the CR 614
// "enters tapped" clause riding the same event
// ReturnToBattlefieldForEffect's `tapped` already does for the
// exile-return path (#1178) — Reassembling Skeleton and Drownyard
// Temple's own printed "return this card from your graveyard to the
// battlefield tapped" (#1284).
//
// A separate function rather than a fourth parameter on
// ReturnFromGraveyardUnderControlForEffect on purpose: that one has
// call sites across the catalog and the engine's own tests today, all
// of them meaning "untapped", and a bare positional bool at the end
// of an existing signature is the kind of change a diff reviews past
// without noticing which call sites silently kept the old meaning and
// which needed the new one. `tapped` is meaningless for anything but
// Dest == ZoneBattlefield, same as ReturnToBattlefieldForEffect's.
//
// Caller must hold g.mu.
func (g *Game) ReturnFromGraveyardTappedForEffect(cardID uuid.UUID, dest ZoneKind, controller uuid.UUID, tapped bool) error {
	_, err := g.returnFromGraveyardLocked(cardID, dest, controller, tapped)
	return err
}

// ReturnToBattlefieldForEffect is "return it to the battlefield"
// (optionally TAPPED) said of a card whose zone the effect does not
// know — which is exactly what a delayed trigger keyed on "when it
// dies or is exiled" is holding (#1178, earthbend.go).
//
// It dispatches on where the card actually is. Exile and a graveyard
// are the two zones such a trigger can find it in, and each already
// has its own entry point with its own CR 400.7 bookkeeping — the
// exile return re-mints the instance ID, the graveyard return leaves
// it and relies on the re-minted battlefield-entry stamp — so this is
// a ROUTER over the two, not a fourth entry primitive. Anywhere else
// (a hand, a library, the battlefield already) is ErrCardNotFound:
// the object the effect named is not where it was left, which is the
// CR 608.2b posture and the caller's to swallow.
//
// `controller` uuid.Nil means "under its owner's control", which is
// what a return naming no controller gets (CR 400.3).
//
// Returns the entering permanent's ID, or uuid.Nil when nothing
// entered — the entry pipeline can cancel or redirect the move, and it
// can PAUSE, in which case the entry completes from the resume and
// nothing is reported here.
//
// Caller must hold g.mu.
func (g *Game) ReturnToBattlefieldForEffect(cardID, controller uuid.UUID, tapped bool) (uuid.UUID, error) {
	src := g.findCardZoneLocked(cardID)
	if src == nil {
		return uuid.Nil, ErrCardNotFound
	}
	switch src.Kind {
	case ZoneExile:
		return g.ReturnFromExileToBattlefieldForEffect(cardID, controller, tapped)
	case ZoneGraveyard:
		return g.returnFromGraveyardLocked(cardID, ZoneBattlefield, controller, tapped)
	}
	return uuid.Nil, ErrCardNotFound
}

// returnFromGraveyardLocked is the shared body of the two graveyard
// entry points above, plus the `tapped` clause neither of the older
// spellings could state.
//
// `tapped` rides onto the CR 614 event rather than being OR-ed in
// afterwards, for the reason SearchLibrarySpec.TappedOnEntry and
// ReturnFromExileToBattlefieldForEffect both give: a resume reads
// ev.EntersTapped and has no idea what effect sent the card, so a
// return that paused on an entry prompt would otherwise come back
// untapped. It is meaningless for a hand or library destination and
// ignored there.
//
// Caller must hold g.mu.
func (g *Game) returnFromGraveyardLocked(cardID uuid.UUID, dest ZoneKind, controller uuid.UUID, tapped bool) (uuid.UUID, error) {
	return g.returnFromGraveyardFaceLocked(cardID, dest, controller, tapped, FaceDownNone, nil, nil)
}

// ReturnFromGraveyardFaceDownForEffect is "return it to the
// battlefield FACE DOWN under its owner's control. It's a Forest land."
// — Yedora, Grave Gardener; and, with a controller and `tapped`,
// Missy's "under your control face down and tapped. It's a 2/2
// Cyberman artifact creature."
//
// It is the reanimation door (the CR 614 entry pipeline, the resume,
// the controller stamped before the pipeline runs) with the face-down
// state riding the entry EVENT, exactly as a morph's does — so the
// one entry finisher lands it as a CR 708.2 object whose controller
// is its only knower, and no ETB trigger or "as enters" hook fires
// because CatalogKey has already gone silent (CR 708.2a).
//
// The kind is FaceDownTurned: an effect put it here, not a keyword,
// so only the card's own morph or disguise brings it back up
// (CR 708.7, CR 702.37e). `listed` is the body the card lists
// (CR 708.2); nil is the default nameless 2/2.
//
// `controller` uuid.Nil means "under its owner's control". Returns
// the entering permanent's ID, uuid.Nil when nothing entered, and
// ErrCardNotFound when the card is not in a graveyard any more —
// the CR 400.7 answer a "return it" trigger swallows.
//
// Caller must hold g.mu. Added for #1270.
func (g *Game) ReturnFromGraveyardFaceDownForEffect(cardID, controller uuid.UUID, tapped bool, listed *FaceDownListing) (uuid.UUID, error) {
	return g.returnFromGraveyardFaceLocked(cardID, ZoneBattlefield, controller, tapped, FaceDownTurned, listed, nil)
}

// ReturnFromGraveyardWithCountersForEffect is "return it to the
// battlefield [tapped] under its owner's control WITH <counters> ON
// IT" — Feign Death's "with a +1/+1 counter on it" (#1584). The
// counters are a CR 614.1c "enters with" clause, so they ride the
// entry EVENT exactly as `tapped` does: a replacement that watches
// counters (Hardened Scales, Doubling Season) sees them, an ETB
// trigger finds them already on the permanent, and a resume after an
// entry prompt still places them. Adding them on the line after the
// return would do none of that.
//
// Same contract as ReturnFromGraveyardTappedForEffect otherwise:
// `controller` uuid.Nil is "under its owner's control", and
// ErrCardNotFound is the CR 400.7 answer when the card is not in a
// graveyard any more. Returns the entering permanent's ID, uuid.Nil
// when nothing entered or the entry paused.
//
// Caller must hold g.mu.
func (g *Game) ReturnFromGraveyardWithCountersForEffect(cardID, controller uuid.UUID, tapped bool, counters map[string]int) (uuid.UUID, error) {
	return g.returnFromGraveyardFaceLocked(cardID, ZoneBattlefield, controller, tapped, FaceDownNone, nil, counters)
}

// returnFromGraveyardFaceLocked is returnFromGraveyardLocked with the
// face-down state a battlefield entry lands in, and the counters it
// enters with. FaceDownNone is every face-up return; nil counters is
// every return that names none.
func (g *Game) returnFromGraveyardFaceLocked(cardID uuid.UUID, dest ZoneKind, controller uuid.UUID, tapped bool, faceDown FaceDownKind, listed *FaceDownListing, counters map[string]int) (uuid.UUID, error) {
	return g.returnFromGraveyardEntryLocked(cardID, dest, controller, tapped, faceDown, listed, counters, false, TargetRef{}, entryThen{})
}

// ReturnFromGraveyardToBattlefieldKeyedForEffect is
// ReturnFromGraveyardTappedForEffect to the battlefield with the rest of
// the effect as data (#4253 slice 6), the graveyard twin of
// ReturnFromExileToBattlefieldKeyedForEffect: `then` is a registered tail
// (RegisterTail), told the entering permanent as TailOutcome.IDs (a
// graveyard return keeps the instance ID; empty when nothing entered).
// Animate Dead and Last Voyage of the _____ attach to the permanent from
// it, because a returning Clone or a creature with a pay-life entry pauses
// the entry. It runs exactly once: at once when nothing paused, from the
// resume when something did, and with nothing when the card is not in a
// graveyard, when a replacement cancelled or redirected the entry, or when
// the prompt was taken away. (The closure form,
// ReturnFromGraveyardToBattlefieldThenForEffect, was deleted in #4253's
// last part once nothing called it.) A question the entry asks (a Clone's copy, a
// shockland's life) is then a restore point.
//
// Caller must hold g.mu.
func (g *Game) ReturnFromGraveyardToBattlefieldKeyedForEffect(cardID, controller uuid.UUID, tapped bool, then KeyedTail) error {
	return g.returnFromGraveyardThenLocked(cardID, controller, tapped, nil, entryThen{keyed: then})
}

// returnFromGraveyardThenLocked is the body of the graveyard-to-
// battlefield doors with a continuation, in either form.
//
// Caller must hold g.mu.
func (g *Game) returnFromGraveyardThenLocked(cardID, controller uuid.UUID, tapped bool, counters map[string]int, then entryThen) error {
	if z := g.findCardZoneLocked(cardID); z == nil || z.Kind != ZoneGraveyard {
		if !then.isZero() {
			return then.run(g, uuid.Nil)
		}
		return nil
	}
	_, err := g.returnFromGraveyardEntryLocked(cardID, ZoneBattlefield, controller, tapped, FaceDownNone, nil, counters, false, TargetRef{}, then)
	return err
}

// ReturnFromGraveyardWithCountersKeyedForEffect is
// ReturnFromGraveyardToBattlefieldKeyedForEffect with counters the card
// enters with (#4253 slice 6): the rest of the effect is data.
//
// Caller must hold g.mu.
func (g *Game) ReturnFromGraveyardWithCountersKeyedForEffect(cardID, controller uuid.UUID, tapped bool, counters map[string]int, then KeyedTail) error {
	return g.returnFromGraveyardThenLocked(cardID, controller, tapped, counters, entryThen{keyed: then})
}

// returnFromGraveyardEntryLocked is the body of every graveyard return,
// with the caller's continuation for a battlefield entry (nil for none).
// `host` is what the effect says the card enters attached to (#5677),
// the zero value for a return that names nothing.
//
// A dies trigger returning what a melded or merged permanent became returns
// each card of it (CR 712.21c, 730.3c); the others go first.
func (g *Game) returnFromGraveyardEntryLocked(cardID uuid.UUID, dest ZoneKind, controller uuid.UUID, tapped bool, faceDown FaceDownKind, listed *FaceDownListing, counters map[string]int, asAura bool, host TargetRef, then entryThen) (uuid.UUID, error) {
	if z := g.findCardZoneLocked(cardID); z != nil && z.Kind == ZoneGraveyard {
		for _, id := range g.TrackedSiblingsForEffect(cardID, ZoneGraveyard) {
			if _, err := g.returnOneFromGraveyardLocked(id, dest, controller, tapped, faceDown, listed, counters, asAura, host, entryThen{}); err != nil && !errors.Is(err, ErrCardNotFound) {
				return uuid.Nil, err
			}
		}
	}
	return g.returnOneFromGraveyardLocked(cardID, dest, controller, tapped, faceDown, listed, counters, asAura, host, then)
}

// returnOneFromGraveyardLocked is returnFromGraveyardEntryLocked for the one
// card.
func (g *Game) returnOneFromGraveyardLocked(cardID uuid.UUID, dest ZoneKind, controller uuid.UUID, tapped bool, faceDown FaceDownKind, listed *FaceDownListing, counters map[string]int, asAura bool, host TargetRef, then entryThen) (uuid.UUID, error) {
	src := g.findCardZoneLocked(cardID)
	if src == nil || src.Kind != ZoneGraveyard {
		return uuid.Nil, ErrCardNotFound
	}
	// Identify the graveyard's owner so we can route to the same
	// player's hand / library. (Graveyards are per-player; Zone.Owner
	// holds the ID.)
	ownerID := src.Owner
	owner := g.playerByIDLocked(ownerID)
	if owner == nil {
		return uuid.Nil, ErrPlayerNotFound
	}
	var destZone *Zone
	switch dest {
	case ZoneHand:
		destZone = owner.Hand
	case ZoneLibrary:
		destZone = owner.Library
	case ZoneBattlefield:
		destZone = g.Battlefield
	default:
		return uuid.Nil, ErrZoneNotFound
	}
	if destZone.Kind == ZoneBattlefield {
		newController := controller
		if newController == uuid.Nil {
			newController = ownerID
		}
		if p := g.playerByIDLocked(newController); p == nil {
			newController = ownerID
		}
		// Stamp the controller BEFORE the pipeline runs. A
		// replacement that asks "is this entering permanent mine?"
		// (Authority of the Consuls) reads Card.Controller, and while
		// the card sits in the graveyard that field still names
		// whoever controlled it when it died — which, for a
		// reanimated opponent's creature, is the wrong player.
		for i := range src.Cards {
			if src.Cards[i].InstanceID == cardID {
				src.Cards[i].Controller = newController
				break
			}
		}
		// #263: a reanimated permanent enters the battlefield like
		// any other, so the CR 614 entry pipeline has to run on it.
		// Skipping it meant a reanimated shockland ignored its own
		// enters-tapped clause and a creature reanimated under an
		// opponent's nose dodged Authority of the Consuls.
		//
		// #478: and the entry can PAUSE — a reanimated shockland is
		// asked to pay, two entry replacements queue the CR 616
		// ordering prompt. It used to be dropped on that pause; it is
		// resumable now, through the same finisher the unpaused path
		// runs, so nothing moves until the answer arrives and then the
		// permanent enters exactly as it would have.
		//
		// #1178: and the effect's own "return it TAPPED" clause rides
		// the event for the third reason in that list — a resume reads
		// ev.EntersTapped and nothing else knows what asked for the
		// return.
		ev := &ReplacementEvent{
			Kind:         RepEventMove,
			Actor:        newController,
			CardID:       cardID,
			OldZone:      ZoneGraveyard,
			NewZone:      ZoneBattlefield,
			EntersTapped: tapped,
			// #1270: a face-down return rides the event the way a
			// morph's entry does, so the one finisher lands it.
			FaceDown:       faceDown,
			FaceDownListed: listed,
			entryResumable: true,
			// ADR 0154's 2026-10-23 amendment: "return it … It's an Aura".
			entersAsAura: asAura,
			// #5677: the effect names the host, so CR 303.4f does not ask
			// and CR 303.4i answers an illegal one (aura_host.go).
			auraHost:      host,
			auraHostFixed: host.Kind != "",
		}
		// #1584: the effect's own "with N counters on it", seeded
		// before the window opens so a counter replacement sees it.
		for name, n := range counters {
			ev.AddCounterAtETB(name, n)
		}
		if !then.isZero() {
			// ADR 0154: the caller's continuation, run from the landing
			// whether the entry settled inline or on a resume.
			ev.entryTail = &entryTail{keyed: then.keyed}
		}
		return g.enterBattlefieldThroughPipelineLocked(ev)
	}
	// A hand or library destination is not an entry, so `tapped` means
	// nothing. It is a routed move like a bounce: a commander's owner may
	// put it into the command zone instead (CR 903.9b), and then nothing
	// has moved when this returns (#9411).
	if _, err := g.routeCardToZoneLocked(zoneRoute{
		CardID:   cardID,
		Dst:      dest,
		DstOwner: ownerID,
		Actor:    ownerID,
	}); err != nil {
		return uuid.Nil, err
	}
	return uuid.Nil, nil
}

// SearchLibrarySpec is the full description of one "search your
// library for ..." effect. Every field except Player and Pred has a
// useful zero value, so the older positional entry points below stay
// one-line wrappers over it.
//
// The spec exists because a search is no longer a single synchronous
// mutation: when the library offers more matches than the effect may
// take, the searcher gets a real PendingChoiceSearchLibrary prompt
// and the rest of the effect has to wait for their answer. `Then`
// is that continuation.
type SearchLibrarySpec struct {
	// Player is the searcher — always the owner of the library being
	// searched. Assassin's Trophy makes the VICTIM search, so this is
	// not necessarily the resolving spell's controller.
	Player uuid.UUID

	// Source is the card that caused the search, used only as prompt
	// context on the wire. Optional.
	Source uuid.UUID

	// Pred filters the library. nil matches every card (Gamble).
	Pred func(Card) bool

	// Dest is one of ZoneHand, ZoneBattlefield, ZoneLibrary, ZoneExile.
	Dest ZoneKind

	// FaceDown exiles the taken cards face down (CR 406.3a) when Dest
	// is ZoneExile — the zero value, FaceDownNone, is an ordinary
	// face-up exile. Rides straight onto the zoneRoute the takes are
	// routed through (searchRoute), the same way it does for every
	// other exit, so CR 614 and CR 903.9 still see the move and
	// applyFaceDownLandingLocked still decides who may look. Ignored
	// for any other Dest. No printed card in the catalog sets it yet;
	// it exists so a future "search your library for a card, exile it
	// face down" does not reopen this file.
	FaceDown FaceDownKind

	// LibraryOwner is the seat whose library is actually searched,
	// when that is not Player — Bribery's "search TARGET OPPONENT's
	// library", where the caster (Player) does the choosing but the
	// pile scanned, shuffled and left un-knowing afterwards is the
	// target's. The zero value (uuid.Nil) means "the same as Player",
	// which is what every search before #1230 already meant and what
	// every other field on this spec keeps assuming: the chooser, the
	// knower grant, the entering CONTROLLER (searchEnterBattlefieldLocked)
	// and the stamped Actor are all Player regardless, exactly as
	// Bribery's "under YOUR control" wants. Assassin's Trophy's
	// "that player searches" is not this — there Player already IS
	// the searched owner, so LibraryOwner is unset.
	LibraryOwner uuid.UUID

	// Limit is the maximum number of cards taken. <= 0 means 1.
	// Meaningless with Unbounded set.
	Limit int

	// Unbounded is "search your library for ANY NUMBER of … cards"
	// (Ugin, Eye of the Storms' −11): the searcher may take as many
	// of the matches as they choose, from zero up to all of them, and
	// nothing about the count forces a decision the way Limit's
	// "take every match" shortcut does. Separate from Limit rather
	// than a sentinel value on it (0 already means "default to 1")
	// for the reason CounterCost.Variable is its own bool beside a
	// numeric field rather than overloading one: a search that finds
	// exactly one match still has to ask, because "any number"
	// includes zero.
	Unbounded bool

	// Reveal marks the TAKEN cards known to every seated player (CR
	// "reveal"). It never reveals the cards that were merely
	// considered — see queueSearchChoiceLocked for why that
	// distinction is load-bearing.
	Reveal bool

	// Shuffle shuffles the library once the search is finished, and
	// wipes per-card knowledge with it.
	Shuffle bool

	// TappedOnEntry forces a fetched permanent tapped. It expresses
	// the FETCHING effect's printed text ("put it onto the
	// battlefield tapped" — Cultivate, Solemn Simulacrum, Path to
	// Exile), NOT the fetched card's own enters-tapped clause; the
	// CR 614 pipeline owns that one. The two are OR-ed: a Darkslick
	// Shores fetched by Cultivate is tapped because Cultivate says
	// so, and one fetched by Skyshroud Claim is tapped only if its
	// own condition fires.
	TappedOnEntry bool

	// EntersWithCounters are the counters a fetched permanent enters
	// with, keyed by counter name — "put that card onto the
	// battlefield with an additional +1/+1 counter on it" (Neoform,
	// #2098). Meaningful only for Dest ZoneBattlefield.
	//
	// Like TappedOnEntry it expresses the FETCHING effect's printed
	// text, and like a token's Counters (#762) it is SEEDED onto the
	// entry event rather than placed afterwards: the counters go
	// through the CR 614 counter pipeline (a Doubling Season doubles
	// them), are there before EventETB fires so a watcher reading
	// the entering creature sees the finished object, and survive a
	// paused entry because a resume reads ev.EntersWithCounters. The
	// card's own "enters with" clauses add on top, which is what
	// "additional" means. CR 614.1c, 122.6.
	EntersWithCounters map[string]int

	// EntersAttachedTo is the host the fetching effect names for an Aura
	// it puts onto the battlefield — Light-Paws' "put that card onto the
	// battlefield attached to Light-Paws" (#3158). Seeded onto the entry
	// event, so the Aura enters attached and is not asked CR 303.4f's
	// question; one that can't legally enchant the host stays in the
	// library (CR 303.4i). The zero value is every other search, whose
	// Aura chooses its host as it enters (aura_host.go).
	EntersAttachedTo TargetRef

	// LinkTo is CR 607.2a's "exiled with <this>" for a search that exiles
	// what it finds (#4077, The Creation of Avacyn): the taken cards
	// carry Card.ExiledWith naming this OBJECT, so a later chapter of
	// the same permanent finds "the exiled card" with ExiledWithForEffect
	// and a different object (or the same card back from a bounce) finds
	// nothing. Combined with FaceDownHidden the card is also HiddenBy
	// this object, so the controller of the permanent that exiled it may
	// look at it (CR 406.3, the hideaway viewer rule). Plain data, no
	// closure. Meaningful only with Dest ZoneExile; zero links nothing.
	LinkTo PermissionCardRef

	// Optional marks a "you MAY search" — the whole search is optional,
	// which is a different thing from failing to find (#3053).
	//
	// Failing to find is the engine's default for any search that
	// names a quality (Pred or Validate set; CR 701.23b): the prompt
	// always carries a "find nothing" answer, even with exactly one
	// match, with no flag needed. So Optional is NOT how a card gets
	// "fail to find" any more. Set it only when the printed text says
	// "you may search" — Assassin's Trophy's victim, Path to Exile,
	// Solemn Simulacrum — or when an UNCONDITIONAL search ("a card")
	// is itself optional, since that is the one case the quality rule
	// does not already cover.
	//
	// An Optional search's prompt also carries a "don't search"
	// answer (DeclineSearchLibrary, #4134). That is a different
	// thing from answering with no cards: a search that finds nothing
	// is still a search (CR 701.23), so the library is shuffled and
	// "whenever a player searches" triggers fire; a search the player
	// declined never happened, so none of that does, and the library
	// keeps its order. Only the instruction after the search
	// (Then) still runs. The question is asked before the list is
	// shown (looking is searching, CR 701.23a): the prompt opens
	// undecided, "search" reveals the candidates, and from then on
	// there is no decline.
	Optional bool

	// UpTo is "search your library for UP TO N cards" with no stated
	// quality (#3053). A quality-bearing search already allows fewer
	// than N (CR 701.23b); this is for the unconditional ones, where
	// CR 701.23d would otherwise make the searcher find all N. "Up to"
	// is what lets the count come out short.
	UpTo bool

	// Reason is the prompt's banner copy. Defaults to a generic
	// "Search your library".
	Reason string

	// TimeLimit is "you have ten seconds to search your library" (S9-09,
	// owner answer Q11 (a)): the prompt is timed on the table clock
	// (timed_prompt.go). When it runs out the search ends having found
	// nothing (CR 701.23b), and the library is still shuffled. Zero is
	// untimed. Read only as the prompt opens; a search that needs no
	// prompt is not timed.
	TimeLimit time.Duration

	// Rule is an extra legality check on the picked SET, for clauses
	// the per-card predicate cannot express: a registered set rule
	// (RegisterSearchRule, #4253 slice 5) and the number it reads.
	// Myriad Landscape's "two basic land cards that SHARE A LAND TYPE"
	// is the case: no predicate over one card can say it. Never asked
	// of an empty pick, which is always legal — you may always fail to
	// find. The closure form (Validate) is gone since #4361 S4: a search
	// prompt holds only data, so a table waiting on one is a restore
	// point.
	Rule SearchRule

	// ThenTail is the rest of the effect, run once the search has
	// finished — immediately when no prompt was needed, and from
	// ResolveSearchLibrary when one was: a registered continuation
	// (RegisterTail, #4253 slice 3), told the instance IDs actually
	// taken, in the order they were taken, as TailOutcome.IDs, so an
	// effect like Fabled Passage's "then ... untap THAT LAND" can name
	// what it found instead of re-deriving it. A zero tail is "nothing
	// follows". The closure form (Then) is gone since #4361 S4.
	ThenTail KeyedTail

	// OntoBattlefieldIfSubtype is "put it into your hand. If <it is the
	// chosen type>, put that card onto the battlefield instead" (#5406,
	// Celestial Reunion): with Dest ZoneHand and Limit 1, a found card
	// that has this subtype goes to the battlefield instead of the hand
	// (CR 614.1a). Decided as the card is found and revealed, before it
	// moves, so the card never passes through the hand; an Opposition
	// Agent's exile still replaces either. Read with Card.HasSubtype, so
	// a changeling card is every creature type (CR 702.73a). Empty is the
	// ordinary search. Ignored for any other Dest or Limit.
	OntoBattlefieldIfSubtype string

	// FirstEntersUnderControlOf, when set, is "put one of them onto the
	// battlefield under <that player>'s control and the rest under your
	// own" (Rootweaver Druid, #5507): of a battlefield search's takes, the
	// first one the searcher picked enters under that player's control and
	// the rest under the searcher's, as the searcher puts them.
	FirstEntersUnderControlOf uuid.UUID

	// ToTop puts the found cards on TOP of the library, after the
	// shuffle, when Dest is ZoneLibrary. It is what the "search your
	// library for a card, then shuffle and PUT THAT CARD ON TOP"
	// tutors print — Vampiric Tutor, Enlightened Tutor, Worldly
	// Tutor, Mystical Tutor, Imperial Seal.
	//
	// The ordering is the whole clause. Shuffling first and placing
	// second is what makes the card a known quantity on an unknown
	// library; doing it the other way round would shuffle the card
	// you just tutored back into the deck.
	//
	// With ToTop false, Dest: ZoneLibrary keeps its older meaning —
	// "leave it where it is", which is a search that only reveals.
	// Ignored for any other destination. Added in S22.
	ToTop bool

	// Depth is ToTop's position, for "then shuffle and put that card
	// THIRD from the top" (Long-Term Plans, ADR 0088 Decision 4): the
	// found card goes Depth cards down, through Zone.InsertFromTop, so
	// 0 and 1 are the top and a library shorter than Depth takes the
	// card on the bottom. Meaningful only with ToTop.
	Depth int

	// AlsoGraveyard is "search your library AND/OR GRAVEYARD" (#3217,
	// Finale of Devastation, Tower Winder, Ajani's Aid): the searcher's
	// graveyard is searched beside the library, under the same
	// predicate, in the same prompt.
	//
	// "And/or" lets the searcher choose which zones to look in, so the
	// rules put no must-find on the graveyard half: a player may search
	// only the library and fail to find with a match sitting in the
	// graveyard (CR 701.23b), exactly as for a plain library search. The
	// floor is therefore zero for a search with a stated quality, and an
	// unconditional "a card" search still has to find min(limit, cards in
	// both zones) (CR 701.23d).
	//
	// What the zone changes is the shuffle ("If you search your library
	// this way, shuffle"): a take that comes entirely from the graveyard
	// neither shuffles nor fires EventSearchLibrary.
	//
	// Which zones were searched is the searcher's answer, and it is asked
	// FIRST (#4516, #4519, CR 701.23): the prompt opens on "your library,
	// your graveyard, or both" (ChooseSearchZones, the wire's
	// search_zones) and shows no library card until the library is chosen,
	// because looking through the library is searching it (CR 701.23a). The
	// library is shuffled, and EventSearchLibrary fires, if and only if it
	// was chosen, whatever is then taken, nothing included; a graveyard-only
	// search never offers a library card and never shuffles. The graveyard
	// searched is the library owner's, so
	// combining this with LibraryOwner is not meaningful. Dest must be a
	// zone the cards leave to (hand, battlefield, exile); ZoneLibrary
	// with ToTop is not supported.
	AlsoGraveyard bool

	// BothZones makes an AlsoGraveyard search "search your library AND
	// graveyard" (#6156, Ecological Appreciation): both zones are named, so
	// both are searched and no zone question is asked. The library is
	// always searched (CR 701.23a), so EventSearchLibrary fires and an
	// Opposition Agent sees it whatever is taken, and a take wholly out of
	// the graveyard is still a library search. Ignored without
	// AlsoGraveyard or AlsoHand.
	//
	// With AlsoHand and no AlsoGraveyard it is "search your hand AND
	// library" (S82 #6479, Grizzled Huntmaster): both zones named, both
	// searched, no zone question, the library always searched and
	// shuffled (searchesLibraryAndHand).
	BothZones bool

	// HoldFound is "search ... and reveal them" where the found cards stay
	// where they were found until the rest of the effect sends them
	// somewhere (#6156: Ecological Appreciation's "an opponent chooses two
	// of those cards", Verdant Mastery's split between battlefields and
	// hand). With Dest ZoneLibrary and ToTop unset, the found cards (in the
	// library, or with AlsoGraveyard in the graveyard) are revealed, are
	// not moved, and are handed to ThenTail as TailOutcome.IDs in the order
	// taken; without it that "leave it where it is" search hands ThenTail
	// nothing. CR 701.20a: a card revealed by an effect stays revealed for
	// as long as the parts of the effect it is relevant to take. Ignored
	// for any other Dest.
	HoldFound bool

	// AlsoGraveyardAndHand is "search <that player's> graveyard, hand,
	// and library" (#3988, CR 701.23; Kotose, the Silent Spider, and the
	// Surgical Extraction family): the library owner's graveyard and hand
	// are searched beside the library, under the same predicate, in one
	// prompt (PendingChoice.SearchGraveyardCards and SearchHandCards say
	// which candidate is where).
	//
	// Unlike AlsoGraveyard's "and/or", the clause names all three zones,
	// so all three are searched: the library is always searched, and the
	// search always fires EventSearchLibrary and shuffles when Shuffle is
	// set, whatever was taken. A hand is a hidden zone, so a search with
	// a stated quality may find nothing there (CR 701.23b). Kotose and
	// Surgical Extraction say "any number" (Unbounded); the rest of the
	// family says "all" (TakeAll). The searcher looks at the whole hand
	// as they search it, so every card in it becomes known to them, and
	// the owner keeps knowing their own cards. Dest must be a zone the
	// cards leave to.
	AlsoGraveyardAndHand bool

	// AlsoHand is "search your hand and/or library" (Last Light of Durin's
	// Day): the searcher's own hand is searched beside the library, under
	// the same predicate, in the same prompt (PendingChoice.SearchHandCards
	// says which candidates are in the hand). It is AlsoGraveyard's twin for
	// the hand, with no graveyard in it.
	//
	// "And/or" lets the searcher choose which zones to look in, so a search
	// with a stated quality may find nothing whatever the hand holds (CR
	// 701.23b), and "If you search your library this way, shuffle" is the
	// card's Shuffle. The zones are asked first, exactly as for AlsoGraveyard
	// (#4519): "your library, your hand, or both", no library card shown
	// until the library is chosen, and the library shuffled and the search
	// announced if and only if it was chosen; a hand-only search neither
	// shuffles nor fires EventSearchLibrary. The hand searched is the
	// library owner's own, so combining this with LibraryOwner is not
	// meaningful. Dest must be a zone the cards leave to.
	//
	// AlsoHand WITH AlsoGraveyard is "search your graveyard, hand, and/or
	// library" (#5408, Say Its Name): all three zones are offered, and the
	// zone question asks any non-empty subset of them (search_other_zone
	// SearchZoneGraveyardAndHand). The library is shuffled, and the search
	// announced, if and only if the library is among the chosen zones (CR
	// 701.23a, 701.24a); a search of the graveyard, the hand or both never
	// looks at the library.
	AlsoHand bool

	// TakeAll is "search … for ALL cards with the same name …" on an
	// AlsoGraveyardAndHand search (#4033: Eradicate, Extirpate, Quash,
	// Scour, Splinter, Sowing Salt). There is no count, so it implies
	// Unbounded. What it adds is the graveyard: a graveyard is a public
	// zone (CR 400.2), and CR 701.23b's fail to find covers only hidden
	// zones, so every graveyard match is found. Those matches are not
	// offered as candidates, because nothing about them is a choice:
	// they are taken with whatever the searcher picks from the hand and
	// the library, which are hidden, so the searcher may still leave any
	// of those (CR 701.23b). With no hidden match the search takes the
	// graveyard's matches without a prompt. Ignored without
	// AlsoGraveyardAndHand: "and/or graveyard" lets the searcher skip the
	// graveyard, so nothing in it is forced.
	TakeAll bool

	// MoreFinds marks a find that is not the last of ONE search whose cards
	// go to different places ("put one onto the battlefield tapped and the
	// other into your hand", Cultivate): the searcher is asked for each
	// place in turn, but "the player searches that library only once" (CR
	// 701.23h). It announces no EventSearchLibrary and must not set
	// Shuffle: ThenTail goes on with the next find, which carries
	// FoundBefore, and the last find announces and shuffles.
	MoreFinds bool

	// FoundBefore is how many cards the earlier finds of the same search
	// found: TailOutcome.Amount of the MoreFinds find before it. The
	// announcement counts them, and an Aven Mindcensor's "top four cards"
	// are still the four the search began with, so a later find looks at
	// that many fewer.
	FoundBefore int

	// FindNoMore ends a search whose earlier find ended it: nothing is
	// asked, and the search is announced and shuffled with what
	// FoundBefore says. "Up to two ..., put one onto the battlefield tapped
	// and the other into your hand" with none found the first time.
	FindNoMore bool

	// graveyardFinds is set by SearchLibraryThenForEffect, on the copy it
	// carries to the take, for a TakeAll search: the graveyard matches the
	// rules make the searcher find. executeSearchTakeLocked takes the ones
	// still there with the searcher's picks. Never set by a card.
	graveyardFinds []uuid.UUID

	// libraryUntouched is set by executeSearchTakeLocked, on the copy it
	// carries into the finish, when an and/or search did not search the
	// library: the searcher chose only the graveyard (or the hand)
	// (#4516, #4519). SearchLibraryThenForEffect sets it too, when the
	// searcher can't search the library (search_cant.go). Never set by a
	// card.
	libraryUntouched bool

	// exileFoundFor is set by executeSearchTakeLocked, on the copy it
	// carries into the finish, when Opposition Agent's "they exile each
	// card they find" applies (#3998, search_control.go): the player the
	// exiled cards are granted to. Never set by a card.
	exileFoundFor uuid.UUID

	// namesQuality is set by queueSearchChoiceLocked, on the copy the
	// prompt holds, when the search names a quality (statedQuality): the
	// prompt drops Pred, which nothing after the listing reads, and keeps
	// this one fact of it (#4253 slice 5, search_prompt_keyed.go). Never
	// set by a card.
	namesQuality bool
}

// statedQuality reports whether the search names something the card
// has to match — a card type, a name, a mana value, a land type, a
// "share a type" clause. CR 701.23b is about exactly these: a search
// for cards with a stated quality, as opposed to CR 701.23d's search
// "simply for a quantity of cards". The engine reads it off the spec:
// a nil Pred with no Rule is the unconditional search (Demonic
// Tutor, Gamble, Entomb, Intuition).
func (spec SearchLibrarySpec) statedQuality() bool {
	return spec.Pred != nil || !spec.Rule.IsZero() || spec.namesQuality
}

// searchesGraveyard reports whether the library owner's graveyard is
// searched beside the library: "and/or graveyard" (AlsoGraveyard), or
// "graveyard, hand, and library" (AlsoGraveyardAndHand).
func (spec SearchLibrarySpec) searchesGraveyard() bool {
	return spec.AlsoGraveyard || spec.AlsoGraveyardAndHand
}

// searchesHand reports whether the library owner's hand is searched beside
// the library: "hand and/or library" (AlsoHand), or "graveyard, hand, and
// library" (AlsoGraveyardAndHand).
func (spec SearchLibrarySpec) searchesHand() bool {
	return spec.AlsoHand || spec.AlsoGraveyardAndHand
}

// asksZones reports whether the searcher chooses which zones they search
// (#4519): "your library and/or graveyard" (AlsoGraveyard) and "your hand
// and/or library" (AlsoHand). "Graveyard, hand, and library" names all
// three, so it asks nothing.
func (spec SearchLibrarySpec) asksZones() bool {
	return !spec.AlsoGraveyardAndHand && !spec.searchesLibraryAndGraveyard() && !spec.searchesLibraryAndHand() &&
		(spec.AlsoGraveyard || spec.AlsoHand)
}

// searchesLibraryAndHand reports "search your hand and library" (BothZones
// with AlsoHand, S82 #6479): both zones named, none asked, the library
// always searched.
func (spec SearchLibrarySpec) searchesLibraryAndHand() bool {
	return spec.BothZones && spec.AlsoHand && !spec.AlsoGraveyard
}

// searchesLibraryAndGraveyard reports "search your library and graveyard"
// (BothZones, #6156): both zones named, none asked, the library always
// searched.
func (spec SearchLibrarySpec) searchesLibraryAndGraveyard() bool {
	return spec.BothZones && spec.AlsoGraveyard && !spec.AlsoHand
}

// otherZoneName is the zone an and/or search offers beside the library,
// "graveyard" or "hand" (SearchZoneGraveyard, SearchZoneHand), or both of
// them for "your graveyard, hand, and/or library" (SearchZoneGraveyardAndHand,
// #5408); "" when the search does not ask.
func (spec SearchLibrarySpec) otherZoneName() string {
	switch {
	case !spec.asksZones():
		return ""
	case spec.AlsoGraveyard && spec.AlsoHand:
		return SearchZoneGraveyardAndHand
	case spec.AlsoGraveyard:
		return SearchZoneGraveyard
	}
	return SearchZoneHand
}

// initialZones is where a freshly queued prompt for this search stands on
// the zone question: open for an and/or search, absent for every other.
func (spec SearchLibrarySpec) initialZones() searchZones {
	if spec.asksZones() {
		return searchZonesAsking
	}
	if spec.searchesLibraryAndGraveyard() || spec.searchesLibraryAndHand() {
		// #6156: both zones are named, so the library is searched, as if
		// it had been chosen.
		return searchZonesLibrary
	}
	return searchZonesUnasked
}

// floor is the fewest cards the searcher may take when `matches` cards
// are on offer (#3053). It is the one place the find / fail-to-find
// rule is decided; the prompt, the resolver and the enumerator all
// read it from the choice, not from their own opinion of the card.
func (spec SearchLibrarySpec) floor(matches int) int {
	return searchFloor(true, spec.statedQuality(), spec.Optional || spec.UpTo || spec.Unbounded,
		spec.Limit, matches)
}

// floorZones is floor for a search that also reads the graveyard
// (#3217): `lib` matches in the library, `gy` in the graveyard.
//
// "And/or" lets the searcher pick the zones, so a graveyard match does
// not take away the right to fail to find: a search with a stated
// quality has floor zero however many matches either zone holds (the
// rulings on Ajani's Aid and Finale of Devastation). An unconditional
// search has no stated quality to hide behind and must find
// min(limit, lib+gy), whichever zone they are in (CR 701.23d).
func (spec SearchLibrarySpec) floorZones(lib, gy int) int {
	return searchFloor(true, spec.statedQuality(), spec.Optional || spec.UpTo || spec.Unbounded,
		spec.Limit, lib+gy)
}

// searchFloor is CR 701.23b and 701.23d as a pure function, so the rule
// can be pinned (and the public-zone half exercised) without a game.
//
//   - hiddenZone: the zone searched is hidden (a library). A public
//     zone (a graveyard, the battlefield) has no fail to find: the
//     searcher can see everything, so they must find a valid card
//     when one is present. The engine's only search primitive reads a
//     library today, so every real caller passes true; the parameter
//     is the rule written down for the day a public-zone search lands.
//   - statedQuality: the search names a quality (CR 701.23b).
//   - mayFindFewer: the clause itself permits a short count — "up to
//     N", "any number", "you may search".
//
// A short count is always allowed when the clause says so. Beyond that,
// only a hidden-zone search for a stated quality may come up empty;
// everything else must find min(limit, matches).
func searchFloor(hiddenZone, statedQuality, mayFindFewer bool, limit, matches int) int {
	if mayFindFewer || (hiddenZone && statedQuality) {
		return 0
	}
	return min(limit, matches)
}

// libraryOwnerID is the seat whose library this search actually reads
// — LibraryOwner when it names one, Player otherwise. Every OTHER
// field on the spec (the chooser, the knower grant, the entering
// controller, the stamped Actor) already reads Player directly and is
// unaffected by this: a foreign-library search changes WHICH pile is
// scanned, shuffled and moved out of, not who is doing the searching.
func (spec SearchLibrarySpec) libraryOwnerID() uuid.UUID {
	if spec.LibraryOwner != uuid.Nil {
		return spec.LibraryOwner
	}
	return spec.Player
}

// SearchLibraryForEffect scans playerID's library for cards matching
// `pred`, moves up to `limit` of them to the given destination zone,
// reveals (via KnownBy) to all seated players when `reveal` is true,
// and shuffles the library when `shuffle` is true.
//
// dest is one of ZoneHand, ZoneBattlefield, ZoneLibrary (library-
// top is not distinguishable from library via ZoneKind; a future
// "top N" primitive can extend this). Used by Demonic Tutor
// (dest=Hand, limit=1, reveal=false, shuffle=true), Vampiric Tutor
// (dest=Library, limit=1, ...).
//
// The searcher picks which matches they take (S22) — see
// SearchLibraryThenForEffect. This wrapper has no continuation, so
// it suits only effects that do nothing after the search.
//
// Caller must hold g.mu.
func (g *Game) SearchLibraryForEffect(
	playerID uuid.UUID,
	pred func(Card) bool,
	dest ZoneKind,
	limit int,
	reveal bool,
	shuffle bool,
) error {
	return g.SearchLibraryForEffectWithOptions(playerID, pred, dest, limit, reveal, shuffle, false)
}

// SearchLibraryForEffectWithOptions is SearchLibraryForEffect with
// the forced-tap flag. Retained as a positional wrapper because a
// dozen catalog cards call it; new callers should build a
// SearchLibrarySpec instead.
//
// Caller must hold g.mu.
func (g *Game) SearchLibraryForEffectWithOptions(
	playerID uuid.UUID,
	pred func(Card) bool,
	dest ZoneKind,
	limit int,
	reveal bool,
	shuffle bool,
	tappedOnEntry bool,
) error {
	return g.SearchLibraryThenForEffect(SearchLibrarySpec{
		Player:        playerID,
		Pred:          pred,
		Dest:          dest,
		Limit:         limit,
		Reveal:        reveal,
		Shuffle:       shuffle,
		TappedOnEntry: tappedOnEntry,
	})
}

// SearchLibraryThenForEffect is the real entry point: it runs the
// search described by spec and then spec.ThenTail.
//
// The searcher chooses. Until S22 the engine took the first matches
// in library order, which made a fetchland's entire strategic content
// — which dual do I want? — a property of deck-list order, and made
// Myriad Landscape's "share a land type" whatever the bottom-most
// basic happened to be. That simplification is gone: when the library
// offers a real choice, the searcher gets a prompt.
//
// "A real choice" means: more matches than the effect may take, or a
// search the searcher is allowed to come up short on, or a set rule
// constraint the whole match set does not already satisfy. The second
// is every search for a card with a stated quality (CR 701.23b): the
// searcher may find nothing even when exactly one match is there, so a
// Rampant Growth into a library holding exactly one Forest asks, with
// "find nothing" beside the Forest (#3053; this used to take the Forest
// without asking). The engine takes the match unasked only where the
// rules force it — an unconditional search (CR 701.23d), or a public
// zone with a card present — and there is nothing to choose.
//
// Hidden information (CR 400.2): a library is a hidden zone, and the
// prompt does not change that for anybody but the searcher. The
// candidates are marked known to the SEARCHER ALONE, the per-viewer
// wire filter redacts them for every other seat, and the search
// prompt's option list is withheld from non-choosers entirely so the
// NUMBER of matches does not leak either. The searcher is always the
// library's owner, so nothing crosses the table.
//
// Caller must hold g.mu.
func (g *Game) SearchLibraryThenForEffect(spec SearchLibrarySpec) error {
	p := g.playerByIDLocked(spec.libraryOwnerID())
	if p == nil {
		return ErrPlayerNotFound
	}
	if !spec.Rule.IsZero() && !KnownSearchRule(spec.Rule.key) {
		return fmt.Errorf("%w: search rule %q", ErrUnknownEffectKey, spec.Rule.key)
	}
	// The searcher can't search this library (search_cant.go): a search of
	// nothing else does not happen, and an and/or search has only its
	// graveyard or hand half.
	barred := g.librarySearchBarredLocked(spec)
	if barred && !spec.searchesGraveyard() && !spec.searchesHand() {
		return g.skipBlockedSearchLocked(spec, p)
	}
	spec.libraryUntouched = barred
	// #4033: "all cards" has no count.
	takeAllInGraveyard := spec.TakeAll && spec.AlsoGraveyardAndHand
	if takeAllInGraveyard {
		spec.Unbounded = true
	}
	if spec.Limit <= 0 && !spec.Unbounded {
		spec.Limit = 1
	}
	if _, err := g.searchDestZoneLocked(p, spec.Dest); err != nil {
		return err
	}
	if spec.FindNoMore {
		return g.finishSearchLocked(spec, p, nil)
	}
	// Collect every match, not just the first `limit` — the whole
	// point of the chooser is that the searcher sees the full set.
	matches := make([]uuid.UUID, 0, len(p.Library.Cards))
	matched := make([]Card, 0, len(p.Library.Cards))
	// #6090: an opponent's Aven Mindcensor narrows the look to the top
	// cards of the library (search_top_n.go).
	libraryCards := g.searchableLibraryCardsAfter(spec.Player, p.Library.Cards, spec.FoundBefore)
	if barred {
		libraryCards = nil // only the graveyard or hand half of an and/or search remains
	}
	ownLibrary := spec.libraryOwnerID() == spec.Player
	for _, c := range libraryCards {
		// S11-14: "As you search your library for one or more cards,
		// you may choose Omnipresent Impostor as one of those cards."
		if spec.Pred == nil || spec.Pred(c) || (ownLibrary && searchAdmitsSelf(c)) {
			matches = append(matches, c.InstanceID)
			matched = append(matched, c)
		}
	}
	// #3217: "and/or graveyard". The graveyard's matches follow the
	// library's in one candidate list, and the prompt marks which are
	// which (PendingChoice.SearchGraveyardCards).
	var gyMatches []uuid.UUID
	if spec.searchesGraveyard() {
		for _, c := range p.Graveyard.Cards {
			if spec.Pred == nil || spec.Pred(c) {
				if takeAllInGraveyard {
					// #4033: found, not chosen (a public zone has no
					// fail to find), so not a candidate either.
					spec.graveyardFinds = append(spec.graveyardFinds, c.InstanceID)
					continue
				}
				gyMatches = append(gyMatches, c.InstanceID)
				matched = append(matched, c)
			}
		}
	}
	// #3988: "graveyard, hand, and library". The hand's matches follow
	// the graveyard's (PendingChoice.SearchHandCards), and the searcher
	// looks at the whole hand as they search it.
	var handMatches []uuid.UUID
	if spec.searchesHand() {
		for i := range p.Hand.Cards {
			c := p.Hand.Cards[i]
			p.Hand.Cards[i].AddKnower(spec.Player)
			if spec.Pred == nil || spec.Pred(c) {
				handMatches = append(handMatches, c.InstanceID)
				matched = append(matched, c)
			}
		}
	}
	libMatches := len(matches)
	matches = append(matches, gyMatches...)
	matches = append(matches, handMatches...)
	if len(matches) == 0 {
		if len(spec.graveyardFinds) > 0 {
			// #4033: nothing to choose, but the graveyard's matches
			// are found all the same.
			return g.executeSearchTakeLocked(spec, p, nil, searchZonesUnasked)
		}
		// Nothing matches (#4140). It is still asked: the searcher
		// answers a prompt with no candidates, "find nothing" (a search
		// that came up empty: the event fires and the library is
		// shuffled, because the card said "then shuffle"
		// unconditionally) or, for a "you may search", "don't search".
		// Resolving it silently would make a library with a match look
		// different from one without to every other seat (a prompt
		// appeared or it did not), and would give an optional search no
		// way to be declined.
		g.queueSearchChoiceLocked(spec, p, matches, gyMatches, handMatches)
		return nil
	}
	if spec.Unbounded {
		// "Any number" is a ceiling, never a target (CR 701.23a): the
		// searcher may take zero up to every match, so the count is
		// always a real choice and Limit becomes the size of the
		// whole match set rather than a forced take-all.
		spec.Limit = len(matches)
	}
	if !spec.asksZones() && spec.floorZones(libMatches, len(gyMatches)+len(handMatches)) == len(matches) &&
		len(matches) <= spec.Limit && spec.setAllows(matched) &&
		// #6216: a library holding a card its owner may cast while
		// searching it is always asked, so the search is open for the
		// cast (search_cast.go).
		!(spec.libraryOwnerID() == spec.Player && g.libraryHoldsSearchCastLocked(spec.Player, p)) {
		// No decision to make — the rules force the searcher to take
		// every match (CR 701.23d: an unconditional "a card" against a
		// library of exactly that many). A search for a stated quality
		// never lands here, however few matches there are: it may
		// always find nothing (CR 701.23b, #3053), so it always asks. An
		// and/or search never lands here either (#4519): which zones it
		// searches is a decision, and the library's shuffle follows it.
		// Take them all. The take finishes the
		// search itself (#478): a battlefield destination is an entry
		// and an entry can pause, so "then shuffle" is the last link of
		// a chain rather than the line after the loop.
		return g.executeSearchTakeLocked(spec, p, matches, searchZonesUnasked)
	}
	g.queueSearchChoiceLocked(spec, p, matches, gyMatches, handMatches)
	return nil
}

// BarLibrarySearchesThisTurnForEffect is "players can't search libraries this
// turn": from now until the turn ends no library can be searched.
//
// Caller must hold g.mu.
func (g *Game) BarLibrarySearchesThisTurnForEffect() {
	g.TurnTally.LibrarySearchesBarred = true
}

// searchDestZoneLocked resolves a search's destination ZoneKind to
// the concrete zone. Caller must hold g.mu.
func (g *Game) searchDestZoneLocked(p *Player, dest ZoneKind) (*Zone, error) {
	switch dest {
	case ZoneHand:
		return p.Hand, nil
	case ZoneBattlefield:
		return g.Battlefield, nil
	case ZoneLibrary:
		return p.Library, nil
	case ZoneGraveyard:
		// Entomb, Buried Alive, Gamble's discard half — "search your
		// library for a card, put that card into your GRAVEYARD".
		// The generic MoveCard branch below handles it unchanged;
		// only this lookup was missing, which made those cards fail
		// with ErrZoneNotFound and silently find nothing. Added with
		// the roadmap's batch 02 (#295).
		return p.Graveyard, nil
	case ZoneExile:
		// #1230: "search your library for any number of … cards, exile
		// them, then shuffle" (Ugin, Eye of the Storms). Exile is a
		// single shared zone, not per-player, so p is unread here —
		// unlike the three cases above it carries no ownership
		// question at all. The generic MoveCard branch below (through
		// searchRoute / routeCardToZoneLocked, which already resolves
		// ZoneExile) handles the move unchanged.
		return g.Exile, nil
	}
	return nil, ErrZoneNotFound
}

// queueSearchChoiceLocked opens the search prompt. The candidates
// are marked known to the searcher only: they are looking through
// their own library, which is exactly the knowledge the rules grant
// them and no more. `Reveal` is deliberately NOT applied here —
// "reveal those cards" on Cultivate names the cards you take, not
// every basic you flipped past on the way, and revealing the whole
// match set would hand the table a census of the library.
//
// Caller must hold g.mu.
func (g *Game) queueSearchChoiceLocked(spec SearchLibrarySpec, p *Player, matches, gyMatches, handMatches []uuid.UUID) {
	// #4134: a "you may search" is asked BEFORE the search begins, for
	// every optional search. Looking through the library IS searching
	// (CR 701.23a), so showing the candidates beside a "don't search"
	// button would be a free look at hidden information that never
	// shuffles. The prompt therefore opens "undecided": no candidates
	// shown, no knowledge granted, no control recorded, and the only
	// answers are "search" (BeginSearchLibrary, which reveals the list
	// and from then on has no decline) and "don't" (DeclineSearchLibrary).
	// It is also why an Opposition Agent has no say in the question: the
	// Agent's controller takes over only once the search has begun
	// (CR 723.2, "while they're searching").
	undecided := spec.Optional
	// #4519: an and/or search asks which zones it searches before it
	// shows anything, for the same reason: the library's candidates are
	// seen, and the library is shuffled, only if it is searched.
	// ChooseSearchZones grants the knowledge and the control then.
	frame := newSearchResumeFrame(spec, undecided)
	if spec.libraryUntouched && spec.asksZones() {
		// The library can't be searched, so there is no question: they
		// search the other zone.
		frame.zones = searchZonesOther
	}
	looks := !undecided && frame.zones != searchZonesAsking && !spec.libraryUntouched
	if looks {
		g.markSearchCandidatesKnownLocked(spec.Player, p, matches)
	}
	reason := spec.Reason
	if reason == "" {
		reason = "Search your library"
	}
	id := g.QueueChoiceForEffect(PendingChoice{
		Kind:        PendingChoiceSearchLibrary,
		Chooser:     spec.Player,
		FromPlayer:  spec.Player,
		Count:       spec.Limit,
		Source:      spec.Source,
		Reason:      reason,
		SearchCards: append([]uuid.UUID(nil), matches...),
		SearchMax:   spec.Limit,
		SearchMin:   spec.floorZones(len(matches)-len(gyMatches)-len(handMatches), len(gyMatches)+len(handMatches)),
		// #3217: the graveyard half. Public, so it is never marked
		// known the way the library's candidates are.
		SearchGraveyardCards: append([]uuid.UUID(nil), gyMatches...),
		// #3988: the hand half of "graveyard, hand, and library". The
		// searcher already looks at the whole hand
		// (SearchLibraryThenForEffect marks it).
		SearchHandCards: append([]uuid.UUID(nil), handMatches...),
		// S9-13: reverse miracle reads the bottom card as the search began.
		SearchLibraryBottom: searchLibraryBottomLocked(spec, p),
		// S10-17: what a card shuffled in mid-search may be.
		SearchAdmitsShuffled: g.searchAdmitsShuffledLocked(spec, p),
		// #4253 slice 5: the prompt holds the spec without its predicate,
		// which listed the candidates above and is not read again.
		// #4361 S4: as data, the same frame a restore point rebuilds.
		searchResume: frame,
	})
	// S9-09: a timed search ("you have ten seconds to search") bounds
	// the prompt with a timer on the table clock.
	if spec.TimeLimit > 0 && id != uuid.Nil {
		g.startPromptTimerLocked(spec.Player, spec.Source, id, spec.TimeLimit)
	}
	// #3998: "You control your opponents while they're searching their
	// libraries" — for as long as this prompt is open. Only a search of
	// the searcher's own library is "searching their library". An
	// undecided prompt has not begun a search, so it records no control
	// (BeginSearchLibrary does, once the searcher says yes).
	if looks && spec.libraryOwnerID() == spec.Player {
		g.beginSearchControlsLocked(spec.Player, id)
	}
}

// markSearchCandidatesKnownLocked makes `searcher` a knower of the
// library cards a search prompt offers: they are looking through the
// library, which is exactly the knowledge the rules grant them.
// Caller must hold g.mu.
func (g *Game) markSearchCandidatesKnownLocked(searcher uuid.UUID, p *Player, matches []uuid.UUID) {
	known := make(map[uuid.UUID]bool, len(matches))
	for _, id := range matches {
		known[id] = true
	}
	// #6216: and the cards of their own library they may cast while
	// searching it (Panglacial Wurm), which the prompt offers too.
	if p.ID == searcher {
		for _, c := range g.searchableLibraryCards(searcher, p.Library.Cards) {
			if castsWhileSearchingLibrary(c) {
				known[c.InstanceID] = true
			}
		}
	}
	for i := range p.Library.Cards {
		if known[p.Library.Cards[i].InstanceID] {
			p.Library.Cards[i].AddKnower(searcher)
		}
	}
}

// executeSearchTakeLocked moves the chosen cards out of the library
// and finishes the search with the ones that actually got there.
// Shared by the no-decision path and by ResolveSearchLibrary, so a
// fetched permanent enters identically either way.
//
// It does not return the found list, because it cannot: both the
// battlefield branch (#478) and the hand / graveyard branch (#931) can
// PAUSE on a player prompt, so the search finishes from a
// continuation. finishSearchLocked is the single place it ends.
//
// Caller must hold g.mu.
//
// zones is what the searcher said about the zones they searched (#4519):
// the library or only the other zone of an and/or search, which decides the
// shuffle and the search event whatever is taken; searchZonesUnasked for a
// search that did not ask.
func (g *Game) executeSearchTakeLocked(spec SearchLibrarySpec, p *Player, ids []uuid.UUID, zones searchZones) error {
	// The searcher could not search the library, though the search names it.
	// The bar this turn is read again for a prompt saved before the spec
	// said so (#6156).
	barred := spec.libraryUntouched || (spec.searchesLibraryAndGraveyard() && g.TurnTally.LibrarySearchesBarred)
	// #4033: "all cards" — the graveyard's matches are found with the
	// searcher's picks, in one take. One that left the graveyard while
	// the prompt was open is not there to find.
	if len(spec.graveyardFinds) > 0 {
		taken := make([]uuid.UUID, 0, len(spec.graveyardFinds))
		for _, id := range spec.graveyardFinds {
			if p.Graveyard.Contains(id) {
				taken = append(taken, id)
			}
		}
		ids = append(taken, ids...)
		spec.graveyardFinds = nil
	}
	// #5406: "put it into your hand ... put that card onto the battlefield
	// instead" — decided as the card is found, before Opposition Agent's
	// replacement below, which still applies to either destination.
	if spec.OntoBattlefieldIfSubtype != "" && spec.Dest == ZoneHand && spec.Limit == 1 && len(ids) == 1 {
		if c, ok := g.LookupCardForEffect(ids[0]); ok && c.HasSubtype(spec.OntoBattlefieldIfSubtype) {
			spec.Dest = ZoneBattlefield
		}
	}
	// #3998: "While an opponent is searching their library, they exile
	// each card they find" (Opposition Agent). A replacement of the
	// destination, whatever it was (hand, battlefield, top of the
	// library, graveyard): the cards go to exile face up through the
	// same exit route, and finishSearchLocked grants them to the
	// Agent's controller. Decided here, as the cards are found, not when
	// the prompt opened.
	// #4519: not when the searcher chose only the graveyard (or hand) of
	// an and/or search: they never searched their library.
	if spec.exileFoundFor == uuid.Nil && spec.libraryOwnerID() == spec.Player && len(ids) > 0 &&
		zones != searchZonesOther && !barred {
		if holder := g.searchExileHolderLocked(spec.Player); holder != uuid.Nil {
			spec.exileFoundFor = holder
			spec.Dest = ZoneExile
			spec.FaceDown = FaceDownNone
		}
	}
	// #3217, #4516, #4519: an and/or search lets the searcher look in the
	// other zone alone, and the searcher said so before anything was
	// shown (ChooseSearchZones): the library is then not searched, so
	// there is no shuffle and no EventSearchLibrary (finishSearchLocked)
	// whatever was taken. Having chosen the library, it is searched
	// whatever was taken, a take of nothing included.
	switch zones {
	case searchZonesOther:
		spec.libraryUntouched = true
	case searchZonesLibrary:
		spec.libraryUntouched = false
	default:
		// A prompt that never asked (searchZonesUnasked): a plain library
		// search, or an and/or prompt written before the question
		// existed (#4519), which keeps the reading #4516 gave it: a take
		// wholly out of the graveyard, or nothing, is a graveyard-only
		// search, and a take wholly out of the hand is a hand-only one.
		// Any library card taken is a library search.
		fromGraveyard := spec.AlsoGraveyard && !spec.AlsoGraveyardAndHand && !spec.searchesLibraryAndGraveyard()
		spec.libraryUntouched = fromGraveyard || (spec.AlsoHand && len(ids) > 0)
		for _, id := range ids {
			if !(fromGraveyard && p.Graveyard.Contains(id)) && !(spec.AlsoHand && p.Hand.Contains(id)) {
				spec.libraryUntouched = false
				break
			}
		}
	}
	if barred {
		spec.libraryUntouched = true
	}
	destZone, err := g.searchDestZoneLocked(p, spec.Dest)
	if err != nil || destZone == p.Library {
		// ZoneLibrary means the card does not leave the library.
		// With ToTop set it will be moved to the top AFTER the
		// shuffle, in finishSearchLocked — so the IDs are carried
		// through as found, and nothing is moved here. Without it the
		// clause is "leave it where it is" and only the reveal applies.
		if err != nil {
			return g.finishSearchLocked(spec, p, nil)
		}
		if spec.Reveal {
			g.revealLibraryCardsLocked(spec, p, ids)
		}
		if spec.ToTop || spec.HoldFound {
			// #6156: HoldFound leaves the found cards where they were
			// and names them to the rest of the effect.
			return g.finishSearchLocked(spec, p, ids)
		}
		return g.finishSearchLocked(spec, p, nil)
	}
	// S22: the reveal happens ONCE, before anything moves, and names
	// every card the search took. Cultivate's "reveal those cards" is
	// one announcement about two lands rather than two announcements
	// about one each, and revealing before the move is what the card
	// prints — the table sees the cards where they were found.
	if spec.Reveal {
		g.revealLibraryCardsLocked(spec, p, ids)
	}
	if destZone.Kind == ZoneBattlefield {
		// #478: a battlefield destination is an ENTRY, and an entry can
		// pause. The takes are therefore SEQUENCED through the entry's
		// continuation rather than looped — each card's entry starts the
		// next one and the last one finishes the search — so a Skyshroud
		// Claim whose first Forest stops for a prompt does not fetch the
		// second one over the top of the open question. The same idiom
		// the discard batch and the exit sweeps use, and the same reason:
		// the found list is carried forward BY VALUE, which is what makes
		// an undo across the prompt replay identically.
		return g.searchEnterEachThenFinishLocked(spec, ids, nil)
	}
	// #931: a hand or graveyard destination is an EXIT, and every exit
	// in the engine goes through the one primitive. This used to be a
	// raw MoveCard loop, which is exactly the shape zone_route.go was
	// written to delete: no CR 614 window, so "if a card would be put
	// into a graveyard from anywhere, exile it instead" (Rest in Peace,
	// Leyline of the Void) could not see an Entomb, and no CR 903.9
	// offer for a tutored commander.
	//
	// It is the shared batch body (routeAllRunLocked, keyed since #4361 S11c), not a loop,
	// because a leg can now PAUSE: the takes are sequenced, each from
	// the previous one's continuation, and the search finishes — the
	// EventSearchLibrary, the shuffle, spec.Then — only once they have
	// all settled. The same sequencing the battlefield branch above got
	// in #478, for the same reason.
	//
	// `found` is what the batch reports: the cards that ARRIVED where
	// the search asked (CR 400.7, landedInZoneLocked). A card an
	// "exile it instead" replacement took, and a commander that took
	// CR 903.9's offer, are not in it — the same reading the
	// battlefield branch has used since #478, where a fetched permanent
	// whose entry was replaced away is not "found" either.
	route := searchRoute(spec.Player, spec.Dest, spec.FaceDown)
	if spec.Dest == ZoneExile && spec.LinkTo.ID != uuid.Nil {
		route.ExiledWith = spec.LinkTo
		if spec.FaceDown == FaceDownHidden {
			route.HiddenBy = spec.LinkTo
		}
	}
	// #4361 S11c: the rest of the search is data riding the batch
	// (routeBatchRun.Search), so a take paused on a CR 616 prompt is a
	// restore point. finishRouteBatchKeyedLocked finishes it.
	data := searchTailSpecOf(spec)
	return g.routeAllRunLocked(route, ids, &routeBatchRun{Search: &data})
}

// searchEnterEachThenFinishLocked puts the head of `ids` onto the
// battlefield and continues with the tail from that entry's
// continuation. The empty list is the base case: the search is finished
// (EventSearchLibrary, the shuffle, spec.Then) with the cards that
// actually entered.
//
// The player is re-looked-up from the live *Game on every step rather
// than captured, on the undo-safety contract every continuation in the
// engine follows.
//
// Caller must hold g.mu.
func (g *Game) searchEnterEachThenFinishLocked(spec SearchLibrarySpec, ids, found []uuid.UUID) error {
	p := g.playerByIDLocked(spec.libraryOwnerID())
	if p == nil {
		return ErrPlayerNotFound
	}
	// A card that is no longer in the library (or, for an "and/or
	// graveyard" search, the graveyard) is skipped rather than fetched:
	// it left while an earlier card's entry prompt was open.
	for len(ids) > 0 && !p.Library.Contains(ids[0]) && !(spec.searchesGraveyard() && p.Graveyard.Contains(ids[0])) && !(spec.searchesHand() && p.Hand.Contains(ids[0])) {
		ids = ids[1:]
	}
	if len(ids) == 0 {
		return g.finishSearchLocked(spec, p, found)
	}
	head, rest := ids[0], ids[1:]
	headSpec := spec
	if spec.FirstEntersUnderControlOf != uuid.Nil {
		// The first take enters under the named player's control; the
		// rest of the search goes on as the searcher's.
		headSpec.Player = spec.FirstEntersUnderControlOf
		headSpec.LibraryOwner = p.ID
		headSpec.FirstEntersUnderControlOf = uuid.Nil
		spec.FirstEntersUnderControlOf = uuid.Nil
	}
	// #4253 slice 3: the rest of the search is data, so the entry's
	// prompt (a fetched shockland's "pay 2 life?") is a restore point.
	// The step is runSearchEntryStepLocked. Since #4361 S4 a search has
	// no closure continuation, so this is the only form.
	return g.searchEnterBattlefieldLocked(headSpec, p, head, &entryTail{search: &searchEntryRun{
		Spec: searchTailSpecOf(spec), Rest: copyUUIDs(rest), Found: copyUUIDs(found),
	}})
}

// searchEnterBattlefieldLocked puts one fetched card onto the
// battlefield through the CR 614 entry pipeline (#263).
//
// Before this, the search path pushed the card straight onto the
// battlefield and emitted EventZoneMove / EventETB without ever
// calling applyReplacementsLocked — so a fetched Darkslick Shores
// ignored its own "enters tapped unless" clause, every conditional
// dual cycle came in strictly better than printed, and a creature an
// opponent fetched walked past Authority of the Consuls. The ad-hoc
// TappedOnEntry flag hid it for the always-tapped cases and could not
// express a conditional one.
//
// The pipeline is consulted BEFORE the card leaves the library, for
// the same reason the exile-return path does it: a paused entry moves
// nothing, and pausing with the card already lifted out of its zone
// would strand it.
//
// #478: the entry is RESUMABLE, so a fetched permanent gets its entry
// prompt. A fetchland cracking for a shockland asks "pay 2 life so it
// enters untapped?" exactly as the play path does, and two entry
// replacements on one fetched land (Kismet plus Thalia, Heretic
// Cathar) queue the CR 616 ordering prompt and then finish the fetch
// when it is answered.
//
// That used to be a declared simplification, and the argument against
// closing it was that executeEntryToBattlefieldLocked could finish the
// MOVE but knew nothing about the search that started it — the library
// would never be shuffled, EventSearchLibrary would never fire, and the
// Then continuation (Fabled Passage's "untap that land", Gamble's
// random discard) would never run. All three of those now ride across
// the pause on ev.entryTail, so the resume finishes the search rather
// than only the move; see entry_tail.go. With two applicable
// replacements the OLD behaviour was not a graceful degradation at all:
// the prompt was still queued, the player still answered it, and the
// card was still in the library afterwards.
//
// `tail` carries the rest of the search: handed the entering
// permanent's ID, or uuid.Nil when nothing entered — cancelled,
// redirected, or its prompt taken away. It runs from every terminal
// outcome, which is what lets the search sequence its remaining takes
// through it. It is a closure or, since #4253 slice 3, data
// (entryTail.search).
//
// Caller must hold g.mu.
func (g *Game) searchEnterBattlefieldLocked(spec SearchLibrarySpec, p *Player, id uuid.UUID, tail *entryTail) error {
	// The controller has to be stamped before the pipeline runs:
	// Authority of the Consuls asks whose permanent is entering, and
	// a self-replacement's condition ("unless you control two or
	// fewer other lands") counts the lands of whoever that is.
	from, zone := ZoneLibrary, p.Library
	if spec.searchesGraveyard() && p.Graveyard.Contains(id) {
		// #3217: the card came out of the graveyard, and the entry
		// window must say so (moveRedirectedEntryLocked compares the
		// event's OldZone to where the card actually is).
		from, zone = ZoneGraveyard, p.Graveyard
	}
	if spec.searchesHand() && p.Hand.Contains(id) {
		// #3988: out of the hand, likewise.
		from, zone = ZoneHand, p.Hand
	}
	for i := range zone.Cards {
		if zone.Cards[i].InstanceID == id {
			zone.Cards[i].Controller = spec.Player
			break
		}
	}
	_, err := g.enterBattlefieldThroughPipelineLocked(&ReplacementEvent{
		Kind:    RepEventMove,
		Actor:   spec.Player,
		CardID:  id,
		OldZone: from,
		NewZone: ZoneBattlefield,
		// The fetching effect's own "put it onto the battlefield
		// TAPPED" clause is seeded onto the event rather than OR-ed
		// in after the pipeline. Same result for the inline path, and
		// it is the difference between right and wrong for the resume
		// path: a resume reads ev.EntersTapped and has no idea what
		// spell sent the card, so a Cultivate-fetched land that
		// paused for a prompt would otherwise come back untapped.
		EntersTapped:   spec.TappedOnEntry,
		entryResumable: true,
		entryTail:      tail,
		// #1997: the searcher puts what they find, and it enters under
		// them (Path to Exile's "its controller may search … put that
		// card onto the battlefield").
		putByEntering: true,
		// Copied: the event owns its map (replacements add to it), and
		// the spec is shared with a pending prompt.
		EntersWithCounters: copyCounterMap(spec.EntersWithCounters),
		// #3158: "put that card onto the battlefield attached to …".
		auraHost:      spec.EntersAttachedTo,
		auraHostFixed: spec.EntersAttachedTo.Kind != "",
	})
	return err
}

// revealLibraryCardsLocked reveals the named library cards to the
// whole table — the CR 701.20 sense of "reveal" that a tutor prints
// between "search your library for a card" and "put it into your
// hand".
//
// S22: this used to be a KnownBy loop and nothing else, which made
// every tutor's reveal silent. An opponent could read the fetched
// card once it reached a hand but had no way to tell WHEN, or to
// tell a tutored card apart from a drawn one; and for a to-top tutor
// (Enlightened Tutor) the card never reached a visible zone at all,
// so the loudest downside those cards print never happened. It now
// goes through the shared reveal primitive, which does the same
// KnownBy marking and additionally announces it on the wire.
//
// Only the cards actually TAKEN are named. The matches the searcher
// merely flipped past stay private — see queueSearchChoiceLocked for
// why that distinction is load-bearing.
//
// Caller must hold g.mu.
func (g *Game) revealLibraryCardsLocked(spec SearchLibrarySpec, p *Player, ids []uuid.UUID) {
	if len(ids) == 0 {
		return
	}
	inLibrary := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		if p.Library.Contains(id) {
			inLibrary = append(inLibrary, id)
		}
	}
	reason := spec.Reason
	if reason == "" {
		reason = "revealed from library"
	}
	g.RevealForEffect(RevealSpec{
		Player: spec.Player,
		Source: spec.Source,
		Reason: reason,
		Cards:  inLibrary,
		To:     spec.Dest,
	})
}

// finishSearchLocked emits EventSearchLibrary, shuffles if the card
// said to, and runs the continuation. Caller must hold g.mu.
func (g *Game) finishSearchLocked(spec SearchLibrarySpec, p *Player, found []uuid.UUID) error {
	// #3998: the cards Opposition Agent's static exiled are its
	// controller's to play, and are not where the effect put them, so
	// the effect's own continuation finds none of them (the reading
	// every "exile it instead" gets).
	thenFound := found
	foundInAll := spec.FoundBefore + len(found)
	if spec.exileFoundFor != uuid.Nil {
		g.grantImpulseExilePermissionLocked(SearchExilePermission(), spec.exileFoundFor, found)
		thenFound = nil
	}
	if spec.libraryUntouched {
		// #3217: the whole take came out of the graveyard, so the
		// library was not searched: no EventSearchLibrary (an
		// Archivist of Oghma must not fire), no shuffle. The
		// instruction after the search still happens, and so does the
		// shuffle of a search that names the library and was kept out of
		// it: only an and/or search says "if you search your library".
		if spec.Shuffle && !spec.asksZones() {
			g.shuffleLibraryLocked(p, ShuffleByEffect)
		}
		return g.runSearchThenLocked(spec, thenFound)
	}
	if spec.MoreFinds {
		// CR 701.23h: the same search goes on in ThenTail.
		return g.runKeyedTailLocked(spec.ThenTail, thenFound, foundInAll)
	}
	label := ""
	if spec.Shuffle {
		label = SearchShuffledLabel
	}
	g.EmitEvent(Event{
		Kind:  EventSearchLibrary,
		Label: label,
		Actor: spec.Player,
		// #1335: `p` is always the library owner (SearchLibraryThenForEffect
		// resolves it via libraryOwnerID before calling here), which
		// differs from the searcher (spec.Player) for Bribery-style
		// search of another player's library. Without this, "an
		// opponent searches THEIR library" (Archivist of Oghma) could
		// not be told apart from "an opponent searches YOUR library".
		Target: p.ID,
		Amount: foundInAll,
	})
	if spec.Shuffle {
		// The shuffle is what un-knows the library again: whatever
		// the searcher saw while looking, they no longer know where
		// any of it is. #6215: and it is announced.
		g.shuffleLibraryLocked(p, ShuffleByEffect)
	}
	// "... then shuffle and put that card on top." AFTER the shuffle,
	// which is the whole clause — the tutored card is a known
	// quantity sitting on an unknown library. Doing it before would
	// shuffle the card straight back into the deck.
	//
	// Knowledge has to be re-granted here because the shuffle just
	// wiped the whole zone, and the tutored card is the one card in
	// it nobody has forgotten: the searcher chose it and watched it
	// go on top. If the card also said "reveal", the whole table
	// watched — Enlightened Tutor tells everyone what your next draw
	// is, and that is a real cost of the card.
	if spec.ToTop && spec.Dest == ZoneLibrary {
		for i := len(found) - 1; i >= 0; i-- {
			c, err := p.Library.Remove(found[i])
			if err != nil {
				continue
			}
			c.AddKnower(spec.Player)
			if spec.Reveal {
				for _, seat := range g.Seats {
					c.AddKnower(seat.ID)
				}
			}
			p.Library.InsertFromTop(c, spec.Depth)
		}
	}
	return g.runSearchThenLocked(spec, thenFound)
}

// runSearchThenLocked runs a search's continuation, the keyed tail.
//
// Caller must hold g.mu.
func (g *Game) runSearchThenLocked(spec SearchLibrarySpec, found []uuid.UUID) error {
	return g.runKeyedTailLocked(spec.ThenTail, found, 0)
}

// CreateTokenForEffect creates n tokens under `controller`'s control
// from `template` (CR 701.7b). The common shape, and the one nearly
// every catalog card wants: no entry clause, nothing to do
// afterwards.
//
// Since #762 it is one call on the shared creation path — the CR
// 701.7b replacement window, then an ordinary battlefield entry per
// token. See token_create.go.
//
// Caller must hold g.mu.
func (g *Game) CreateTokenForEffect(controller uuid.UUID, template Card, n int) error {
	_, err := g.CreateTokensForEffect(controller, template, n, TokenEntryOptions{})
	return err
}

// TokenEntryOptions are the creation-time modifiers a card can apply
// to the token it makes, on top of the token's printed template.
// Every field is the zero value for an ordinary "create a 1/1 Goblin"
// — CreateTokenForEffect passes an empty struct.
//
// These are properties of the CREATION, not of the token: two cards
// can make the same printed Powerstone and only one of them says
// "tapped". Keeping them here rather than baking them into the
// template in tokens.go is what stops the catalog growing a second
// near-identical constructor per variant.
type TokenEntryOptions struct {
	// Tapped enters the tokens tapped — "create a TAPPED Powerstone
	// token" (Stern Lesson), "create a 1/1 Goblin tapped and
	// attacking" minus the attacking half, which the creation's own
	// Attacking field carries.
	//
	// Since #762 it is SEEDED onto the entry event rather than
	// stamped and forgotten, the way ZoneEntryOptions.Tapped is: the
	// creation's clause and whatever an enters-tapped replacement
	// (Urabrask, Kismet, Thalia) adds on top settle in one field, and
	// no reader downstream can lose one of the two.
	Tapped bool

	// Counters are the counters each token enters with, keyed by
	// counter name. Applied before EventETB fires, so an ETB watcher
	// and the P/T recompute both see the finished object.
	//
	// They ride the entry event as EntersWithCounters (#762), which
	// is what puts them through the CR 614 counter pipeline: a
	// Doubling Season doubles them, Renata and Arwen add to them, and
	// All Will Be One sees them placed.
	Counters map[string]int

	// Keywords are granted on top of the template's printed ones —
	// the "…with haste" half of a card that pumps the token it makes.
	// Additive: the template's own keywords are kept.
	Keywords []string

	// AttachedTo is the host a created Aura token enters attached to,
	// when the creating effect names one — a copy of an Aura spell
	// becomes a token attached to the copy's target (CR 707.10, #3158).
	// Seeded onto the token's entry event, so it is not asked CR
	// 303.4f's question, and an illegal host means the token isn't
	// created (CR 303.4i). The zero value is every other creation,
	// whose Aura token chooses its host as it enters (aura_host.go).
	AttachedTo TargetRef
}

// CreateTokensForEffect is CreateTokenForEffect with entry options,
// returning the instance IDs of the tokens it made in creation order.
// The IDs are what a card needs when the token is not the end of the
// sentence — "create a token, then sacrifice it", "…then put a
// counter on it".
//
// THE RETURNED SLICE IS EMPTY WHEN THE CREATION PAUSED. Since #762 a
// creation goes through the CR 701.7b replacement window, and a
// window with two DIFFERENT applicable effects in it (a Doubling
// Season and an Academy Manufactor) queues a CR 616 ordering prompt;
// the tokens are made when it is answered, an action later, and there
// is nothing to return here. A caller whose sentence continues past
// the tokens must hand that continuation to
// CreateTokensKeyedForEffect rather than read this slice on the next
// line — the same contract MillToZoneKeyedForEffect and
// discardCardsLocked carry.
//
// Caller must hold g.mu.
func (g *Game) CreateTokensForEffect(controller uuid.UUID, template Card, n int, opts TokenEntryOptions) ([]uuid.UUID, error) {
	// #4253 slice 3: the result is written as the creation finishes
	// rather than handed to a closure over a local, so a creation paused
	// on a question holds no closure and is a restore point.
	var made []uuid.UUID
	err := g.createTokensWithTailLocked(TokenCreation{
		Controller: controller,
		Groups:     []TokenGroup{{Template: template, Count: n, Entry: opts}},
	}, &tokenTail{report: &made})
	return made, err
}

// CreateTokensAttackingForEffect is CreateTokenForEffect for "create
// N tokens … that are attacking" (Parhelion II, Hanweir Garrison):
// the tokens are put onto the battlefield already attacking
// `defender`.
//
// CR 506.3c is why the attacking-ness is part of the CREATION rather
// than something done to the tokens afterwards: a permanent PUT onto
// the battlefield attacking was never DECLARED as an attacker, so it
// fires no "whenever ~ attacks" trigger and nothing that watches
// attack declarations sees it. Setting AttackingTarget as the token
// is minted and emitting no EventAttack is exactly that rule, and
// routing through DeclareAttacker — which emits the event, checks
// summoning sickness and taps — would be wrong on all four counts.
//
// A zero `defender`, or a defender that is not a seated player,
// creates the tokens untapped and not attacking rather than erroring:
// the ability that called this has already resolved, and the tokens
// are the part of it that can still be delivered.
//
// Caller must hold g.mu.
func (g *Game) CreateTokensAttackingForEffect(controller uuid.UUID, template Card, n int, defender uuid.UUID) error {
	return g.CreateTokensKeyedForEffect(TokenCreation{
		Controller: controller,
		Groups:     []TokenGroup{{Template: template, Count: n}},
		Attacking:  defender,
	}, KeyedTail{})
}

// CreateTokensBlockingForEffect creates n copies of template under
// controller's control, each BLOCKING the attacking creature `attacker`
// (CR 506.3d): Brimaz's "create a 1/1 white Cat Soldier creature token
// with vigilance that's blocking that creature". The tokens were never
// declared as blockers, so nothing that watches block declarations sees
// them; see stampEntryBlockerLocked for the rest of the rule.
//
// Caller must hold g.mu.
func (g *Game) CreateTokensBlockingForEffect(controller uuid.UUID, template Card, n int, attacker uuid.UUID) error {
	return g.CreateTokensKeyedForEffect(TokenCreation{
		Controller: controller,
		Groups:     []TokenGroup{{Template: template, Count: n, Blocking: attacker}},
	}, KeyedTail{})
}

// ScryForEffect performs a scry N (CR 701.22): the player looks at the
// top N cards of their library and then decides which go to the bottom
// and in what order the rest go back on top.
//
// Returns the number of cards actually looked at, which is fewer than n
// when the library is short and zero when it is empty — a scry with an
// empty library is not an error, it simply does nothing, and no choice
// is queued. It is also zero when the CR 614 keyword-action window
// PAUSED on an ordering prompt, in which case nothing has been queued
// yet and the resume queues it; see ScryKeyedForEffect.
//
// Scry is LOOK AT, not reveal. Only the scrying player becomes a knower
// of the cards, so the per-viewer wire filter redacts them for everyone
// else. Marking every seat a knower — which is what "reveal" does, and
// what a copy-paste from SearchLibraryForEffect would give you — would
// hand the whole table the top of a library, which is a real
// information advantage rather than a cosmetic slip.
//
// Nothing moves here. The cards stay on top until the choice is
// answered, so a scry left unanswered leaves the library exactly as it
// was rather than in a half-applied order.
//
// Caller must hold g.mu.
func (g *Game) ScryForEffect(playerID, source uuid.UUID, n int) int {
	return g.ScryKeyedForEffect(playerID, source, n, KeyedTail{})
}

// ScryKeyedForEffect is scry N with a continuation: `after`, a registered
// tail (RegisterTail, #4253 slice 3), runs once the player has finished
// putting the cards back, with the library in the order they chose. The
// scry prompt, and a CR 616 ordering prompt over the scry, are restore
// points. (The closure form, ScryThenForEffect, was deleted in #4253 once
// nothing called it.)
//
// This exists because of the word "then". Preordain is "Scry 2, THEN
// draw a card" — the card left on top is the card drawn, so the draw
// cannot happen in the same step that queues the choice. Running it
// eagerly would draw one of the very cards the player is still deciding
// about, and would then leave the choice unanswerable, because that
// card is no longer in the library for ResolveScry to put back.
//
// `after` still runs when the scry looked at nothing (an empty
// library): the instruction after "then" is not conditional on the
// scry having had cards to look at. It runs on every other terminal
// outcome too — a scry replaced away entirely still leaves Preordain's
// draw to happen.
//
// A scry is a KEYWORD ACTION (CR 701.22), so this opens the CR 614
// window on it before the prompt is queued: "if you would scry, scry
// that many plus one instead" rewrites the count, and the prompt is
// queued with what the window settled on. A window with two different
// replacements in it PAUSES on a CR 616 ordering prompt, and then
// nothing is queued and the returned count is 0 — the resume queues
// the scry when the order is answered. See keyword_action.go and #976.
//
// Caller must hold g.mu.
func (g *Game) ScryKeyedForEffect(playerID, source uuid.UUID, n int, after KeyedTail) int {
	return g.keywordLookAtTopForEffect(KeywordActionScry, PendingChoiceScry, playerID, source, n, after)
}

// SurveilKeyedForEffect is surveil N with a continuation (CR 701.25):
// the player looks at the top N cards of their library and puts any
// number of them into their graveyard, the rest back on top in any
// order.
//
// Scry's mechanism with the bottom-of-library leg replaced by the
// graveyard — see lookAtTopWithTailLocked for the shared queueing and
// ResolveSurveil for what happens on submit. `after`, a registered tail
// (RegisterTail), carries anything the card prints after "then", for the
// same reason Preordain's draw does: it must not run until the library is
// in the order the player chose. The surveil prompt, and a CR 616 ordering
// prompt over it, are restore points, as ScryKeyedForEffect's are.
//
// A surveil is a keyword action (CR 701.25) on the same CR 614 window
// scry opens — same count, same "that many plus one" shape, same
// pause. See ScryKeyedForEffect. (The closure form, SurveilThenForEffect,
// was deleted in #4253's last part once only tests called it.)
//
// Caller must hold g.mu.
func (g *Game) SurveilKeyedForEffect(playerID, source uuid.UUID, n int, after KeyedTail) int {
	return g.keywordLookAtTopForEffect(KeywordActionSurveil, PendingChoiceSurveil, playerID, source, n, after)
}

// keywordLookAtTopForEffect is the scry / surveil entry point: it
// opens the CR 614 keyword-action window on the count and, once the
// window settles, queues the prompt through the same
// lookAtTopWithTailLocked body every member of the family uses.
//
// LookAtTopKeyedForEffect deliberately does NOT come through here.
// "Look at the top N cards of your library, then put them back in any
// order" is not a keyword action — it is a sentence Ponder and
// Sensei's Divining Top print in full — so there is no "if you would
// look at the top" to replace, and routing it through a keyword-action
// window would invent one.
//
// A count of zero or less opens no window either: you would not scry,
// so there is nothing for a replacement to replace. The `after`
// continuation still runs, in lookAtTopWithTailLocked, exactly as it did.
//
// Caller must hold g.mu.
func (g *Game) keywordLookAtTopForEffect(action KeywordAction, kind PendingChoiceKind, playerID, source uuid.UUID, n int, keyed KeyedTail) int {
	if !g.effectReachesLocked(playerID) {
		// CR 801.10: a player out of the resolving effect's range of
		// influence scries or surveils nothing; the continuation runs.
		n = 0
	}
	if n <= 0 {
		return g.lookAtTopWithTailLocked(kind, playerID, source, n, keyed)
	}
	looked, err := g.runKeywordActionLocked(&ReplacementEvent{
		Kind:               RepEventKeywordAction,
		Actor:              playerID,
		Source:             source,
		KeywordAction:      action,
		KeywordActionCount: n,
		keywordAction:      &keywordActionTail{choice: kind, keyed: keyed},
	})
	if err != nil {
		g.EmitEvent(Event{
			Kind:     EventEffectError,
			Actor:    playerID,
			Source:   source,
			ErrorMsg: err.Error(),
		})
	}
	return looked
}

// LookAtTopKeyedForEffect is "look at the top N cards of your library,
// then put them back in any order" — Ponder, Sensei's Divining Top,
// Soothsaying.
//
// The scry family's third member, with no away lane: every card goes
// back on top, and the only decision is the order. `after`, a registered
// tail (RegisterTail, #4301), carries anything the card prints next —
// Ponder's "draw a card", which must not run until the player has decided
// which card is on top, for the same reason Preordain's must not. The
// look-at prompt is a restore point. (The closure form,
// LookAtTopThenForEffect, was deleted in #4253's last part once only tests
// called it.)
//
// Caller must hold g.mu.
func (g *Game) LookAtTopKeyedForEffect(playerID, source uuid.UUID, n int, after KeyedTail) int {
	return g.lookAtTopWithTailLocked(PendingChoiceLookAtTop, playerID, source, n, after)
}

// FatesealKeyedForEffect is fateseal N (CR 701.29a): `chooser` looks at the
// top N cards of `opponent`'s library, then puts any number of them on the
// bottom of that library and the rest back on top, in any order. It is
// Scry's prompt over another player's library: only the chooser becomes a
// knower of the cards (a look, not a reveal), and the answer is applied to
// the library the prompt names. Fateseal is not a scry (CR 701.29), so it
// opens no keyword-action window and emits no EventScry: "whenever you
// scry" does not see it. `after` is a registered tail run once the cards are
// back, and also when there was nothing to look at.
//
// Returns how many cards the chooser is looking at, zero for an empty
// library or one that is gone.
//
// Caller must hold g.mu.
func (g *Game) FatesealKeyedForEffect(chooser, opponent, source uuid.UUID, n int, after KeyedTail) int {
	return g.lookAtTopOfLibraryLocked(PendingChoiceScry, chooser, opponent, source, n, after)
}

// lookAtTopWithTailLocked queues the "look at the top N cards of your
// library, then put them somewhere" prompt that scry and surveil
// share. It marks the chooser — and ONLY the chooser — a knower of
// each card, which is what makes both keywords "look at" rather than
// "reveal"; the wire redaction in protocol.FilterViewFor keys off
// exactly that.
//
// Returns how many cards the player is actually looking at, which is
// min(n, library size) and can be zero. `after` runs immediately when
// there is nothing to look at: the instruction after "then" is not
// conditional on the library having had cards in it.
//
// The banner copy comes from the prompt kind (lookAtTopReasonFor), so
// the keyword-action window that may have rewritten `n` cannot leave
// the prompt saying "Scry 2" over three cards.
//
// Caller must hold g.mu.
//
// The continuation is a registered tail (#4253 slice 3) the prompt
// carries as data (PendingChoice.scryThen).
func (g *Game) lookAtTopWithTailLocked(kind PendingChoiceKind, playerID, source uuid.UUID, n int, keyed KeyedTail) int {
	return g.lookAtTopOfLibraryLocked(kind, playerID, playerID, source, n, keyed)
}

// lookAtTopOfLibraryLocked is lookAtTopWithTailLocked over the library of
// `owner`, who is the chooser for scry, surveil and look-at-top and an
// opponent for fateseal (CR 701.29a). The prompt's FromPlayer names the
// library, so the answer is applied to it (ResolveScry).
//
// Caller must hold g.mu.
func (g *Game) lookAtTopOfLibraryLocked(kind PendingChoiceKind, playerID, owner, source uuid.UUID, n int, keyed KeyedTail) int {
	reason := lookAtTopReasonFor(kind)
	reasonFor := reason
	if owner != playerID {
		// Fateseal (CR 701.29a): the banner says whose library it is.
		reasonFor = func(n int) string { return "Fateseal " + strconv.Itoa(n) }
	}
	runAfter := func() {
		g.runScryAfterLocked(playerID, source, keyed, 0)
	}
	if n <= 0 {
		runAfter()
		return 0
	}
	p := g.playerByIDLocked(owner)
	if p == nil || p.Library == nil {
		runAfter()
		return 0
	}
	size := p.Library.Size()
	if size == 0 {
		// CR 701.22d, 701.25d: the player still scried or surveilled, "even
		// if some or all of those actions were impossible". Not a fateseal
		// or a bare "look at the top".
		if owner == playerID {
			switch kind {
			case PendingChoiceScry:
				g.EmitEvent(Event{Kind: EventScry, Actor: playerID, Source: source})
			case PendingChoiceSurveil:
				g.EmitEvent(Event{Kind: EventSurveil, Actor: playerID, Source: source})
			}
		}
		runAfter()
		return 0
	}
	if n > size {
		n = size
	}
	// Library top is the LAST element, so the top n cards are the tail
	// — collected top-first so the chooser sees them in draw order.
	var ids []uuid.UUID
	for i := 0; i < n; i++ {
		idx := size - 1 - i
		p.Library.Cards[idx].AddKnower(playerID)
		ids = append(ids, p.Library.Cards[idx].InstanceID)
	}
	g.QueueChoiceForEffect(PendingChoice{
		Kind:       kind,
		Chooser:    playerID,
		FromPlayer: owner,
		Count:      len(ids),
		Source:     source,
		Reason:     reasonFor(len(ids)),
		ScryCards:  ids,
		scryThen:   keyed,
	})
	return len(ids)
}

// ShuffleLibraryForEffect is "shuffle your library" as a card's own
// instruction (Soothsaying's {3}{U}{U}, Ponder's "you may shuffle")
// rather than as the tail of a search. The lock-holding twin of
// ShuffleLibrary.
//
// It clears KnownBy across the whole zone for the same reason
// finishSearchLocked does: a shuffle is exactly the thing that
// un-knows a library. Anyone who had scryed, tutored or Soothsaid
// their way to knowing where a card was no longer does, and skipping
// that would leave stale knowledge on the wire — which is a real
// information leak, not a cosmetic one.
//
// A missing player is a no-op rather than an error: the instruction
// is "shuffle your library", and a seat that has left the game has
// none to shuffle.
//
// Caller must hold g.mu.
func (g *Game) ShuffleLibraryForEffect(playerID uuid.UUID) error {
	p := g.playerByIDLocked(playerID)
	if p == nil || p.Library == nil {
		return nil
	}
	g.shuffleLibraryLocked(p, ShuffleByEffect)
	// #1335: a plain shuffle is always the player's own library.
	g.EmitEvent(Event{Kind: EventSearchLibrary, Actor: playerID, Target: playerID, Label: "shuffle"})
	return nil
}

// scryReason is the picker's banner copy, phrased as the card prints
// it.
func scryReason(n int) string {
	switch n {
	case 1:
		return "Scry 1"
	case 2:
		return "Scry 2"
	case 3:
		return "Scry 3"
	}
	return "Scry " + strconv.Itoa(n)
}

// surveilReason is the picker's banner copy, phrased as the card
// prints it.
func surveilReason(n int) string {
	switch n {
	case 1:
		return "Surveil 1"
	case 2:
		return "Surveil 2"
	case 3:
		return "Surveil 3"
	}
	return "Surveil " + strconv.Itoa(n)
}

// lookAtTopReason is the picker's banner copy. Unlike scry and
// surveil this is not a keyword, so it is phrased as the cards print
// the instruction.
func lookAtTopReason(n int) string {
	return "Look at the top " + strconv.Itoa(n) + " cards of your library"
}

// lookAtTopReasonFor picks the banner copy for a prompt kind. The
// three prompts differ only in where the cards that leave the top go,
// so the copy is the one thing that has to say which keyword the
// player is answering — and it is chosen from the KIND rather than
// passed in beside it, so the count the prompt is queued with is
// always the count the banner names. An unknown kind gets the neutral
// phrasing rather than a blank banner.
func lookAtTopReasonFor(kind PendingChoiceKind) func(int) string {
	switch kind {
	case PendingChoiceScry:
		return scryReason
	case PendingChoiceSurveil:
		return surveilReason
	}
	return lookAtTopReason
}

// ReturnFromExileToBattlefieldForEffect is the other half of a
// flicker: it takes a card sitting in exile and puts it back onto the
// battlefield. ExileCardForEffect could already send a permanent
// there; until S22 nothing could bring one back, which is why
// "exile it, then return it" had no expression at all.
//
// `controller` is who it returns under — uuid.Nil (or a player who
// has left) means "under its owner's control", which is what almost
// every card says; Thassa's "under your control" passes the
// controller explicitly. `tapped` covers "return that card to the
// battlefield tapped".
//
// The returned permanent is a NEW OBJECT (CR 400.7): it gets a fresh
// InstanceID and none of the old object's battlefield state — no
// counters, no damage, no combat declarations, no summoning-sickness
// or timestamp history, and no lingering exile-play permission. That
// is the rules-correct behaviour and it is what makes blink a removal
// answer (counters fall off, a stolen creature goes home) as well as
// an ETB engine. Returns the new instance ID; a caller that needs to
// keep referring to the permanent must use it, because the pre-exile
// ID now names nothing.
//
// The entry runs through the CR 614 replacement pipeline exactly as
// an ordinary battlefield entry does, so Authority of the Consuls
// taps the blinked creature and a self "enters tapped" replacement
// still applies. The pipeline is consulted BEFORE the card is lifted
// out of exile, so nothing is stranded between zones.
//
// #478: the entry can PAUSE. Two entry replacements on one returning
// permanent queue the CR 616 ordering prompt, and a shockland blinked
// back is asked to pay. Until now the return was DROPPED on that pause
// — the reason #909's Living Death could hang both of its remaining
// passes off one continuation. It is now resumable like every other
// entry: nothing has moved while the question is open, and the return
// completes, with its new object identity, when the answer arrives.
// The call returns uuid.Nil with a nil error in the meantime, which is
// the same "nothing entered" the cancel and redirect branches return.
//
// Both EventETB and the catalog's AsEnters hook fire, so the permanent
// re-triggers everything a fresh entry would.
//
// Caller must hold g.mu. Added in S22.
func (g *Game) ReturnFromExileToBattlefieldForEffect(cardID, controller uuid.UUID, tapped bool) (uuid.UUID, error) {
	return g.returnFromExileToBattlefieldLocked(cardID, controller, tapped, nil, entryThen{})
}

// ReturnFromExileToBattlefieldKeyedForEffect is the exile return with the
// rest of the effect as data (#1327; #4253 slice 6): `then` is a registered
// tail (RegisterTail), told the permanent's NEW instance ID as
// TailOutcome.IDs (empty when nothing entered). A question the entry asks is
// then a restore point.
//
// The synchronous door cannot answer "did it enter, and under whose
// control?" when the entry pauses — a returning Clone asks what to copy, a
// blinked shockland asks for its life. Phelia, Exuberant Shepherd's "if it
// entered under your control, put a +1/+1 counter on Phelia" is that
// question. The tail runs exactly once, from every terminal outcome: at once
// when nothing paused, from the resume when something did, and told nothing
// when the card is not in exile (with ErrCardNotFound returned), when a
// replacement cancelled or redirected the entry, or when the prompt was
// taken away. (The closure form, ReturnFromExileToBattlefieldThenForEffect,
// was deleted in #4253's cleanup.)
//
// Caller must hold g.mu.
func (g *Game) ReturnFromExileToBattlefieldKeyedForEffect(cardID, controller uuid.UUID, tapped bool, then KeyedTail) error {
	_, err := g.returnFromExileToBattlefieldLocked(cardID, controller, tapped, nil, entryThen{keyed: then})
	return err
}

// ReturnFromExileWithCountersKeyedForEffect is
// ReturnFromExileToBattlefieldKeyedForEffect with counters the card
// enters with (#4253 slice 6): the rest of the effect is data.
//
// Caller must hold g.mu.
func (g *Game) ReturnFromExileWithCountersKeyedForEffect(cardID, controller uuid.UUID, tapped bool, counters map[string]int, then KeyedTail) error {
	_, err := g.returnFromExileToBattlefieldLocked(cardID, controller, tapped, counters, entryThen{keyed: then})
	return err
}

// ReturnFromExileFaceDownForEffect is "put [the cards exiled with this]
// onto the battlefield FACE DOWN under your control. They're 2/2 Cyberman
// artifact creatures." — Death in Heaven's chapter III (#6092). It is
// ReturnFromGraveyardFaceDownForEffect's exile twin: the CR 614 entry
// pipeline with the face-down state riding the entry EVENT, so the one
// finisher lands a CR 708.2 object whose controller is its only knower,
// and no ETB trigger or "as enters" hook of the card fires (CR 708.2a).
// The card is a new object (CR 400.7), as every exile return is.
//
// The kind is FaceDownTurned (an effect put it here, CR 708.7). `listed`
// is the body the effect lists (CR 708.2); nil is the default nameless
// 2/2. `controller` uuid.Nil is "under its owner's control". Returns the
// entering permanent's NEW ID, uuid.Nil when nothing entered or the entry
// paused, and ErrCardNotFound when the card is not in exile any more.
//
// Caller must hold g.mu.
func (g *Game) ReturnFromExileFaceDownForEffect(cardID, controller uuid.UUID, tapped bool, listed *FaceDownListing) (uuid.UUID, error) {
	return g.returnFromExileEntryLocked(cardID, controller, tapped, nil, FaceDownTurned, listed, TargetRef{}, entryThen{})
}

// returnFromExileToBattlefieldLocked is the body of the face-up
// exile-return doors.
//
// Caller must hold g.mu.
func (g *Game) returnFromExileToBattlefieldLocked(cardID, controller uuid.UUID, tapped bool, counters map[string]int, then entryThen) (uuid.UUID, error) {
	return g.returnFromExileEntryLocked(cardID, controller, tapped, counters, FaceDownNone, nil, TargetRef{}, then)
}

// returnFromExileEntryLocked is the body of every exile-to-battlefield
// return, with the face-down state the entry lands in (FaceDownNone for
// every face-up return). `host` is what the effect says an Aura enters
// attached to (ReturnFromExileAttachedForEffect), the zero value for a
// return that names nothing.
//
// Caller must hold g.mu.
func (g *Game) returnFromExileEntryLocked(cardID, controller uuid.UUID, tapped bool, counters map[string]int, faceDown FaceDownKind, listed *FaceDownListing, host TargetRef, then entryThen) (uuid.UUID, error) {
	// CR 712.21c, 730.3c: a return that finds one card of a melded or
	// merged permanent finds them all, and does the same to each. The
	// others go first; the card the effect named is the one whose new ID
	// the caller is told.
	for _, id := range g.TrackedSiblingsForEffect(cardID, ZoneExile) {
		if _, err := g.returnOneFromExileLocked(id, controller, tapped, counters, faceDown, listed, host, entryThen{}); err != nil && !errors.Is(err, ErrCardNotFound) {
			return uuid.Nil, err
		}
	}
	return g.returnOneFromExileLocked(cardID, controller, tapped, counters, faceDown, listed, host, then)
}

// returnOneFromExileLocked is returnFromExileEntryLocked for the one card.
//
// Caller must hold g.mu.
func (g *Game) returnOneFromExileLocked(cardID, controller uuid.UUID, tapped bool, counters map[string]int, faceDown FaceDownKind, listed *FaceDownListing, host TargetRef, then entryThen) (uuid.UUID, error) {
	if g.Exile == nil || !g.Exile.Contains(cardID) {
		if !then.isZero() {
			if err := then.run(g, uuid.Nil); err != nil {
				return uuid.Nil, errors.Join(ErrCardNotFound, err)
			}
		}
		return uuid.Nil, ErrCardNotFound
	}
	// CR 111.8: a token that has left the battlefield can't come back
	// onto it ("if such a token would change zones, it remains in its
	// current zone instead"). An immediate blink of a token
	// (Ephemerate, Cloudshift) exiles it and returns nothing, and the
	// CR 704.5d sweep removes it from exile at the next state check.
	// Not an error: the instruction legally does nothing (#1872).
	for i := range g.Exile.Cards {
		if g.Exile.Cards[i].InstanceID == cardID && g.Exile.Cards[i].IsToken() {
			if !then.isZero() {
				return uuid.Nil, then.run(g, uuid.Nil)
			}
			return uuid.Nil, nil
		}
	}
	// Resolve the destination controller before the pipeline runs: a
	// replacement that asks "is the entering permanent mine?"
	// (Authority of the Consuls) reads Card.Controller, and while the
	// card sits in exile that field still names whoever controlled it
	// before it left.
	newController := controller
	for i := range g.Exile.Cards {
		if g.Exile.Cards[i].InstanceID != cardID {
			continue
		}
		if newController == uuid.Nil || g.playerByIDLocked(newController) == nil {
			newController = g.Exile.Cards[i].Owner
		}
		g.Exile.Cards[i].Controller = newController
		break
	}
	// The effect's own "return it TAPPED" clause is seeded onto the
	// event rather than OR-ed in after the pipeline, the way
	// SearchLibrarySpec.TappedOnEntry and ZoneEntryOptions.Tapped are:
	// a resume reads ev.EntersTapped and has no idea what effect sent
	// the card, so a Thassa blink that paused would otherwise come back
	// untapped.
	return g.enterBattlefieldThroughPipelineLocked(&ReplacementEvent{
		Kind:               RepEventMove,
		Actor:              newController,
		CardID:             cardID,
		OldZone:            ZoneExile,
		NewZone:            ZoneBattlefield,
		EntersTapped:       tapped,
		EntersWithCounters: copyCounterMap(counters),
		// #6092: a face-down return rides the event the way a morph's
		// entry and a graveyard face-down return do.
		FaceDown:       faceDown,
		FaceDownListed: listed,
		entryResumable: true,
		// The effect names the host (Meandered Towershell, S82 #5465), so
		// CR 303.4f does not ask and CR 303.4i answers an illegal one
		// (aura_host.go), as a graveyard return's does (#5677).
		auraHost:      host,
		auraHostFixed: host.Kind != "",
		// CR 400.7: the returning permanent is a NEW OBJECT. The
		// finisher mints the ID and strips the old object's
		// battlefield state, on the inline path and the resumed one
		// alike — which is what the old "an exile return cannot be
		// resumed generically" note was about.
		//
		// #1327: and the caller's continuation, run from the landing
		// with the NEW ID, whether the entry settled inline or on a
		// resume.
		entryTail: &entryTail{newObject: true, keyed: then.keyed},
	})
}

// HandEntryOptions are the modifiers a "put a card from your hand
// onto the battlefield" effect applies to the entry it causes. Since
// #745 it is the shared ZoneEntryOptions (battlefield_put.go), because
// the library move takes exactly the same two modifiers; the name is
// kept so a hand caller reads as one.
type HandEntryOptions = ZoneEntryOptions

// PutFromHandOntoBattlefieldForEffect puts one card from its owner's
// hand onto the battlefield without casting or playing it — "you may
// put a land card from your hand onto the battlefield" (Growth
// Spiral, Eureka Moment, Broken Bond, Chulane), "put an Equipment
// card from your hand onto the battlefield" (Stoneforge Mystic).
//
// It is the MOVE half of the seam docs/engine-seams.md calls
// "Put-from-hand onto the battlefield" (#654). The PICK half already
// existed: ChooseCardsPrompt with Zone: ZoneHand and a Then
// continuation (#552). The prompt, the "you may" and the per-card
// filter stay in the catalog (effects.PutFromHandOntoBattlefield),
// because those are card text; the move is engine.
//
// The shape is deliberately the one every other effect-side entry
// uses — searchEnterBattlefieldLocked, the reanimation path in
// ReturnFromGraveyardUnderControlForEffect, and
// ReturnFromExileToBattlefieldForEffect:
//
//  1. Stamp the controller on the card WHILE IT IS STILL IN HAND.
//     Authority of the Consuls asks whose permanent is entering and a
//     self-replacement's condition counts that player's lands; both
//     read Card.Controller, which in hand still names whoever it was
//     stamped with last.
//  2. Run the CR 614 pipeline BEFORE the card leaves the hand, so a
//     CR 616 ordering prompt — which pauses — leaves the card where
//     it is rather than stranding it between zones.
//  3. Move, then apply the settled EntersTapped / EntersWithCounters.
//  4. EventZoneMove, EventETB, then the catalog's AsEnters hook, so
//     the permanent triggers everything an ordinary entry triggers.
//
// Two things it deliberately does NOT do:
//
//   - It does not count a land drop. A land an effect puts onto the
//     battlefield was not PLAYED (CR 305.4), so LandsPlayedThisTurn
//     is untouched and the enumerator still offers the turn's land
//     play. The event carries no landPlay flag, which is the only
//     thing the finisher bumps the tally on (#478).
//   - It does not run state checks. Like its neighbours it leaves
//     them to the resolution boundary the caller is already inside,
//     so a permanent that enters and dies does so once, together
//     with everything else that effect did.
//
// It DOES offer the entry's own questions since #1322 — the Clone
// choice, a shockland's life, a reveal-land's reveal — because the put
// batch it runs through is resumable now (entry_batch.go). On such a
// pause it returns uuid.Nil and the card lands when the answer
// arrives; PutFromHandOntoBattlefieldKeyedForEffect is the door for a
// caller that needs the result.
//
// Returns the entering permanent's ID. It is the InstanceID the card
// had in hand: every non-exile move keeps it, and only the exile
// return mints a new one. uuid.Nil with a nil error means nothing
// entered — a replacement canceled or redirected the move, or the
// pipeline paused — which is a legal outcome, not a failure.
//
// Refuses, with ErrCardNotFound, a card that is not in a hand: this
// is a hand move, and a caller holding a stale ID must not silently
// rip a permanent off the battlefield or a card out of a graveyard.
// A nonpermanent card is refused with ErrInvalidParam — CR 110.4
// lists the permanent types and an instant is not among them, so the
// card stays in hand.
//
// Caller must hold g.mu.
func (g *Game) PutFromHandOntoBattlefieldForEffect(cardID uuid.UUID, opts HandEntryOptions) (uuid.UUID, error) {
	entered, err := g.putOntoBattlefieldFromZoneLocked([]uuid.UUID{cardID}, ZoneHand, opts)
	if err != nil || len(entered) == 0 {
		return uuid.Nil, err
	}
	return entered[0], nil
}

// addManaReason is the prompt header for an effect's mana pick: the
// ordinary "one mana of any color", or the "N mana of any one color"
// form (#742) when the slot adds more than one.
func addManaReason(slot ProducedManaEntry) string {
	if slot.DifferentColors() {
		return "Add " + strconv.Itoa(slot.Distinct) + " mana of different colors"
	}
	if slot.OneColorAmounts() {
		return "Add mana of any one color"
	}
	return "Add one mana of any color"
}

// AddManaForEffect adds the mana a SPELL or a non-mana ability
// produces to playerID's pool — Dark Ritual's "Add {B}{B}{B}", Mana
// Drain's delayed "add an amount of {C}", Jeska's Will. Every other
// mana in the engine arrives through ActivateManaAbility (CR 605); a
// spell that adds mana resolves off the stack like any other spell
// and lands its mana here, in the same resolution frame, with the
// same EventManaAdded per unit the mana-ability path emits.
//
// `produced` is the Scryfall brace grammar ParseProducedMana reads,
// pipe syntax included: a single-colour slot goes straight into the
// pool, a multi-option slot queues the same PendingChoiceMana pick a
// Birds of Paradise activation does, with the controller's commander
// identity listed first (manaPickOptionsFor).
// `source` is the card the mana is attributed to (the spell itself
// for Dark Ritual); it rides on each ManaToken.
//
// The pool still empties at the end of the step (CR 106.4), so mana
// added by a spell has to be spent in the step it resolved in — the
// printed behaviour, and the reason Dark Ritual is cast in a main
// phase.
//
// An eliminated or unseated player gets nothing and no error: the
// spell resolved, there was just nobody to give the mana to.
//
// Caller must hold g.mu.
func (g *Game) AddManaForEffect(playerID, source uuid.UUID, produced string) error {
	return g.AddManaWithOptionsForEffect(playerID, source, produced, AddManaOptions{})
}

// AddManaOptions tunes AddManaWithOptionsForEffect.
type AddManaOptions struct {
	// NarrowToCommanderIdentity intersects a multi-option pick with the
	// controller's commander colour identity instead of offering the
	// printed width identity-first: the effect-side twin of
	// ManaAbilityShape.NarrowToCommanderIdentity. Set it only when the
	// printed text says "any color in your commander's color
	// identity"; no effect in the catalog does today. Replaced #742's
	// IgnoreCommanderIdentity when the default flipped (owner decision
	// 2026-09-17). CR 903.4f (#844): with no commander, or a colourless
	// one, such a pick adds nothing and is not queued.
	NarrowToCommanderIdentity bool

	// Restrictions is the "spend this mana only to …" clause the effect
	// prints, as the same tags a mana ability's Restrictions carry
	// (ManaRestrict*). Smoky Lounge's "add {R}{R}. Spend this mana only
	// to cast Room spells and unlock doors" (ADR 0103). Supported for
	// fixed-colour slots only: a slot with a colour pick would queue a
	// prompt that cannot carry them, and minting it unrestricted would be
	// stronger than printed, so that combination is ErrInvalidParam.
	Restrictions []string

	// Riders are the spend riders the minted mana carries (#1547) —
	// Domri, Chaos Bringer's "+1: Add {R} or {G}. If that mana is spent
	// on a creature spell, it gains riot" (ADR 0109 §11). A loyalty
	// ability that adds mana is not a mana ability (CR 605.1a), so its
	// rider rides an effect's mana rather than ManaAbilityShape's. A
	// pick carries them on the queued PendingChoice, as a mana
	// ability's pick does.
	Riders []ManaSpendRider

	// Amount is the count form of the produced mana (#3112): "Add {R}
	// for each ...", "add N mana of any one color". When it has Options
	// it is used INSTEAD of the produced string, and the slots are built
	// straight from the count with the MaxProducedMana ceiling applied
	// to N before anything is allocated, then the same walk and the same
	// announcement as the text path. No text exists at any point.
	Amount ManaAmount
}

// AddManaWithOptionsForEffect is AddManaForEffect with options.
// AddManaForEffect is this with the zero options: the printed option
// set, commander identity first.
//
// Caller must hold g.mu.
func (g *Game) AddManaWithOptionsForEffect(playerID, source uuid.UUID, produced string, opts AddManaOptions) error {
	p := g.playerByIDLocked(playerID)
	if p == nil || p.Eliminated {
		return nil
	}
	if opts.Amount.Options != nil {
		slots, capped := slotsFromAmount(opts.Amount)
		return g.addManaEntriesLocked(p, source, slots, capped, opts.NarrowToCommanderIdentity, opts.Restrictions, opts.Riders, nil, nil, addManaReason)
	}
	return g.addManaSlotsLocked(p, source, produced, opts.NarrowToCommanderIdentity, opts.Restrictions, opts.Riders, nil, nil, addManaReason)
}

// addManaSlotsLocked is the one slot walk behind every "an effect adds
// mana" path: AddManaWithOptionsForEffect above, and #763's triggered
// mana abilities (addTriggeredManaLocked). One body rather than two,
// so a pipe from a trigger queues exactly the pick a spell's pipe
// queues and nothing has to be kept in step by hand.
//
// It has two modes, and they are the two the mana pipeline already
// had for a multi-option slot:
//
//   - `pending` nil — queue a PendingChoiceMana, the way
//     ActivateManaAbility and a resolving spell do. The player picks.
//   - `pending` non-nil — the AUTO-TAP executor's remaining colour
//     requirements: pick greedily against them with pickColorForSlot,
//     the same function materializePlanLocked uses for a tapped
//     source's own slots, and book the requirement the pick pays. The
//     auto-tapper's contract is "no further player decisions", so it
//     may not leave a prompt behind mid-cast.
//
// `booked` is, in the auto-tap mode only, the colour the plan booked for
// each slot (a triggered mana ability's, plannedTap.TriggerColors): a
// pick makes that colour when it offers it, and picks greedily otherwise.
// Nil for every effect, which books nothing.
//
// `reason` labels the queued prompt. Caller must hold g.mu in write
// mode and have checked the player is seated and not eliminated.
func (g *Game) addManaSlotsLocked(
	p *Player,
	source uuid.UUID,
	produced string,
	narrow bool,
	restrictions []string,
	riders []ManaSpendRider,
	pending *[]ColorRequirement,
	booked []string,
	reason func(ProducedManaEntry) string,
) error {
	slots, capped, err := parseProducedMana(produced)
	if err != nil {
		return err
	}
	return g.addManaEntriesLocked(p, source, slots, capped, narrow, restrictions, riders, pending, booked, reason)
}

// addManaEntriesLocked is addManaSlotsLocked's body once the slots
// exist, whether they were parsed from text or built from a ManaAmount
// (#3112). `capped` says the ceiling bit while they were made; it is
// announced here, once, for both forms.
func (g *Game) addManaEntriesLocked(
	p *Player,
	source uuid.UUID,
	slots []ProducedManaEntry,
	capped bool,
	narrow bool,
	restrictions []string,
	riders []ManaSpendRider,
	pending *[]ColorRequirement,
	booked []string,
	reason func(ProducedManaEntry) string,
) error {
	if capped {
		// #3040: the production passed MaxProducedMana and was cut.
		g.emitCountCappedLocked("mana", source, p.ID, MaxProducedMana)
	}
	// Read once, and only when a slot could use it: the identity read
	// walks every zone, and Dark Ritual's three "{B}" slots have
	// nothing to narrow or order.
	var identity commanderIdentity
	if narrow || hasMultiOptionSlot(slots) {
		identity = commanderIdentityFor(g, p)
	}
	// #1212: what the source is, if it is a permanent at all. A
	// resolving Dark Ritual is not one, and zero is the honest answer
	// for it — "mana from a Treasure" is a question about a
	// permanent's ability (CR 605.1a). A triggered mana ability's
	// source (#763, Wild Growth on a Forest) IS a permanent, and this
	// is where its kinds are recorded.
	srcKinds := g.manaSourceKindsLocked(source)
	for si, slot := range slots {
		colorOptions := manaPickOptions(slot.Options, identity, narrow)
		if len(colorOptions) == 0 {
			// CR 903.4f (#844): a "commander's color identity" effect
			// with no identity adds nothing, and an empty picker is not
			// a choice anybody can answer. An empty printed slot lands
			// here too, as it always did.
			continue
		}
		// #2558: "N mana of different colors" — a greedy set of
		// different colours in the auto-tap mode, one pick naming them
		// one at a time otherwise. A pick of this kind cannot carry
		// restrictions (the single-colour pick below can).
		if slot.DifferentColors() {
			if len(restrictions) > 0 {
				return ErrInvalidParam
			}
			n := slot.DistinctCount(colorOptions)
			if pending != nil {
				picked := pickDifferentColors(colorOptions, n, pending)
				g.produceManaLocked(p, source, picked, nil, riders, srcKinds, false, pending)
				continue
			}
			g.queueDifferentColorsPickLocked(PendingChoice{
				Chooser:         p.ID,
				FromPlayer:      p.ID,
				Source:          source,
				ManaSourceKinds: srcKinds &^ ManaSourceRainbow,
				ManaRainbow:     srcKinds.Has(ManaSourceRainbow),
				ManaRiders:      copyManaRiders(riders),
			}, colorOptions, n, reason(slot))
			continue
		}
		if len(slot.Options) == 1 {
			// The caller's booking for the mana the effect PRINTS; the
			// production body below books whatever a replacement ADDS.
			if pending != nil {
				bookColorRequirement(colorOptions[0], pending)
			}
			// #1222: through the one production body, which opens the
			// CR 106.12b window on the amount. fromTap is false — this
			// is a SPELL's "Add {B}{B}{B}" or a triggered mana ability's
			// own output (ADR 0074), and neither taps a permanent for
			// mana, so neither is doubled by Mana Reflection. That is
			// what the card says, not a simplification.
			g.produceManaLocked(p, source, []string{colorOptions[0]}, restrictions, riders, srcKinds, false, pending)
			continue
		}
		if len(restrictions) > 0 && pending != nil {
			// The auto-tap executor mints with no restrictions and may not
			// leave a prompt, so a restricted pick has no home there.
			return ErrInvalidParam
		}
		if pending != nil {
			// The auto-tap mode: one pick, minted now. A one-colour-N-mana
			// slot mints all N of it (#742). ADR 0074 amendment (#4716):
			// the plan's booked colour when it has one on offer, so a
			// trigger's pick pays the pip the plan booked it for; the
			// greedy pick otherwise.
			var color string
			if si < len(booked) && colorOffered(colorOptions, booked[si]) {
				color = booked[si]
				bookColorRequirement(color, pending)
			} else {
				color = pickColorForSlot(colorOptions, pending)
			}
			if color == "" {
				continue
			}
			for k := 1; k < slot.AmountFor(color); k++ {
				bookColorRequirement(color, pending)
			}
			g.produceManaLocked(p, source, repeatColor(color, slot.AmountFor(color)), nil, riders, srcKinds, false, pending)
			continue
		}
		g.QueueChoiceForEffect(PendingChoice{
			Kind:            PendingChoiceMana,
			Chooser:         p.ID,
			FromPlayer:      p.ID,
			Count:           1,
			Source:          source,
			Reason:          reason(slot),
			ColorOptions:    colorOptions,
			ManaAmounts:     copyManaAmounts(slot.Amounts),
			ManaSourceKinds: srcKinds &^ ManaSourceRainbow,
			ManaRainbow:     srcKinds.Has(ManaSourceRainbow),
			ManaRiders:      copyManaRiders(riders),
			// "Add four mana in any combination of colors. Spend this
			// mana only to cast Dragon spells" (Desolation of Smaug): the
			// pick carries the spend restrictions to the token minted when
			// it is answered (#352), as a mana ability's pick does.
			ManaRestrictions: copyRestrictions(restrictions),
		})
	}
	return nil
}

// SetMaxHandSizeForEffect is SetMaxHandSize's lock-free twin, for a
// SPELL that grants "you have no maximum hand size for the rest of
// the game" (Finale of Revelation) rather than a permanent's static
// ability (Reliquary Tower's Spec.NoMaxHandSize, which is derived
// from the battlefield at cleanup and lapses the moment the
// permanent does — wrong for a effect that has to outlive the spell
// that granted it, and outlive every permanent on the board).
//
// Writes the same Player.MaxHandSize field SetMaxHandSize does, a
// per-player grant with no battlefield dependency, exactly as the
// printed clause reads, and stamps Player.MaxHandSizeAt: CR 613.7b
// gives the effect the timestamp of its creation, so
// EffectiveMaxHandSizeLocked folds it among the permanents' statics
// in CR 613.11's timestamp order (ADR 0113 §3). A Null Profusion that
// enters after a Finale of Revelation still sets two.
//
// `value` is clamped to NoMaxHandSize (-1) for "no cap"; any other
// negative value is rejected with ErrInvalidParam. Caller must hold
// g.mu.
func (g *Game) SetMaxHandSizeForEffect(playerID uuid.UUID, value int) error {
	if value < NoMaxHandSize {
		return ErrInvalidParam
	}
	p := g.playerByIDLocked(playerID)
	if p == nil {
		return ErrPlayerNotFound
	}
	p.MaxHandSize = value
	p.MaxHandSizeAt = timeNowUnixNano()
	return nil
}

// copyCounterMap returns an independent copy of m, or nil when it is
// empty, so a seeded entry event never aliases the map on the spec
// that built it.
func copyCounterMap(m map[string]int) map[string]int {
	if len(m) == 0 {
		return nil
	}
	out := make(map[string]int, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

// nonlandGreatestManaValueIDs is the hand's nonland cards whose mana value
// equals the greatest mana value among ALL the cards in it.
func nonlandGreatestManaValueIDs(cards []Card) []uuid.UUID {
	most := 0
	for i := range cards {
		most = max(most, cards[i].ManaValue())
	}
	var ids []uuid.UUID
	for i := range cards {
		if !cards[i].IsLand() && cards[i].ManaValue() == most {
			ids = append(ids, cards[i].InstanceID)
		}
	}
	return ids
}
