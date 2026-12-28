package game

import (
	"slices"
	"strings"

	"github.com/google/uuid"
)

// next_spell_promise.go — #1852: "the next <kind> spell you cast this
// turn <does something>".
//
//	Printed example                         Riders
//	Savage Summoning   next creature spell  flash + can't be countered + an extra +1/+1 counter
//	Quicken            next sorcery spell   flash
//	Hardened Berserker next spell           costs {1} less
//	Kaza, Roil Chaser  next instant/sorcery costs {X} less
//
// ONE PROMISE, ONE SPEND. The promise is held on the caster
// (Player.Statics, PlayerStatic.NextSpell) and is decided exactly once,
// at the moment a spell becomes cast (CR 601.2i): castSpellLocked calls
// spendNextSpellPromisesLocked beside the can't-be-countered spend. The
// first spell the filter matches takes it, whether or not that spell is
// later countered (the rulings are explicit that a countered spell
// still used it up), and a spell the filter does not match leaves it
// for the next one. A copy is not cast (CR 707.10) and a land is not
// cast (CR 305.1), so neither ever reaches the spend.
//
// THE RIDERS ARE READ AT THREE DIFFERENT TIMES, which is why the
// promise is data rather than a callback:
//
//   - Flash is read BEFORE the cast, because it decides whether the
//     cast may begin at all. castTimingVerdictLocked folds a live,
//     matching promise into the same verdict a per-player timing
//     statement does, so CastSpell, the bot enumerator and the view's
//     castable_here all agree through CastTimingOpenLocked.
//   - The cost reduction is read while the cast is PRICED (CR 601.2f).
//     activeCostModifiersLocked binds a live matching promise as one
//     more reduction, so the payment path, the auto-tap preview and the
//     enumerator price the same cast the same way. It is consumed at the
//     spend, so a cast that fails to pay does not use it up.
//   - The extra counter and the uncounterable rider are read AFTER the
//     cast, as marks the spend writes onto the spell's stack item:
//     StackItem.PromisedCounters (read by applyCastEntryCountersLocked,
//     so Doubling Season sees the counter) and the existing
//     StackItem.CantBeCountered marks (read by the one counter gate).
//     A mark lives on the OBJECT, so it ends with it (CR 400.7) and a
//     copy never has it.
//
// A card whose promise needs a rider none of those cover registers a
// body with RegisterCastFollowUp and names it in FollowUp; it runs once
// the spell is on the stack and EventCast is out, exactly as a cast
// permission's follow-up does.
//
// PLAIN DATA throughout: the promise is scalars (so clonePlayerStatics'
// value copy is a deep copy) and the mark is a small struct, so a table
// holding either is still a restore point.

