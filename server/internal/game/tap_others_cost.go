package game

import (
	"math"

	"github.com/google/uuid"
)

// tap_others_cost.go — #758: tapping permanents OTHER than the source
// as part of an ability's cost (CR 602.2, CR 118.3).
//
// This is the sixth kind of cost the engine models and the second
// that taps. It is deliberately NOT tap_cost.go's TapPermanentsCost,
// and the difference is the one that matters:
//
//	TapPermanentsCost (S22, convoke / waterbend) answers "what MAY be
//	spent against a mana demand this cast already has". It is
//	optional, its size is bounded by the cost, and tapping nothing is
//	a legal cast.
//
//	TapOthersCost (#758, #1421) answers "what does this ACTIVATION
//	owe". It is a component of AbilityCost in the sense ADR 0020 §2
//	means: the fixed or announced number of permanents must be tapped
//	or the ability cannot be activated at all (CR 118.3).
//
// Earthcraft, Opposition, Azami, Springleaf Drum, Heritage Druid and
// the station ability (CR 702.184a) all print it. ADR 0071 §2 names
// this field — AbilityCost.TapOthers — so that effects.Station() can
// be written the day it lands.
//
// Three rules the shape exists to get right:
//
//   - **It is not the {T} symbol.** CR 302.6 and CR 602.5a hang
//     summoning sickness on {T} and {Q}, so a creature that arrived
//     this turn may still be tapped to pay this cost. There is
//     deliberately no sickness check below — the same deliberate
//     absence tap_cost.go carries for convoke, and the same one crew
//     carries (CR 702.122a).
//
//   - **"Another" is a property of the printed cost, not of the
//     engine.** Earthcraft taps "an untapped creature you control";
//     station taps "ANOTHER untapped creature you control"; Azami may
//     tap herself. ExcludeSource carries the difference, so neither
//     reading is hard-coded.
//
//   - **An already-tapped permanent cannot pay** (CR 118.3): you
//     cannot tap what is already tapped, so a board that cannot
//     produce Count untapped matches cannot activate the ability.
//
// And one it shares with every other cost component: paying a cost
// does not TARGET (CR 601.2h / 602.2b), so the filter is matched with
// specMatchLocked(…, false) and shroud, hexproof and protection never
// apply — exactly as counter_cost.go and activated.go's SacrificeOther
// match theirs.
//
// Scope of this file. It is the whole component EXCEPT its two lines
// on AbilityCost: the field itself, and the validate/pay calls in the
// activation path. Those land with the wire and the client in the
// next slice of #758, and they are one call per component because
// this file keeps the same entry-point shape counter_cost.go
// established — one options walk, one payability predicate, one
// validator, one payer, shared by the engine, the enumerator and the
// view so they cannot disagree (#544).

