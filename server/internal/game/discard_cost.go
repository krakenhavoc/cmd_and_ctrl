package game

import (
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"
)

// discard_cost.go — #660: discarding as part of an activated
// ability's cost (CR 602.2b), the component `AbilityCost` was
// missing.
//
// Two shapes, because the cards print two (ADR 0062 Decision 2):
//
//   - AbilityCost.DiscardSelf — cycling's "Discard this card"
//     (CR 702.29a). No chooser, no options, no wire payload; the
//     source IS the payment.
//   - AbilityCost.DiscardCards — "Discard a card" (Cryptbreaker),
//     "Discard a creature card" (Fauna Shaman, Survival of the
//     Fittest, Tortured Existence). The activator names the cards at
//     announce. Its `Hand` form (#1600) is "Discard your hand"
//     (Lion's Eye Diamond, Null Brooch): every card, nothing named.
//
// Both pay through discardCardsLocked with DiscardCauseCost, the ONE
// discard path (#799) with the cause #856 gave it. That is what makes
// a cycled card visible to Marauding Mako, to the CR 614 replacement
// window (#853) and to a future madness — without any of them
// learning that costs exist — and it is what makes CR 601.2h's
// indivisible step a bit on the event (MustSettleNow) rather than a
// policy repeated at each cost site.