// NextSpellPromise is the NextSpell payload of a PlayerStatic: one
// "the next <kind> spell you cast" promise and the riders it carries.
type NextSpellPromise struct {
	// Active is the presence bit. The zero filter is "every spell",
	// which is Hardened Berserker's real promise, so the payload needs
	// a bit of its own (CounterShieldGrant.Active's argument).
	Active bool `json:"active,omitempty"`

	// Filter narrows which spells the promise is about: CreatureOnly
	// (Savage Summoning), SorceryOnly (Quicken), InstantOrSorceryOnly
	// (Kaza), NoncreatureOnly. The zero filter is every spell.
	//
	// No `omitzero`, for PlayerStatic.Timing's reason (#1492).
	Filter PermissionFilter `json:"filter"`

	// FaceDownOnly narrows the promise to FACE-DOWN spells (CR 708.4):
	// Goblin Maskmaker's "face-down spells you cast this turn cost {1}
	// less to cast" (#5241). Judged on the spell as it is priced, and a
	// face-down cast is stamped a CR 708.2 object before that
	// (castSpellLocked; the legal-move enumerator stamps it too), so the
	// question is asked of the 2/2 rather than of the card. Read through
	// NextSpellPromise.Matches, beside Filter. Additive within the
	// schema version.
	FaceDownOnly bool `json:"faceDownOnly,omitempty"`

	// Flash is "can be cast as though it had flash" (CR 702.8).
	Flash bool `json:"flash,omitempty"`

	// Reduce is "costs {N} less to cast": generic mana, floored at the
	// spell's generic component like every CR 601.2f reduction. A card
	// that scales (Kaza's Wizards) computes N when it resolves and
	// stores the number, which is what the printed text says.
	Reduce int `json:"reduce,omitempty"`

	// Increase is "spells you cast this turn cost {N} more to cast": generic
	// mana added as an ordinary CR 601.2f increase (Academy Loremaster's
	// "spells they cast this turn cost {2} more"), or, on a promise about the
	// next matching spell alone, "the next noncreature spell target opponent
	// casts costs {2} more" (Stalwart Realmwarden, S82 GAP7 f099): the
	// increase is spent with the promise. Additive within the schema version.
	Increase int `json:"increase,omitempty"`

	// AffinityFor is "has affinity for <type>" (CR 702.41a): the spell
	// costs {1} less for each permanent of that card type the caster
	// controls as they cast it (Saheeli, the Gifted's "artifacts").
	// Counted when the spell is priced, in the same CR 601.2f reduction
	// as Reduce, so tapping an artifact for mana still counted it.
	AffinityFor string `json:"affinityFor,omitempty"`

	// Undaunted is "has undaunted" (CR 702.125a): the spell costs {1}
	// less for each opponent the caster has as they cast it, players who
	// have left the game not counted (CR 702.125b). Counted when the
	// spell is priced, in the same CR 601.2f reduction as Reduce (Võx,
	// Child of the Collective). Two promises that both give one spell
	// undaunted both apply (CR 702.125c).
	Undaunted bool `json:"undaunted,omitempty"`

	// CounterKind and Counters are "that creature enters with N
	// additional <kind> counters on it". Zero Counters is no rider.
	CounterKind string `json:"counterKind,omitempty"`
	Counters    int    `json:"counters,omitempty"`

	// CantBeCountered is "that spell can't be countered".
	CantBeCountered bool `json:"cantBeCountered,omitempty"`

	// FollowUp names a body registered with RegisterCastFollowUp, run
	// when the promise is spent.
	FollowUp CastFollowUpKey `json:"followUp,omitempty"`

	// EveryMatchingSpell makes the promise about EVERY matching spell
	// cast while it lasts rather than the next one: it is never spent,
	// and it ends with its duration. "Artifact, instant, and sorcery
	// spells you cast this turn cost {2} less to cast" (Urza,
	// Planeswalker; ADR 0145). Only the price rider (Reduce) is read for
	// one; the other riders describe a single spell.
	EveryMatchingSpell bool `json:"everyMatchingSpell,omitempty"`

	// WithoutPayingManaCost is "can be cast without paying its mana
	// cost" (Apex Observatory, #2709): while the promise stands, a
	// matching spell is offered one more alternative cost (CR 118.9),
	// free, under GrantedAltCostNextFree — read beside the permanents'
	// granted offers (grantedAlternativeCostsLocked), so the view, the
	// strip, the enumerator and CastSpell all see it. The promise is
	// spent by the next matching spell whichever cost it was cast for:
	// that spell IS the next one.
	WithoutPayingManaCost bool `json:"withoutPayingManaCost,omitempty"`

	// PayLifeEqualToManaValue is "rather than pay the mana cost of the next
	// spell you cast this turn, you may pay life equal to that spell's mana
	// value" (Marshland Bloodcaster): while the promise stands, a matching
	// spell is offered one more alternative cost (CR 118.9), paid in life
	// (CR 119.4) under GrantedAltCostNextLife. Priced as
	// GrantedAlternativeCost.LifeEqualToManaValue is: {X} counts as 0 and a
	// spell with no mana cost costs no life. Spent by the next matching spell
	// whichever cost it was cast for.
	PayLifeEqualToManaValue bool `json:"payLifeEqualToManaValue,omitempty"`

	// Improvise is "has improvise" (CR 702.126): the matching spell may be
	// paid for by tapping artifacts, each paying {1} of generic mana
	// (Archway of Innovation). Read while the cast is announced and priced,
	// through TapPermanentsCostForCastLocked, so the view, the enumerator and
	// CastSpell agree; spent with the spell like every other rider.
	Improvise bool `json:"improvise,omitempty"`

	// Convoke is "has convoke" (CR 702.51a): the matching spell may be
	// paid for by tapping creatures, each paying {1} or one mana of its
	// colour (Wand of the Worldsoul, Flockchaser Phantom; #5647).
	// Improvise's twin: offered through TapPermanentsCostForCastLocked
	// while the promise stands, and spent with the spell. The spell it
	// is spent on HAS convoke, so the cast stamps StackItem.HadConvoke
	// before the spend. Additive within the schema version.
	Convoke bool `json:"convoke,omitempty"`

	// ManaCostAnyType is "for one spell this turn, you may spend mana as
	// though it were mana of any type to pay that spell's mana cost"
	// (North Star, #6202; CR 609.4b). Read while the cast is priced
	// (printedCostLocked): a cast paying the spell's MANA COST has its
	// symbols widened to any mana before the additional costs join it,
	// so a kicker or a commander tax is still paid normally ("Additional
	// costs are still paid normally"). It is spent by the first matching
	// spell it can matter to — one cast for its mana cost whose cost
	// prints a coloured or {C} symbol (manaCostPromiseReaches) — so a
	// generic-only spell or one cast for an alternative cost leaves it
	// for the spell it was activated for. Additive within the schema
	// version.
	ManaCostAnyType bool `json:"manaCostAnyType,omitempty"`

	// FromHandOnly narrows the promise to a spell cast from its caster's
	// hand: "the next time you cast an instant or sorcery spell from your
	// hand this turn" (Soulfire Grand Master). A spell cast from another zone
	// does not spend it, and a WithoutPayingManaCost promise is offered only
	// for a spell cast from the hand (Chandra, Flame's Catalyst). Additive within the schema version.
	FromHandOnly bool `json:"fromHandOnly,omitempty"`

	// HandInsteadOfGraveyard is "put that card into your hand instead of into
	// your graveyard as it resolves" (Soulfire Grand Master): the spend marks
	// the spell's item (StackItem.HandInsteadOfGraveyard), and as it resolves
	// the card goes to its owner's hand. Additive within the schema version.
	HandInsteadOfGraveyard bool `json:"handInsteadOfGraveyard,omitempty"`

	// Text is the clause as printed, for the log and the panel. Not a
	// rules input.
	Text string `json:"text,omitempty"`
}