// TapOthersCost is the "tap N untapped [permanents] you control"
// component of an ability's cost, named by ADR 0071 §2.
//
// The zero value, and nil, demand nothing — so the activation path
// can ask without a guard, the way it asks TapPermanentsCost.
type TapOthersCost struct {
	// Count is how many permanents must be tapped. 1 for station,
	// Earthcraft and Springleaf Drum; 2 for Clock of Omens; 3 for
	// Heritage Druid; 4 for Nullmage Shepherd.
	//
	// Fixed unless Filter.CountFromX is set. In that variable form
	// Count is zero and the announced X is the payment width (#1421).
	Count int

	// Filter is what may be tapped ("an untapped creature you
	// control", "an artifact you control"), reused from the
	// TargetSpec vocabulary exactly as AbilityCost.SacrificeOther and
	// CounterRemovalCost.From reuse it.
	//
	// It does NOT target. The "you control" clause and the untapped
	// clause are enforced by the validator below rather than asked of
	// the spec, so a filter that forgot either cannot let one
	// permanent pay twice or let an opponent's creature pay at all.
	//
	// Nil is not a cost: Empty reports true, because "tap nothing in
	// particular" is not a printed clause.
	Filter *TargetSpec

	// ExcludeSource is the printed word "another" (CR 702.184a's
	// station, Jaspera Sentinel's "{T}, tap another untapped creature
	// you control"). When set, the ability's own source may not be
	// named.
	//
	// When it is CLEAR the source may pay — Azami, Lady of Scrolls
	// taps a Wizard you control and is herself a Wizard. The
	// interaction with AbilityCost.Tap is the validator's, not this
	// field's: a cost that also taps the source has already spent it,
	// and the source is then unavailable because it is tapped, not
	// because of a rule of its own.
	ExcludeSource bool

	// Label is the clause as printed WITHOUT the verb, shown in the
	// client's picker so the prompt reads like the card — "another
	// untapped creature you control", which the picker renders as
	// "Tap another untapped creature you control to pay for this
	// ability" (#759), exactly as a return clause's label is. Not
	// "choose 1".
	Label string

	// AnyNumber is "tap any number of untapped creatures you control"
	// (#3961): Burn at the Stake, Explosive Singularity. The count is
	// the payer's, from zero up to every option, and Count is zero. A
	// spell's additional cost only (AdditionalCost.TapOthers on the
	// mandatory slot); effects.Register refuses it on an activated
	// ability, a mana ability, an alternative cost and an either/or
	// branch. The number tapped is what the spell reads: its length on
	// PaidCost.TappedOthers at resolution (ctx.TappedToPay), and
	// CostQuery.TappingToPay at CR 601.2f for a per-creature discount.
	AnyNumber bool

	// UpTo is "tapping UP TO Count untapped creatures you control"
	// (#3931): harmonize's "tapping up to one untapped creature you
	// control" (CR 702.180a). The payer names from zero to Count, so
	// the cost is always payable and none is a legal payment. An
	// alternative cost's card component only (AlternativeCost.TapOthers
	// beside ReducedByTappedPower); effects.Register refuses it
	// anywhere else.
	UpTo bool

	// SharesColorWithSource is conspire's "that each share a color with
	// it" (CR 702.78a, #4690): every permanent tapped must have a colour
	// in common with the cost's source, which for a cast is the spell
	// being cast. Judged on the spell's and the permanents' current
	// colours (sharesColor), so a colourless spell can be paid by none.
	// DATA rather than a predicate on Filter because CardOK is handed
	// the caster, not the object whose cost this is (RelativeToSource's
	// reason). Read by TapOthersOptionsForEffect and the validator, the
	// one walk the view, the enumerator and the engine share (#544).
	SharesColorWithSource bool

	// SharesCreatureType is "that share a creature type" (Weight of
	// Conscience, #5948): every permanent tapped must share a creature type
	// with every other one (SharesCreatureType, CR 205.3m, so a changeling
	// shares with any creature that has a creature type). A clause of
	// Count 2, where "every pair" and "a type common to all" are the same
	// thing. The option walk drops a candidate no other candidate shares a
	// type with, so a menu row is greyed when no pair can pay; the
	// validator then checks the named pair.
	SharesCreatureType bool

	// Untap turns the clause over (#5669): "Untap N TAPPED creatures you
	// control" (Halo Fountain). Everything else is the tap clause's:
	// Count, Filter, ExcludeSource and Label, the one candidate walk, the
	// one validator, and the same `tap_ids` list on the wire. What
	// differs is the state a permanent must be in to pay (tapped, CR
	// 701.26b: "Only tapped permanents can be untapped"), that a
	// permanent that can't become untapped can't pay (CR 614.17b), and
	// the payment, which is untapPermanentLocked, so a stun counter is
	// removed instead and the cost is still paid (CR 122.1d, CR 118.11).
	// Nothing is written to PaidCost.TappedOthers: nothing was tapped.
	//
	// An activated ability's cost only (AbilityCost.TapOthers or
	// ManaAbilityShape.TapOthers, #6208), with a fixed count;
	// effects.Register refuses it anywhere else. Not the {Q} symbol, so
	// summoning sickness does not apply (CR 302.6).
	Untap bool

	// OpponentControls turns the clause's OWNER over (#6208): "Untap a
	// tapped land AN OPPONENT CONTROLS" (Benthic Explorers' "{T}, Untap
	// a tapped land an opponent controls: Add one mana of any type that
	// land could produce"). Everything else is the untap clause's —
	// Count, Filter, Label, the one candidate walk, the one validator
	// and the same `tap_ids` list on the wire.
	//
	// "You control" is a cost's own clause, enforced by the validator
	// rather than asked of the filter so that a filter that forgot it
	// cannot spend an opponent's board (see the validator). This flag is
	// the one printed clause that inverts it, so it is DATA here rather
	// than a predicate on Filter: with it the validator demands that the
	// permanent be controlled by an OPPONENT of the activator, and
	// without it demands the activator, and neither reading can be
	// reached by a card file that merely forgot a predicate.
	//
	// Nothing else about the payment changes. Untapping an opponent's
	// permanent to pay a cost does not target it (CR 601.2h, CR 602.2b),
	// so their hexproof land still pays; the permanent must be tapped
	// (CR 701.26b) and able to become untapped (CR 614.17b); and the
	// payment is untapPermanentLocked, so a stun counter comes off
	// instead and the cost is still paid (CR 122.1d, CR 118.11). The
	// SOURCE can never be a candidate, since the activator controls it,
	// so ExcludeSource and UntapOthersSourcePaysForEffect have nothing
	// to say.
	//
	// Only beside Untap, and only on an ability's cost;
	// effects.Register refuses every other combination. A player who has
	// left the game controls nothing on the battlefield, so no stale
	// seat can pay.
	OpponentControls bool
}