// DiscardCost is the general "discard N cards" component of an
// activated ability's cost.
type DiscardCost struct {
	// N is how many cards the clause demands. At least one;
	// effects.Register refuses a zero or negative count, because a
	// component that costs nothing is a card-file mistake rather
	// than a free ability. The one exception is the Hand form below,
	// whose count is the hand and whose N is always 0.
	N int

	// Label is the clause as printed, without the verb — "a creature
	// card", "two cards". Shown in the client's picker so the prompt
	// reads like the card rather than like a schema, exactly as
	// SacrificeOther's spec label does.
	Label string

	// Match is the clause's predicate. Nil matches any card in hand
	// ("Discard a card").
	//
	// A func(Card) bool rather than a *TargetSpec: TargetSpec's
	// predicates and specMatchLocked are written against permanents
	// on the battlefield, and paying a cost does not target anyway
	// (CR 601.2h). This is the shape SearchLibrarySpec already uses
	// for the same question one zone over.
	//
	// READ-ONLY, and it runs under g.mu. It sees the card as it
	// sits in the hand: printed characteristics, no layers (a card
	// in a hand has none).
	Match func(Card) bool

	// SameNameAsLegendaryPermanent is the board half of "Discard a
	// legendary card with the same name as a legendary permanent you
	// control" (#4487; Key to the Side-Door): the discarded card must
	// share a name with a legendary permanent the activator controls
	// as the cost is announced and paid.
	//
	// It is DATA, not a second predicate. Match is a func(Card) bool
	// with no *Game, and a func(*Game, ...) beside it would be a new
	// route from Game to a func (closure_fields.txt only lets those
	// fall). The one question a printed card asks of the board is
	// "does this activator control a legendary permanent named like
	// this card", so the engine answers it
	// (discardClauseAcceptsLocked) and the card file only says so.
	//
	// It narrows, and is read beside Match: "a legendary card" stays in
	// Match, so the clause is both. Every reader goes through
	// DiscardCostOptionsForEffect (the view, the legal enumerator) or
	// validateDiscardCostLocked (the activation), which is what keeps
	// the cards offered and the cards accepted the same set.
	//
	// The names compared are the hand card's own (both halves of a
	// split card, CR 709.4) against each permanent's effective name,
	// so a copy of the legend or a transformed face counts as the name
	// it has now (CR 201.2). A face-down permanent has no name
	// (CR 708.2a). Random, Hand and ManaValueX are meaningless beside
	// it, and Register refuses them.
	SameNameAsLegendaryPermanent bool

	// DifferentNames is the set rule of "Discard three cards with
	// different names" (#4896; Ormos, Archive Keeper): no two of the
	// discarded cards may share a name. Like the board clause above it is
	// DATA, read by the engine, so it adds no route from Game to a func
	// (closure_fields.txt).
	//
	// It is read strictly, as a cost reads the sacrifice clause's twin
	// (#3940): CR 201.2b, objects "have different names only if each of
	// them has at least one name and no two objects in that group have a
	// name in common". So a card with no name is never a candidate
	// (discardClauseAcceptsLocked), and a split card's two names both
	// count (CR 709.4, 201.2a): Fire // Ice and Fire share one.
	//
	// Its readers are the per-card ones (the view and the enumerator's
	// candidates, through DiscardCostOptionsForEffect), the set check in
	// validateDiscardCostLocked (DiscardNamesDiffer), and the
	// enumerator's one payment (DiscardDifferentNamesPaymentForEffect),
	// so what is offered and what is accepted cannot drift. Register
	// allows it only on an activated ability's fixed count of two or more:
	// Random, Hand, CountFromX, ManaValueX and the board clause are
	// refused beside it, and so is a mana ability. Build it with
	// effects.DiscardNDifferentNames.
	DifferentNames bool

	// SameName is the set rule of "Discard two nonland cards with the
	// same name" (#6264; Sphinx of the Chimes): every discarded card
	// shares a name with the others (CR 201.2a: "at least one name in
	// common"; a card with no name has the same name as nothing). It is
	// DifferentNames' mirror, DATA read by the engine at the same three
	// places: the per-card candidates (a nameless card is never one), the
	// set check in validateDiscardCostLocked (DiscardNamesShared), and the
	// enumerator's one payment (DiscardSameNamePaymentForEffect). Register
	// allows it only where DifferentNames is allowed, and never beside it.
	// Build it with effects.DiscardNWithTheSameName.
	SameName bool

	// Random is "Discard N cards at random" (ADR 0109 §7, owner
	// decision 3; CR 701.9b) — Pyromancy, Mage il-Vec, Meteor Storm's
	// two. The activator chooses nothing: the engine draws the cards
	// from the game's keyed random source when the cost is paid, after
	// every other cost (CR 601.2h), and records them on
	// PaidCost.Discarded beside any other discard, so "the discarded
	// card" (Pyromancy, Stormscale Anarch) reads them (ADR 0109 §8).
	//
	// A random clause takes no `discard_ids` and stamps no options;
	// the client shows a confirm rather than a picker. Every printed
	// clause discards "a card" or "two cards", so effects.Register
	// refuses one with a Match, and refuses it on a mana ability,
	// which no printed card has. See library_cost.go.
	Random bool

	// Hand is "Discard your hand" (#1600, ADR 0020's 2026-10-02
	// amendment) — Lion's Eye Diamond's and Diamond Lion's mana
	// abilities, Null Brooch's and Slate of Ancestry's CR 602 ones.
	// The clause names EVERY card in the activator's hand, so:
	//
	//   - N is 0 and is never read. The count is whatever the hand
	//     holds when the cost is paid, and zero is a legal payment
	//     (CR 118.3: a cost is unpayable only when the resources to
	//     pay it fully are missing, and discarding every card of an
	//     empty hand is paying it fully).
	//   - there is no choice, so no `discard_ids`, no options stamped
	//     on the view and no picker: validateDiscardCostLocked reads
	//     the hand itself, and refuses ids sent for it.
	//   - Match and Random are meaningless beside it, and
	//     effects.Register refuses either, as it refuses a hand clause
	//     beside any other component that would spend a hand card
	//     (the hand is gone; CR 118.3 makes such a cost unpayable).
	//
	// The cards still leave through the ONE discard door with
	// DiscardCauseCost, so EventDiscardCard fires per card, the CR 614
	// window runs over every exit (madness), and they are recorded on
	// PaidCost.Discarded like any other cost discard.
	//
	// Build it with effects.DiscardYourHand, never by hand.
	Hand bool

	// LastDrawn is "Discard the last card you drew this turn" (#6217,
	// Jandor's Ring): the one card the clause accepts is the last card
	// the activator drew this turn (Game.DrawnThisTurn), and only while it
	// is still in their hand. A player who drew nothing this turn, or whose
	// last drawn card has left their hand, can't pay it (CR 118.3). N is 1.
	// Plain data, additive.
	LastDrawn bool

	// CountFromX is "Discard X cards" (#2527, ADR 0113's 2026-10-07
	// amendment) — Gix, Yawgmoth Praetor's "{4}{B}{B}{B}, Discard X
	// cards". The discard twin of a CountFromX sacrifice clause
	// (SacrificeX, ADR 0100) and of "Tap X untapped" (TapXUntapped):
	//
	//   - the count IS the X announced at CR 602.2b, so N is 0 and is
	//     never read, and the activator names exactly that many cards
	//     in `discard_ids`; the effect reads the same number with
	//     ctx.X(). There is no {X} symbol and so no extra mana demand,
	//     which is why Register refuses a cost that ALSO has {X} in its
	//     mana component, or sacrifices or taps X: one announced
	//     number cannot pay two clauses.
	//   - Match narrows which cards may be discarded ("X creature
	//     cards"), as it does for a fixed count. Random and Hand are
	//     meaningless beside it, and Register refuses both.
	//   - X may be zero: discarding no cards is paying "X cards" at
	//     X=0 (CR 107.3a), exactly as a cost with an {X} in it may be
	//     paid at zero. A card that prints a floor sets AbilityCost.MinX.
	//
	// An ACTIVATED ability only. A mana ability has no stack item to
	// carry the announced X (CR 605.3b) and a cast's additional cost
	// has its own fixed-width plan, so Register refuses the component
	// on both. Build it with effects.DiscardX, never by hand.
	CountFromX bool

	// ManaValueX is "Discard a card with mana value X" (#2190, ADR
	// 0113's 2026-10-07 amendment) — Kozilek, the Great Distortion's
	// "Discard a card with mana value X: Counter target spell with mana
	// value X." X is the number the activator announces with the
	// activation (CR 602.2b), and here it is not paid for: it is the
	// mana value the discarded card must have. The effect and the target
	// clause read the same number (the clause bounds itself with
	// TargetSpec.WithManaValueEqualsX; the effect may read ctx.X()).
	//
	//   - N is 1, set by effects.DiscardCardWithManaValueX. One card is
	//     named in `discard_ids`; the engine refuses an activation whose
	//     card does not have exactly the announced X as its mana value
	//     (a card in a hand has no {X} to count: CR 202.3e is a stack
	//     rule, so {X} is zero there) or whose cost it cannot read (a
	//     joined split-card cost), with nothing paid.
	//   - Match, Random, Hand and CountFromX are meaningless beside it,
	//     and Register refuses them.
	//   - Because X is announced rather than paid, the client does not
	//     ask for it: the card picked IS the announcement, so it sends
	//     that card's mana value as x_value and narrows the target clause
	//     by it. The enumerator offers one move per distinct mana value
	//     in the hand.
	//
	// An ACTIVATED ability only, for the reason CountFromX gives: a mana
	// ability has no stack item to carry the announced X (CR 605.3b).
	ManaValueX bool
}