// Matches reports whether the promise is about `card`: its Filter, and
// FaceDownOnly's "face-down spells". Every reader of a promise asks
// this rather than the filter alone.
func (np NextSpellPromise) Matches(card Card) bool {
	if np.FaceDownOnly && !card.FaceDownIsPermanent() {
		return false
	}
	return np.Filter.Matches(card)
}

// ImproviseTapCost is the tap cost an improvise grant offers. The effects
// package sets it at init (effects.Improvise()); game cannot build a
// TargetSpec itself.
var ImproviseTapCost *TapPermanentsCost

// promisedTapCostLocked is the tap cost `player`'s live promises give
// `card`: ConvokeTapCost for a "has convoke" promise, ImproviseTapCost
// for a "has improvise" one, the two chained when both stand. Nil for
// none.
//
// Caller must hold g.mu (read or write).
func (g *Game) promisedTapCostLocked(player uuid.UUID, card Card) *TapPermanentsCost {
	p := g.playerByIDLocked(player)
	if p == nil {
		return nil
	}
	var out *TapPermanentsCost
	for _, s := range p.Statics {
		np := s.NextSpell
		if (!np.Improvise && !np.Convoke) || !g.livePromise(s) || np.EveryMatchingSpell || !np.Matches(card) {
			continue
		}
		if np.Convoke {
			out = out.WithAlso(ConvokeTapCost)
		}
		if np.Improvise {
			out = out.WithAlso(ImproviseTapCost)
		}
	}
	return out
}