// Empty reports whether the cost demands nothing. Nil-safe, so the
// activation path can ask without a guard.
func (c *TapOthersCost) Empty() bool {
	return c == nil || c.Filter == nil || (c.Count < 1 && !c.Filter.CountFromX && !c.AnyNumber)
}

// TapOthersAnyNumber reports the "tap any number of untapped …" form
// (#3961): zero up to every option, the count the payer's.
func TapOthersAnyNumber(c *TapOthersCost) bool {
	return c != nil && c.Filter != nil && c.AnyNumber
}

// TapOthersCountFromX reports the "Tap X untapped ..." form. The
// count belongs to the announcement, while Filter remains the one
// candidate walk shared by the view, validator and enumerator.
func TapOthersCountFromX(c *TapOthersCost) bool {
	return c != nil && c.Filter != nil && c.Filter.CountFromX
}

// TapOthersUntaps reports the "Untap N tapped ..." form (#5669).
func TapOthersUntaps(c *TapOthersCost) bool {
	return c != nil && c.Filter != nil && c.Untap
}

// TapOthersFromOpponents reports the "Untap N tapped ... an opponent
// controls" form (#6208): the clause's permanents are someone else's.
// Nil-safe.
func TapOthersFromOpponents(c *TapOthersCost) bool {
	return TapOthersUntaps(c) && c.OpponentControls
}

// tapOthersControllerOKLocked is the clause's OWNER question, which the
// option walk and the validator share: the activator's own permanent,
// or — for the "an opponent controls" form (#6208) — an opponent's (CR
// 102.3: not a teammate's, #8732).
// "You control" is a cost's own clause, enforced here rather than asked
// of the filter, so a filter that forgot it cannot spend an opponent's
// board and one that forgot the inverse cannot spend your own.
func (g *Game) tapOthersControllerOKLocked(tc *TapOthersCost, playerID uuid.UUID, c *Card) bool {
	if TapOthersFromOpponents(tc) {
		return g.IsOpponent(playerID, c.Controller)
	}
	return c.Controller == playerID
}

// tapOthersStateOKLocked is the one state question of the clause: an
// untapped permanent for the tap form (CR 118.3), and for the untap
// form (#5669) a tapped one that an effect does not stop from becoming
// untapped (CR 701.26b, CR 614.17b).
//
// Caller must hold g.mu.
func (g *Game) tapOthersStateOKLocked(tc *TapOthersCost, c *Card) bool {
	if TapOthersUntaps(tc) {
		return c.Tapped && !g.CantBecomeUntappedLocked(c)
	}
	return g.tappableLocked(c)
}