// DiscardCountFromX reports the "Discard X cards" form. Nil-safe.
func DiscardCountFromX(d *DiscardCost) bool {
	return d != nil && d.CountFromX
}

// DiscardManaValueX reports the "Discard a card with mana value X"
// form. Nil-safe.
func DiscardManaValueX(d *DiscardCost) bool {
	return d != nil && d.ManaValueX
}

// DiscardsHand reports whether this is the "Discard your hand" form.
// Nil-safe.
func (d *DiscardCost) DiscardsHand() bool {
	return d != nil && d.Hand
}

// Matches reports whether `c` could pay this clause. Nil-safe on the
// predicate: a clause with no predicate takes any card. A random
// clause is never paid with a named card, so it matches none, and
// neither does a "Discard your hand" clause (#1600): it names no card,
// it takes them all.
func (d *DiscardCost) Matches(c Card) bool {
	if d == nil || d.Random || d.Hand {
		return false
	}
	if d.ManaValueX {
		// A card whose cost the engine cannot read (a joined split-card
		// cost) has no mana value to announce, so it cannot pay.
		_, ok := c.ParsedManaValue()
		return ok
	}
	if d.Match == nil {
		return true
	}
	return d.Match(c)
}

// discardClauseAcceptsLocked is Matches plus the clauses that read the
// board (#4487): whether `c`, a card in `playerID`'s hand, could pay `d`
// right now. The only two readers of a clause's per-card verdict,
// DiscardCostOptionsForEffect and validateDiscardCostLocked, both call
// it, so what is offered and what is accepted cannot drift.
//
// Caller must hold g.mu.
func (g *Game) discardClauseAcceptsLocked(playerID uuid.UUID, d *DiscardCost, c Card) bool {
	if !d.Matches(c) {
		return false
	}
	// #6217: "Discard the last card you drew this turn" (Jandor's Ring)
	// takes that card and no other, and only while it is in hand.
	if d.LastDrawn && !g.isLastDrawnThisTurnLocked(playerID, c.InstanceID) {
		return false
	}
	// #4896: CR 201.2b — a card with no name can never be one of a set
	// "with different names".
	if (d.DifferentNames || d.SameName) && len(discardNameKeys(c)) == 0 {
		return false
	}
	if !d.SameNameAsLegendaryPermanent {
		return true
	}
	return g.controlsLegendaryNamedLikeLocked(playerID, c)
}