// PromisedCounter is one "enters with an additional counter" mark on a
// stack item (StackItem.PromisedCounters), written when a promise is
// spent on the spell and read at the spell's entry.
type PromisedCounter struct {
	Kind       string    `json:"kind"`
	Count      int       `json:"count"`
	Source     uuid.UUID `json:"source,omitempty"`
	SourceName string    `json:"sourceName,omitempty"`
	// PerSubtype, when set, makes Count a MULTIPLIER rather than a total:
	// the permanent enters with Count counters for each permanent its
	// controller controls that has any of these subtypes (a "|"-joined
	// list: "Dog|Wolf"), counted as it enters (CR 614.1c), not as the
	// mark was written. Torgal, A Fine Hound's "for each Dog and/or Wolf
	// you control" (#4462). A string, not a slice, so the mark stays
	// comparable. Additive within a snapshot version; empty is a plain
	// total.
	PerSubtype string `json:"perSubtype,omitempty"`
	// IfOpponentDealtDamage makes the mark bloodthirst's (CR 702.54a): the
	// counters are put on only if an opponent of the spell's controller was
	// dealt damage this turn, read as the permanent enters, not as the mark
	// was written. Bloodlord of Vaasgoth's "it gains bloodthirst 3". Additive
	// within a snapshot version; false is an unconditional mark.
	IfOpponentDealtDamage bool `json:"ifOpponentDealtDamage,omitempty"`
	// Choose makes the mark "enters with your choice of a <A>, a <B> or a
	// <C> counter on it" (Champions of Tyr's boon, S9-15, #6479): a
	// "|"-joined list of counter kinds, Count of the one chosen, asked of
	// the spell's controller as the permanent enters
	// (queueChosenEntryCountersLocked), not as the mark was written. Kind
	// is empty on such a mark. A string, not a slice, so the mark stays
	// comparable. Additive within a snapshot version; empty is a fixed
	// kind.
	Choose string `json:"choose,omitempty"`
}

// copyPromisedCounters gives a mark slice its own backing array. Nil
// for none, so an unmarked item stays the zero value it always was.
func copyPromisedCounters(in []PromisedCounter) []PromisedCounter {
	if len(in) == 0 {
		return nil
	}
	return append([]PromisedCounter(nil), in...)
}

// GrantNextSpellPromiseForEffect gives `player` a one-use promise about
// the next spell they cast. `d` is how long it waits: the turn
// (g.UntilEndOfTurnDuration(), every "this turn" card) or
// IndefiniteDuration() for one with no stated end (Xho Cai). A zero
// duration is read as until end of turn, the narrowest real one.
//
// The *ForEffect surface: caller must hold g.mu (write).
func (g *Game) GrantNextSpellPromiseForEffect(player uuid.UUID, promise NextSpellPromise, label string, source uuid.UUID, d Duration) {
	p := g.playerByIDLocked(player)
	if p == nil || p.Eliminated {
		return
	}
	if d.IsZero() {
		d = g.UntilEndOfTurnDuration()
	}
	promise.Active = true
	p.Statics = append(p.Statics, PlayerStatic{
		NextSpell: promise,
		Source:    source,
		Label:     label,
		Duration:  d,
	})
}

// livePromise reports whether a stored entry is a promise that still
// stands. The duration is tested here as well as in the sweep, for
// playerAbilityTokensLocked's reason: the sweep is hygiene, the reader
// is the truth.
func (g *Game) livePromise(s PlayerStatic) bool {
	return s.NextSpell.Active && !g.durationExpiredLocked(s.Duration, false)
}