// UntapOthersSourcePaysForEffect reports whether the SOURCE of an
// ability may be named for its own "Untap N tapped creatures you
// control" clause when the same cost also taps it with {T} (#5669): a
// Halo Fountain that has become a creature.
//
// CR 601.2h pays the parts of a total cost "in any order". So an
// untapped source is tapped for the {T} and then untapped for the
// clause, and a tapped one is untapped for the clause and then tapped
// for the {T}. Either way it must match the clause and be able to
// become untapped (CR 614.17b); and a TAPPED source with a stun counter
// cannot, because its untap only removes the counter (CR 122.1d) and
// leaves it tapped, so the {T} can no longer be paid (CR 118.3).
//
// The view's option list, the validator and the activation path all ask
// here, so they agree (#544).
//
// Caller must hold g.mu.
func (g *Game) UntapOthersSourcePaysForEffect(playerID, sourceID uuid.UUID, tc *TapOthersCost) bool {
	// #6208: the opponent form's candidates are never the activator's,
	// so the source is never one of them.
	if !TapOthersUntaps(tc) || tc.ExcludeSource || tc.OpponentControls {
		return false
	}
	c := findBattlefieldCard(g, sourceID)
	if c == nil || c.Controller != playerID || g.CantBecomeUntappedLocked(c) {
		return false
	}
	if c.Tapped && c.Counters[CounterStun] > 0 {
		return false
	}
	return g.specMatchLocked(g.costSourceLocked(playerID, sourceID), tc.Filter, TargetRef{Kind: TargetCard, ID: sourceID}, false)
}

// TapOthersCostBounds is the payment width at an announced X. A
// fixed clause returns Count / Count; a CountFromX clause returns X /
// X; an AnyNumber clause (#3961) returns 0 / math.MaxInt, the options
// being the only ceiling; an UpTo clause (#3931) returns 0 / Count.
// Negative X is clamped to zero because the announce path rejects it
// separately.
func TapOthersCostBounds(c *TapOthersCost, x int) (lo, hi int) {
	if c == nil || c.Filter == nil {
		return 0, 0
	}
	if c.AnyNumber {
		return 0, math.MaxInt
	}
	if c.UpTo {
		return 0, c.Count
	}
	if TapOthersCountFromX(c) {
		if x < 0 {
			x = 0
		}
		return x, x
	}
	return c.Count, c.Count
}

// TapOthersCountLegal is the single count predicate used by the
// validator, protocol view and legal enumerator (#544).
func TapOthersCountLegal(c *TapOthersCost, x, named int) bool {
	if c == nil || c.Filter == nil {
		return named == 0
	}
	lo, hi := TapOthersCostBounds(c, x)
	return named >= lo && named <= hi
}

// TapOthersOptionsForEffect is the set of permanents that could pay
// `tc` for an activation of an ability on `sourceID` by `playerID`,
// in battlefield order. Empty when nothing on the board matches.
//
// ONE walk, shared by the protocol view (the client's picker), the
// legal-move enumerator (the bots) and — through the same predicates
// — validateTapOthersCostLocked, so the three cannot disagree about
// which permanent pays. That is the #544 invariant and the reason
// counter_cost.go has exactly one of these too.
//
// It is the NON-targeting candidate walk (specCandidatesLocked):
// choosing a permanent to pay a cost does not target it, so a
// hexproof creature is still a legal tap.
//
// Whether the options add up to Count is the PAYMENT's question,
// answered by TapOthersPayable and by the validator. This walk never
// enumerates subsets — that is the combinatorial expansion #544
// warns about.
//
// Caller must hold g.mu (read or write).
func (g *Game) TapOthersOptionsForEffect(playerID, sourceID uuid.UUID, tc *TapOthersCost) []uuid.UUID {
	if tc.Empty() {
		return nil
	}
	var out []uuid.UUID
	for _, id := range g.costCandidatesLocked(playerID, sourceID, tc.Filter).Cards {
		if tc.ExcludeSource && id == sourceID {
			continue
		}
		c := findBattlefieldCard(g, id)
		if c == nil || !g.tapOthersControllerOKLocked(tc, playerID, c) || !g.tapOthersStateOKLocked(tc, c) {
			continue
		}
		if !g.tapOthersColorOKLocked(tc, sourceID, c) {
			continue
		}
		out = append(out, id)
	}
	if tc.SharesCreatureType {
		out = g.tapOthersWithSharingPartnerLocked(out)
	}
	return out
}