// DiscardCostDifferentNames reports the "with different names" set rule
// (#4896). Nil-safe.
func DiscardCostDifferentNames(d *DiscardCost) bool {
	return d != nil && d.DifferentNames
}

// DiscardCostSameName reports the "with the same name" set rule (#6264).
// Nil-safe.
func DiscardCostSameName(d *DiscardCost) bool {
	return d != nil && d.SameName
}

// DiscardNamesShared is "with the same name" over a set of cards in a
// hand (CR 201.2a): one name every card has, so a split card shares a
// name with a card named like either half. False for a card with no name
// and for an empty set.
func DiscardNamesShared(cards []Card) bool {
	if len(cards) == 0 {
		return false
	}
	// S11-14: with an object that has a name set, "the same name" is a
	// name every card has (CR 201.2a), which the pairwise reader answers
	// for the set's members once some spelled name is common to the rest.
	if anyNameSet(cards) {
		return discardNamesSharedWithSets(cards)
	}
	common := map[string]bool{}
	for _, k := range discardNameKeys(cards[0]) {
		common[k] = true
	}
	for _, c := range cards[1:] {
		next := map[string]bool{}
		for _, k := range discardNameKeys(c) {
			if common[k] {
				next[k] = true
			}
		}
		common = next
	}
	return len(common) > 0
}

// DiscardSameNamePaymentForEffect is the one payment of a "Discard N
// cards with the same name" clause (#6264): N of `ordered` (the
// candidates, in the order the caller prefers to lose them) that share a
// name, or nil when no name is held N times and the cost cannot be paid
// (CR 118.3). Of the names held often enough, the one whose Nth card
// comes earliest in `ordered` is paid with, its first N cards in order.
//
// Caller must hold g.mu (read or write).
func (g *Game) DiscardSameNamePaymentForEffect(playerID uuid.UUID, cost *DiscardCost, ordered []uuid.UUID) []uuid.UUID {
	if cost == nil || !cost.SameName || cost.N < 1 {
		return nil
	}
	p := g.playerByIDLocked(playerID)
	if p == nil {
		return nil
	}
	groups := map[string][]uuid.UUID{}
	for _, id := range ordered {
		c := g.findHandCardLocked(p, id)
		if c == nil {
			continue
		}
		for _, k := range discardNameKeys(*c) {
			groups[k] = append(groups[k], id)
			if len(groups[k]) == cost.N {
				return append([]uuid.UUID(nil), groups[k]...)
			}
		}
	}
	return nil
}