// nextSpellCostModifiersLocked binds every live promise of `player`'s
// that reduces the price of `card` as an ordinary CR 601.2f reduction,
// so it composes with every other modifier and is clamped like them.
// Built fresh per query from data; nothing is stored.
//
// Caller must hold g.mu (read or write).
func (g *Game) nextSpellCostModifiersLocked(player uuid.UUID, card Card) []boundCostModifier {
	p := g.playerByIDLocked(player)
	if p == nil {
		return nil
	}
	var out []boundCostModifier
	for _, s := range p.Statics {
		np := s.NextSpell
		if !g.livePromise(s) || !np.Matches(card) {
			continue
		}
		if np.Increase > 0 {
			inc := np.Increase
			src := card
			src.Controller = player
			out = append(out, boundCostModifier{
				modifier: CostModifier{
					Kind:   CostIncrease,
					Label:  np.Text,
					Amount: func(CostQuery) int { return inc },
				},
				source: src,
			})
		}
		if np.Reduce <= 0 && np.AffinityFor == "" && !np.Undaunted {
			continue
		}
		n := np.Reduce + g.affinityCountLocked(player, np.AffinityFor)
		if np.Undaunted {
			n += g.undauntedCountLocked(player)
		}
		if n <= 0 {
			continue
		}
		src := card
		src.Controller = player
		out = append(out, boundCostModifier{
			modifier: CostModifier{
				Kind:   CostReduction,
				Label:  np.Text,
				Amount: func(CostQuery) int { return n },
			},
			source: src,
		})
	}
	return out
}

// affinityCountLocked is the number of permanents of card type
// `cardType` that `player` controls right now, read from their
// effective types (CR 702.41a). Zero for no affinity.
//
// Caller must hold g.mu (read or write).
func (g *Game) affinityCountLocked(player uuid.UUID, cardType string) int {
	if cardType == "" || g.Battlefield == nil {
		return 0
	}
	n := 0
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		ch := SourceCharacteristics(c)
		// S7-22: a subtype counts too ("for each Wizard you control",
		// The Legend of Arena); no card type shares a word with one.
		if c.Controller == player && (characteristicHasType(ch, cardType) || slices.ContainsFunc(ch.Subtypes, func(s string) bool { return strings.EqualFold(s, cardType) })) {
			n++
		}
	}
	return n
}

// undauntedCountLocked is the number of opponents `player` has, for
// undaunted (CR 702.125a): each one still in the game
// (CR 702.125b).
//
// Caller must hold g.mu (read or write).
func (g *Game) undauntedCountLocked(player uuid.UUID) int {
	n := 0
	for _, p := range g.Seats {
		if p != nil && !p.Eliminated && g.IsOpponent(player, p.ID) {
			n++
		}
	}
	return n
}

// manaCostAnyTypePromiseLocked reports whether `player` holds a live
// ManaCostAnyType promise (North Star) about `card`.
//
// Caller must hold g.mu (read or write).
func (g *Game) manaCostAnyTypePromiseLocked(player uuid.UUID, card Card) bool {
	p := g.playerByIDLocked(player)
	if p == nil {
		return false
	}
	for _, s := range p.Statics {
		if s.NextSpell.ManaCostAnyType && g.livePromise(s) && s.NextSpell.Matches(card) {
			return true
		}
	}
	return false
}

// manaCostPromiseReaches is whether a ManaCostAnyType promise can
// matter to `spell`: it was cast for its mana cost (paysManaCost) and
// that cost prints a symbol generic mana does not already pay (a
// coloured or {C} symbol; CR 107.4). Only such a cast spends it.
func manaCostPromiseReaches(spell Card, paysManaCost bool) bool {
	if !paysManaCost {
		return false
	}
	cost, err := ParseCost(spell.ManaCost)
	return err == nil && cost.requiredCount() > 0
}

// spentPromiseFollowUp is one follow-up a spent promise owes: its key
// and the source that made the promise, which the body is told as
// CastFollowUp.Source ("it gains haste until end of turn" is an effect
// FROM that source, Summon: Brynhildr, #3192).
type spentPromiseFollowUp struct {
	Key    CastFollowUpKey
	Source uuid.UUID
}