// tapOthersWithSharingPartnerLocked keeps the candidates that share a
// creature type with at least one other candidate: the necessary condition
// for a pair of them to pay a SharesCreatureType clause.
//
// Caller must hold g.mu.
func (g *Game) tapOthersWithSharingPartnerLocked(ids []uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	for _, id := range ids {
		a := findBattlefieldCard(g, id)
		for _, other := range ids {
			if other == id {
				continue
			}
			if SharesCreatureType(a, findBattlefieldCard(g, other)) {
				out = append(out, id)
				break
			}
		}
	}
	return out
}

// tapOthersColorOKLocked is the SharesColorWithSource clause (conspire,
// CR 702.78a): true when the cost has no such clause, or when `c` has a
// colour in common with the cost's source — the spell, wherever it is
// as the cost is offered or paid (its hand as the view asks, the stack
// as CastSpell pays). A source the engine cannot find shares nothing,
// so a walk that cannot say what "it" is never admits more than
// printed.
//
// Caller must hold g.mu.
func (g *Game) tapOthersColorOKLocked(tc *TapOthersCost, sourceID uuid.UUID, c *Card) bool {
	if tc == nil || !tc.SharesColorWithSource {
		return true
	}
	src := g.findCardByIDLocked(sourceID)
	return src != nil && sharesColor(src, c)
}

// TapOthersPayable reports whether `tc` could be paid at all right
// now — the question the legal enumerator and the client's greyed
// menu row ask before offering the activation, and the one CR 118.3
// turns into a hard refusal.
//
// Caller must hold g.mu (read or write).
func (g *Game) TapOthersPayable(playerID, sourceID uuid.UUID, tc *TapOthersCost) bool {
	return g.TapOthersPayableAtX(playerID, sourceID, tc, 0)
}

// TapOthersPayableAtX is TapOthersPayable for an announced X.
func (g *Game) TapOthersPayableAtX(playerID, sourceID uuid.UUID, tc *TapOthersCost, x int) bool {
	if tc.Empty() {
		return true
	}
	lo, _ := TapOthersCostBounds(tc, x)
	return len(g.TapOthersOptionsForEffect(playerID, sourceID, tc)) >= lo
}

// validateTapOthersCostLocked checks that every permanent the
// activator named may actually be tapped for this cost, without
// tapping anything — ADR 0020 §3's "validate everything, then pay
// everything", so a refused activation never leaves a board half
// tapped.
//
// What it enforces, in the order the errors matter:
//
//   - IDs sent for an ability with no tap-others component are
//     rejected rather than ignored, as crew_ids, sacrifice_ids and
//     counter_source_ids are: a client that sends them is confused
//     about which ability it is firing.
//   - Exactly Count permanents, no more and no fewer. A cost is not
//     partially payable (CR 118.3), and over-naming would tap a
//     permanent for nothing.
//   - No permanent named twice — otherwise one creature pays both
//     halves of "tap two untapped artifacts you control".
//   - The source itself when ExcludeSource is set ("another").
//   - On the battlefield (ErrCardNotFound), controlled by the
//     activator (ErrCardCallerMismatch), untapped (ErrAlreadyTapped)
//     and matched by Filter WITHOUT the targeting gate
//     (ErrIllegalTarget).
//
// There is no summoning-sickness check, deliberately: this is not
// the {T} symbol (CR 302.6, CR 602.5a).
//
// Caller must hold g.mu.
func (g *Game) validateTapOthersCostLocked(playerID, sourceID uuid.UUID, tc *TapOthersCost, ids []uuid.UUID) error {
	return g.validateTapOthersCostWithSourceLocked(playerID, sourceID, tc, ids, 0, false)
}