// discardNameKeys is every name `c` has (NamesOf: both halves of a split
// card, CR 709.4), compared case-insensitively with surrounding space
// trimmed, the comparison CardNamesDiffer makes for an outside pick.
// Empty names are dropped, so a nameless card has no keys.
func discardNameKeys(c Card) []string {
	names := NamesOf(c)
	out := make([]string, 0, len(names))
	for _, n := range names {
		if k := strings.ToLower(strings.TrimSpace(n)); k != "" {
			out = append(out, k)
		}
	}
	return out
}

// DiscardNamesDiffer is "with different names" over a set of cards in a
// hand, read strictly (CR 201.2b): every card has at least one name and no
// two cards have a name in common (CR 201.2a), so a split card shares a
// name with a card named like either half. CardNamesDiffer, an outside
// pick's check, is the lenient sibling: a card there with no name
// conflicts with nothing.
func DiscardNamesDiffer(cards []Card) bool {
	if anyNameSet(cards) {
		return NamesAllDiffer(cards) // S11-14
	}
	seen := make(map[string]bool, len(cards))
	for _, c := range cards {
		keys := discardNameKeys(c)
		if len(keys) == 0 {
			return false
		}
		for _, k := range keys {
			if seen[k] {
				return false
			}
		}
		for _, k := range keys {
			seen[k] = true
		}
	}
	return true
}

// DiscardDifferentNamesPaymentForEffect is the one payment of a "Discard N
// cards with different names" clause (#4896): N of `ordered` (the
// candidates, in the order the caller prefers to lose them) whose names
// differ, or nil when the hand holds no such set and the cost cannot be
// paid (CR 118.3).
//
// Cards with one name each are interchangeable under the rule, so the
// first of each name in order is the payment, as
// SacrificeDifferentPaymentForEffect takes it. A split card has two names,
// and taking it first can block a set that exists (Fire // Ice, Fire,
// Ice, for two), so the walk backtracks: it keeps the earliest cards it
// can and gives one up only when no set can be finished with it. N is a
// printed count and the hand is a hand, so the search stays small.
//
// Caller must hold g.mu (read or write).
func (g *Game) DiscardDifferentNamesPaymentForEffect(playerID uuid.UUID, cost *DiscardCost, ordered []uuid.UUID) []uuid.UUID {
	if cost == nil || !cost.DifferentNames || cost.N < 1 {
		return nil
	}
	p := g.playerByIDLocked(playerID)
	if p == nil {
		return nil
	}
	keys := make([][]string, 0, len(ordered))
	ids := make([]uuid.UUID, 0, len(ordered))
	for _, id := range ordered {
		c := g.findHandCardLocked(p, id)
		if c == nil {
			continue
		}
		k := discardNameKeys(*c)
		if len(k) == 0 {
			continue
		}
		keys = append(keys, k)
		ids = append(ids, id)
	}
	held := map[string]bool{}
	picked := make([]uuid.UUID, 0, cost.N)
	var walk func(from int) bool
	walk = func(from int) bool {
		if len(picked) == cost.N {
			return true
		}
		for i := from; i < len(ids) && len(ids)-i >= cost.N-len(picked); i++ {
			clash := false
			for _, k := range keys[i] {
				if held[k] {
					clash = true
					break
				}
			}
			if clash {
				continue
			}
			for _, k := range keys[i] {
				held[k] = true
			}
			picked = append(picked, ids[i])
			if walk(i + 1) {
				return true
			}
			picked = picked[:len(picked)-1]
			for _, k := range keys[i] {
				delete(held, k)
			}
		}
		return false
	}
	if !walk(0) {
		return nil
	}
	return picked
}