// spendNextSpellPromisesLocked is CR 601.2i for the one-use promise:
// the spell `spellID` has just become cast by `caster`, so every live
// promise of the caster's whose filter it matches is taken off
// Player.Statics and its riders land on the spell's item. A spell that
// matches none changes nothing. It returns the follow-ups of the
// promises it spent, for castSpellLocked to run once EventCast is out.
//
// Replaces the statics slice rather than compacting it, and the mark
// slices rather than appending into them, for the reason
// sweepPlayerStaticsLocked gives: an undo snapshot shares the arrays.
//
// Caller must hold g.mu (write).
func (g *Game) spendNextSpellPromisesLocked(caster, spellID uuid.UUID) []spentPromiseFollowUp {
	p := g.playerByIDLocked(caster)
	item := g.StackMeta[spellID]
	spell := g.spellCardOnStackLocked(spellID)
	if p == nil || item == nil || spell == nil || !item.WasCast() {
		return nil
	}
	var (
		kept      []PlayerStatic
		spent     []PlayerStatic
		followUps []spentPromiseFollowUp
	)
	for _, s := range p.Statics {
		if g.livePromise(s) && !s.NextSpell.EveryMatchingSpell && s.NextSpell.Matches(*spell) &&
			(!s.NextSpell.ManaCostAnyType || manaCostPromiseReaches(*spell, item.AltCost == "")) &&
			(!s.NextSpell.FromHandOnly || FromOwnHand(caster, spell.Owner, item.CastFromZone)) {
			spent = append(spent, s)
			continue
		}
		kept = append(kept, s)
	}
	if len(spent) == 0 {
		return nil
	}
	p.Statics = kept
	for _, s := range spent {
		np := s.NextSpell
		if np.CantBeCountered {
			item.CantBeCountered = append(copyCounterShieldMarks(item.CantBeCountered),
				CounterShieldMark{Source: s.Source, SourceName: s.Label, Label: np.Text})
		}
		if np.Counters > 0 && np.CounterKind != "" {
			addPromisedCounterLocked(item,
				PromisedCounter{Kind: np.CounterKind, Count: np.Counters, Source: s.Source, SourceName: s.Label})
		}
		if np.HandInsteadOfGraveyard {
			item.HandInsteadOfGraveyard = true
		}
		if np.FollowUp != "" {
			followUps = append(followUps, spentPromiseFollowUp{Key: np.FollowUp, Source: s.Source})
		}
	}
	return followUps
}

// promisedEntryCountersLocked seeds the counters a spent promise marked
// onto the spell's item into the entry event, beside the mana-rider and
// printed "enters with" clauses, so the CR 616 pipeline (Doubling
// Season, Hardened Scales) sees them.
//
// Caller must hold g.mu.
func (g *Game) promisedEntryCountersLocked(ev *ReplacementEvent, item *StackItem) {
	if ev == nil || item == nil {
		return
	}
	for _, m := range item.PromisedCounters {
		n := m.Count
		if m.IfOpponentDealtDamage && !g.opponentWasDealtDamageThisTurnLocked(item.Controller) {
			continue
		}
		if m.PerSubtype != "" {
			n *= g.countControlledWithSubtypesLocked(item.Controller, strings.Split(m.PerSubtype, "|"))
		}
		if n > 0 && m.Kind != "" {
			ev.AddCounterAtETB(m.Kind, n)
		}
	}
}

// opponentWasDealtDamageThisTurnLocked is bloodthirst's condition (CR
// 702.54a): damage dealt this turn to a player other than `controller`.
// Damage, not life lost, so a drain does not count; damage to a creature
// or planeswalker is not damage to an opponent.
//
// Caller must hold g.mu.
func (g *Game) opponentWasDealtDamageThisTurnLocked(controller uuid.UUID) bool {
	for _, ev := range g.EventsThisTurn() {
		if ev.Kind == EventDealDamage && ev.Amount > 0 && ev.Target != controller && g.playerByIDLocked(ev.Target) != nil {
			return true
		}
	}
	return false
}

// countControlledWithSubtypesLocked is how many battlefield permanents
// `controller` controls that have at least one of `subtypes`, as the
// layers see them (a changeling counts for every creature type).
//
// Caller must hold g.mu.
func (g *Game) countControlledWithSubtypesLocked(controller uuid.UUID, subtypes []string) int {
	n := 0
	for i := range g.Battlefield.Cards {
		c := g.Battlefield.Cards[i]
		if c.Controller != controller {
			continue
		}
		for _, st := range subtypes {
			if c.HasSubtypeWord(st) {
				n++
				break
			}
		}
	}
	return n
}