// validateTapOthersCostWithSourceLocked is the validator itself, against
// the X announced for this activation (fixed costs ignore x).
// `alsoTapsSource` is set by the activation path when the same cost
// prints {T}: for the untap form (#5669) the source may then be named
// whatever its state, on UntapOthersSourcePaysForEffect's terms.
func (g *Game) validateTapOthersCostWithSourceLocked(playerID, sourceID uuid.UUID, tc *TapOthersCost, ids []uuid.UUID, x int, alsoTapsSource bool) error {
	if tc.Empty() {
		if len(ids) > 0 {
			return ErrInvalidParam
		}
		return nil
	}
	if !TapOthersCountLegal(tc, x, len(ids)) {
		return ErrInvalidParam
	}
	seen := make(map[uuid.UUID]bool, len(ids))
	for _, id := range ids {
		if seen[id] {
			return ErrInvalidParam
		}
		seen[id] = true
		if tc.ExcludeSource && id == sourceID {
			return ErrInvalidParam
		}
		c := findBattlefieldCard(g, id)
		if c == nil {
			return ErrCardNotFound
		}
		// "You control" is a cost's own clause, enforced here rather
		// than asked of the filter, so a filter that forgot it cannot
		// spend an opponent's board — and, for the #6208 form that
		// inverts it ("an opponent controls"), cannot spend your own.
		if !g.tapOthersControllerOKLocked(tc, playerID, c) {
			return ErrCardCallerMismatch
		}
		// #5669: the source of a cost that also prints {T}, named for
		// its own untap clause (CR 601.2h, any order).
		if alsoTapsSource && id == sourceID && TapOthersUntaps(tc) {
			if !g.UntapOthersSourcePaysForEffect(playerID, sourceID, tc) {
				return ErrIllegalTarget
			}
			continue
		}
		// CR 118.3: you can't tap what is already tapped, so the
		// cost is simply unpayable with this permanent. #5669: and
		// the untap form can't untap what is untapped (CR 701.26b)
		// or what can't become untapped (CR 614.17b).
		if !g.tapOthersStateOKLocked(tc, c) {
			if TapOthersUntaps(tc) {
				return ErrNotTapped
			}
			return ErrAlreadyTapped
		}
		// specMatchLocked(…, false), not targetLegalLocked: tapping a
		// permanent to pay a cost does not target it (CR 601.2h /
		// 602.2b), so the CR 702 keyword gate must not apply.
		if !g.specMatchLocked(g.costSourceLocked(playerID, sourceID), tc.Filter, TargetRef{Kind: TargetCard, ID: id}, false) {
			return ErrIllegalTarget
		}
		// Conspire (CR 702.78a): "that each share a color with it".
		if !g.tapOthersColorOKLocked(tc, sourceID, c) {
			return ErrIllegalTarget
		}
	}
	// "That share a creature type": every named pair shares one.
	if tc.SharesCreatureType {
		for i := range ids {
			for j := i + 1; j < len(ids); j++ {
				if !SharesCreatureType(findBattlefieldCard(g, ids[i]), findBattlefieldCard(g, ids[j])) {
					return ErrIllegalTarget
				}
			}
		}
	}
	return nil
}

// payTapOthersCostLocked taps the validated permanents, emitting one
// EventTapCard each so that "whenever a permanent becomes tapped"
// sees every one of them, and returns the cards AS THEY WERE TAPPED.
//
// The snapshot is the point of the return value, not a convenience.
// A station ability puts charge counters equal to the tapped
// creature's power (CR 702.184a) and crew reads power the same way
// (CR 702.122a): the number is fixed at PAYMENT time, so the tapped
// creature dying, shrinking or leaving before the ability resolves
// changes nothing. The caller records the number on the stack item,
// never the creature's ID.
//
// Call only after validateTapOthersCostLocked has passed, and — as
// with payAdditionalCostLocked and payTapPermanentsCostLocked — after
// the ability is on the stack, so a tap-watching trigger goes above
// it and resolves first (Opposition into a "becomes tapped" payoff).
//
// A permanent that vanished between validation and payment is
// skipped rather than erroring: nothing can happen between the two
// under one lock today, and a partial board is still better than a
// panic if that ever stops being true.
//
// Caller must hold g.mu.
func (g *Game) payTapOthersCostLocked(playerID uuid.UUID, ids []uuid.UUID) []Card {
	paid := make([]Card, 0, len(ids))
	for _, id := range ids {
		c := findBattlefieldCard(g, id)
		if !g.tappableLocked(c) {
			continue
		}
		c.Tapped = true
		paid = append(paid, *c)
		g.EmitEvent(Event{Kind: EventTapCard, Actor: playerID, CardID: id})
	}
	return paid
}