// controlsLegendaryNamedLikeLocked reports whether `playerID` controls a
// legendary permanent whose name is one of `c`'s names (CR 201.2). The
// permanent's legendary supertype and name are the effective ones, after
// continuous effects, as the legend rule (CR 704.5j) reads them.
//
// Caller must hold g.mu.
func (g *Game) controlsLegendaryNamedLikeLocked(playerID uuid.UUID, c Card) bool {
	names := NamesOf(c)
	if len(names) == 0 {
		return false
	}
	for _, perm := range g.Battlefield.Cards {
		if perm.Controller != playerID || !perm.IsLegendary() {
			continue
		}
		for _, n := range names {
			if PermanentHasName(perm, n) {
				return true
			}
		}
	}
	return false
}

// DiscardCostOptionsForEffect lists the cards in `playerID`'s hand
// that could pay `cost` right now, in hand order, excluding `sourceID`
// when the source is itself a card in that hand (an ability activated
// from hand cannot pay for itself twice — cycling's "Discard this
// card" is the separate DiscardSelf component).
//
// The view stamps it so the client can skip its picker when the hand
// holds exactly N payable cards, and the legal enumerator solves its
// payment out of it, so the set the bot pays from and the set the
// engine accepts are computed once.
//
// CALLER MUST ALREADY HOLD g.mu (read or write), exactly like
// CounterCostOptionsForEffect next door: both of its callers — the
// view's assembly pass and the legal enumerator — run inside one.
func (g *Game) DiscardCostOptionsForEffect(playerID, sourceID uuid.UUID, cost *DiscardCost) []uuid.UUID {
	// A random clause and a "Discard your hand" clause (#1600) offer
	// nothing to pick: the engine chooses the cards in both.
	if cost == nil || (cost.N <= 0 && !cost.CountFromX) || cost.Random || cost.Hand {
		return nil
	}
	p := g.playerByIDLocked(playerID)
	if p == nil || p.Hand == nil || cost == nil {
		return nil
	}
	// The clause's words read as its source's text says them
	// (costTextLocked, #3984): Slumbering Tora's "a Spirit or Arcane
	// card" under an Artificial Evolution names the new type.
	text := g.costTextLocked(sourceID)
	var out []uuid.UUID
	for i := range p.Hand.Cards {
		c := p.Hand.Cards[i]
		if c.InstanceID == sourceID {
			continue
		}
		if !g.discardClauseAcceptsLocked(playerID, cost, lendCostText(text, c)) {
			continue
		}
		out = append(out, c.InstanceID)
	}
	return out
}