// payUntapOthersCostLocked is payTapOthersCostLocked for the untap form
// (#5669): each validated permanent is untapped through
// untapPermanentLocked, the one gate every untap passes, so each emits
// EventUntapCard for "whenever a creature becomes untapped" and a stun
// counter is removed in place of the untap (CR 122.1d), which still
// pays the cost (CR 118.11). `skip` is a permanent already paid for:
// the source the activation path untapped before its {T}.
//
// Caller must hold g.mu in write mode.
func (g *Game) payUntapOthersCostLocked(payer uuid.UUID, ids []uuid.UUID, skip uuid.UUID) {
	for _, id := range ids {
		if id == skip {
			continue
		}
		g.untapPermanentByLocked(findBattlefieldCard(g, id), payer)
	}
}

// untappedRefsLocked names the permanents an untap payment is about to
// take as the battlefield OBJECTS they are, for PaidCost.UntappedOthers
// (#6208): one ObjectRef per ID, in the order named, read BEFORE the
// untap, the way a PaidTap and a sacrifice's refs are, because the epoch
// is a fact about the object on the battlefield (CR 400.7).
//
// Benthic Explorers' "one mana of any type that land could produce" is
// the one reader: CR 400.7j lets an effect find the object its cost
// used, and the mana is computed from it a moment later, in the same
// activation. Nil for no IDs.
//
// Caller must hold g.mu.
func (g *Game) untappedRefsLocked(ids []uuid.UUID) []ObjectRef {
	if len(ids) == 0 {
		return nil
	}
	out := make([]ObjectRef, 0, len(ids))
	for _, id := range ids {
		ref, ok := g.PermanentRefForEffect(id)
		if !ok {
			ref = ObjectRef{ID: id}
		}
		out = append(out, ref)
	}
	return out
}

// --- The payment record (#759) ----------------------------------------

// paidTapsFrom turns payTapOthersCostLocked's snapshot into the
// payment record's entries: which object was tapped, and its power as
// it was tapped.
//
// The power is the FALLBACK, not the answer — see PaidTap. It is kept
// because the object may leave the battlefield by a route that never
// reaches battlefieldExitLocked (a player leaving the game takes their
// permanents with them, CR 800.4a), and then the power it was tapped
// with is the best last-known value the engine has.
//
// The cards must be the as-tapped snapshot, read with a fresh layer
// cache — ActivateCatalogAbility recomputes at the top of the
// activation, and nothing between there and the payment changes a
// characteristic.
func paidTapsFrom(cards []Card) []PaidTap {
	if len(cards) == 0 {
		return nil
	}
	out := make([]PaidTap, 0, len(cards))
	for _, c := range cards {
		out = append(out, PaidTap{ID: c.InstanceID, Epoch: c.ObjectEpoch, Power: c.PowerForComparison(), StationPower: c.CountedPower(CostPowerStation), StationAnyPower: c.CountedPower(CostPowerStationAny)})
	}
	return out
}