// validateDiscardCostLocked resolves the DiscardSelf and DiscardCards
// components into the concrete list of cards to discard, without
// moving anything — the validate-all-then-pay discipline the rest of
// ActivateCatalogAbility uses, so a rejected activation never leaves a
// half-paid cost behind.
//
// What it enforces:
//
//   - DiscardSelf requires the source to be IN A HAND. It is the
//     cycling component, and cycling functions from hand only; a
//     "discard this" cost on a battlefield ability would have nothing
//     to discard. srcZone is the zone the activation was validated
//     against, so this is a free check rather than a second lookup.
//   - Exactly cost.N ids for a DiscardCards clause (the announced X
//     for a CountFromX clause, #2527), each distinct, each in the
//     activator's hand, each matching the clause, and none of them
//     the source of a hand activation; and, for a "with different
//     names" clause (#4896), no two of them sharing a name.
//   - No ids for a "Discard your hand" clause (#1600): the answer is
//     the whole hand, read here, and an empty hand is a payment of
//     nothing rather than a refusal.
//   - Ids arriving for a cost with no discard component are rejected
//     rather than ignored, exactly as an unexpected sacrifice_ids is:
//     a client that sends them is confused about which ability it is
//     firing, and dropping the field silently hides that.
//
// Caller must hold g.mu.
func (g *Game) validateDiscardCostLocked(playerID, sourceID uuid.UUID, srcZone ZoneKind, cost AbilityCost, chosen []uuid.UUID, x int) ([]uuid.UUID, error) {
	var out []uuid.UUID
	if cost.DiscardSelf {
		if srcZone != ZoneHand {
			return nil, ErrActivationZoneNotAllowed
		}
		out = append(out, sourceID)
	}
	// ADR 0109 §7: a random clause names nothing — the engine draws
	// its cards (randomDiscardsLocked) — so ids for it are refused as
	// ids for no clause are.
	if cost.DiscardCards == nil || cost.DiscardCards.Random {
		if len(chosen) > 0 {
			return nil, ErrInvalidParam
		}
		return out, nil
	}
	p := g.playerByIDLocked(playerID)
	if p == nil {
		return nil, ErrPlayerNotFound
	}
	// #1600: "Discard your hand" names nothing either, for the
	// opposite reason — it takes every card, so there is nothing to
	// choose and ids for it are refused as a random clause's are.
	// Every card in the hand as it stands now, in hand order, and
	// none at all for an empty hand (CR 118.3: zero cards is the whole
	// of an empty hand, so the cost is paid in full).
	//
	// The source is skipped when the ability is activated from a hand
	// — it is either being paid by DiscardSelf already (above, so it
	// is not named twice) or not a card this clause can see. No
	// printed card has either combination; the skip keeps the list a
	// set of distinct cards whatever a card file declares.
	if cost.DiscardCards.Hand {
		if len(chosen) > 0 {
			return nil, ErrInvalidParam
		}
		if p.Hand == nil {
			return out, nil
		}
		for i := range p.Hand.Cards {
			id := p.Hand.Cards[i].InstanceID
			if srcZone == ZoneHand && id == sourceID {
				continue
			}
			out = append(out, id)
		}
		return out, nil
	}
	want := cost.DiscardCards.N
	if cost.DiscardCards.CountFromX {
		// #2527: the count is the announced X. A negative X never
		// reaches here (the announce path refuses it first), so the
		// comparison is a plain length check.
		want = x
	}
	if len(chosen) != want {
		return nil, ErrInvalidParam
	}
	seen := make(map[uuid.UUID]bool, len(chosen))
	var named []Card
	for _, id := range chosen {
		// One card pays one discard. Naming it twice would let a
		// single card pay "Discard two cards".
		if seen[id] {
			return nil, ErrInvalidParam
		}
		seen[id] = true
		// A hand activation's source is already being paid, or is
		// not payable at all; either way it is not a legal pick here.
		if cost.DiscardSelf && id == sourceID {
			return nil, ErrInvalidParam
		}
		if srcZone == ZoneHand && id == sourceID {
			return nil, ErrInvalidParam
		}
		if !p.Hand.Contains(id) {
			return nil, ErrCardNotFound
		}
		c := g.findHandCardLocked(p, id)
		if c == nil || !g.discardClauseAcceptsLocked(playerID, cost.DiscardCards, lendCostText(g.costTextLocked(sourceID), *c)) {
			return nil, ErrInvalidParam
		}
		// #2190: "Discard a card with mana value X" — the card's mana
		// value IS the announcement, so a card of any other value is
		// the client announcing one number and discarding another.
		if cost.DiscardCards.ManaValueX {
			if mv, ok := c.ParsedManaValue(); !ok || mv != x {
				return nil, ErrInvalidParam
			}
		}
		named = append(named, *c)
	}
	// #4896: "with different names" is a rule over the whole set, so it
	// is checked once every card has been found (CR 201.2b).
	if cost.DiscardCards.DifferentNames && !DiscardNamesDiffer(named) {
		return nil, errDiscardNamesRepeat
	}
	// #6264: "with the same name", the mirror rule (CR 201.2a).
	if cost.DiscardCards.SameName && !DiscardNamesShared(named) {
		return nil, errDiscardNamesDiffer
	}
	return append(out, chosen...), nil
}

// errDiscardNamesRepeat is the refusal of a "with different names"
// discard whose cards share a name (#4896). It wraps ErrInvalidParam, as
// every other refusal of a discard pick does, and says the rule.
var errDiscardNamesRepeat = fmt.Errorf("%w: the cards you discard must have different names", ErrInvalidParam)

// errDiscardNamesDiffer is the refusal of a "with the same name" discard
// whose cards don't share one (#6264).
var errDiscardNamesDiffer = fmt.Errorf("%w: the cards you discard must have the same name", ErrInvalidParam)

// findHandCardLocked returns the card with `id` in `p`'s hand, or nil.
// Caller must hold g.mu.
func (g *Game) findHandCardLocked(p *Player, id uuid.UUID) *Card {
	if p == nil || p.Hand == nil {
		return nil
	}
	for i := range p.Hand.Cards {
		if p.Hand.Cards[i].InstanceID == id {
			return &p.Hand.Cards[i]
		}
	}
	return nil
}

// payAbilityDiscardsLocked pays the discard components and, for a
// cycling ability, emits EventCycle (CR 702.29b — activating a
// cycling ability IS cycling the card).
//
// Order matters and is the reverse of what reads naturally: the
// DISCARD happens first, then the cycle event. CR 702.29c says "when
// you cycle this card" triggers see the card in the zone it ended up
// in, which is the graveyard, so emitting the event before the move
// would show every watcher a card still in its owner's hand.
//
// EventCycle carries the cycled card on both Source and CardID —
// Source because the cycling ability is what emitted it, CardID
// because "that card" is what a watcher asks about — matching the
// convention EventDiscardCard and EventCast already use. Amount is the
// X the cycling cost was announced with (0 for a cycling cost with no
// {X}): Shark Typhoon's "when you cycle this card, create an X/X"
// reads it, as a separate trigger and not as part of the ability.
//
// Caller must hold g.mu.
func (g *Game) payAbilityDiscardsLocked(playerID, sourceID uuid.UUID, ab ActivatedAbilityShape, cards []uuid.UUID, answers map[uuid.UUID]bool, xValue int) error {
	if len(cards) > 0 {
		if err := g.discardCardsLocked(playerID, cards, discardOptions{
			cause:            DiscardCauseCost,
			source:           sourceID,
			commanderAnswers: answers,
		}); err != nil {
			return err
		}
	}
	if !ab.Cycling {
		return nil
	}
	if xValue < 0 {
		xValue = 0
	}
	g.EmitEvent(Event{
		Kind:   EventCycle,
		Actor:  playerID,
		Source: sourceID,
		CardID: sourceID,
		Amount: xValue,
	})
	return nil
}

// anyNameSet reports whether some card in the group has a name set (all
// card names, S11-14).
func anyNameSet(cards []Card) bool {
	for i := range cards {
		if nameSetsOf(cards[i]).any() {
			return true
		}
	}
	return false
}

// discardNamesSharedWithSets is DiscardNamesShared for a group with a
// name-set member (S11-14): the spelled-name members have one name in
// common, and every name-set member has it too; or every member has a name
// set and the sets meet.
func discardNamesSharedWithSets(cards []Card) bool {
	var spelled []Card
	var sets []Card
	for _, c := range cards {
		if nameSetsOf(c).any() {
			sets = append(sets, c)
		} else {
			spelled = append(spelled, c)
		}
	}
	if len(spelled) == 0 {
		for i := 1; i < len(sets); i++ {
			if !NamesShared(sets[0], sets[i]) {
				return false
			}
		}
		return true
	}
	for _, n := range NamesOf(spelled[0]) {
		ok := strings.TrimSpace(n) != ""
		for _, c := range spelled[1:] {
			if !ok || !slices.Contains(discardNameKeys(c), strings.ToLower(strings.TrimSpace(n))) {
				ok = false
				break
			}
		}
		for _, c := range sets {
			if !ok {
				break
			}
			ok = nameSetsOf(c).has(n)
		}
		if ok {
			return true
		}
	}
	return false
}