// freezePaidTapsOnExitLocked is the CR 608.2h half of the record:
// as a permanent leaves the battlefield, every stack item whose
// payment tapped THAT object has its power rewritten to the power the
// object has right now — its last-known power — and is marked Left,
// so the resolution reads the number instead of looking for a
// creature that is gone (or, worse, finding the new object a recast
// made under the same instance ID).
//
// Called from battlefieldExitLocked, the one place every battlefield
// exit passes through, with the card still on the battlefield — so
// its layer cache and its counters are still the ones it had. That is
// the same moment, and the same Effective() read, as the CR 603.10
// snapshot the leave-the-battlefield triggers are judged on.
//
// The stack is a handful of items and almost none of them carry a
// tap record, so the walk costs nothing on the common exit.
//
// Caller must hold g.mu in write mode.
func (g *Game) freezePaidTapsOnExitLocked(cardID uuid.UUID) {
	if len(g.StackMeta) == 0 {
		return
	}
	c := findBattlefieldCard(g, cardID)
	if c == nil {
		return
	}
	for _, item := range g.StackMeta {
		if item == nil {
			continue
		}
		for i := range item.Paid.TappedOthers {
			t := &item.Paid.TappedOthers[i]
			if t.ID != cardID || t.Left || t.Epoch != c.ObjectEpoch {
				continue
			}
			t.Power = c.PowerForComparison()
			t.StationPower = c.CountedPower(CostPowerStation)
			t.StationAnyPower = c.CountedPower(CostPowerStationAny)
			t.Left = true
		}
		// A Chosen behold's permanent (chosen_cost.go) is frozen the same way.
		for i := range item.Paid.Chosen {
			t := &item.Paid.Chosen[i]
			if t.ID != cardID || t.Left || t.Epoch != c.ObjectEpoch {
				continue
			}
			t.Power = c.PowerForComparison()
			t.Left = true
		}
	}
}

// PaidTapPowerForEffect is the power a resolving effect reads for a
// permanent its cost tapped (#759) — station's "charge counters equal
// to the tapped creature's power" (CR 702.184a).
//
// CR 608.2h, and the Edge of Eternities release notes on station:
// the tapped creature's power AS THE ABILITY RESOLVES if it is still
// on the battlefield as the same object, and its power as it last
// existed there if it is not. The first half is a live read; the
// second is the number freezePaidTapsOnExitLocked wrote as it left.
//
// NOT clamped. A negative power is a real answer and the reader
// decides what it means — for station, "no charge counters are put
// onto or removed from" the permanent.
//
// Caller must hold g.mu in write mode (the live half may recompute
// the layer cache).
func (g *Game) PaidTapPowerForEffect(t PaidTap) int {
	if t.Left {
		return t.Power
	}
	g.RecomputeLayersIfStaleLocked()
	if c := findBattlefieldCard(g, t.ID); c != nil && c.ObjectEpoch == t.Epoch {
		return c.PowerForComparison()
	}
	// Gone by a route that never reached the exit choke point. The
	// power it was tapped with is the last value the engine saw.
	return t.Power
}

// PaidTapStationPowerForEffect is PaidTapPowerForEffect for the station
// ability of a Spacecraft (CR 702.184a and c): the power the tapped
// creature counts for when it stations one, which a CostPowerStation
// rule changes ("Sulu stations Spacecraft ... as though his power were
// tripled"). Live while the object is still on the battlefield, its
// last-known count once it has left (CR 608.2h). Without such a rule it
// is the plain power, clamped at zero, which station treats as the
// unclamped power: zero or less puts nothing on.
//
// Caller must hold g.mu in write mode.
func (g *Game) PaidTapStationPowerForEffect(t PaidTap) int {
	if !t.Left {
		g.RecomputeLayersIfStaleLocked()
		if c := findBattlefieldCard(g, t.ID); c != nil && c.ObjectEpoch == t.Epoch {
			return c.CountedPower(CostPowerStation)
		}
	}
	if t.StationPower != 0 {
		return t.StationPower
	}
	return t.Power
}

// PaidTapStationAnyPowerForEffect is PaidTapStationPowerForEffect for the
// station ability of any permanent that is not a Spacecraft (a Planet,
// CR 702.184c): the power the tapped creature counts for when it stations
// one, which a CostPowerStationAny rule changes (Tapestry Warden's
// toughness). Live while the object is still on the battlefield, its
// last-known count once it has left (CR 608.2h), and the plain power
// without such a rule.
//
// Caller must hold g.mu in write mode.
func (g *Game) PaidTapStationAnyPowerForEffect(t PaidTap) int {
	if !t.Left {
		g.RecomputeLayersIfStaleLocked()
		if c := findBattlefieldCard(g, t.ID); c != nil && c.ObjectEpoch == t.Epoch {
			return c.CountedPower(CostPowerStationAny)
		}
	}
	if t.StationAnyPower != 0 {
		return t.StationAnyPower
	}
	return t.Power
}
