package game

import (
	"sort"

	"github.com/google/uuid"
)

// counter_cost.go — #625, then #789, then #943: counters as part of
// paying a cost (CR 602.2b / 118.3).
//
// #625 made "remove N counters" a component of an ACTIVATED
// ability's cost, in three printed shapes. #789 and #943 finish the
// seam, and the shapes they add are not new components — they are
// more answers to the one question the component already asks,
// "which counters come off, and from where":
//
//	self       "Remove a gold counter from this artifact"   From == nil
//	other      "remove a loyalty counter from a planeswalker you control"
//	any kind   "Remove a counter from a creature you control"  Counter == ""
//	variable   "Remove any number of storage counters from this land"  Variable
//	among      "Remove two +1/+1 counters from among artifacts you control"  Among
//	any-kind
//	among      "Remove three counters from among other artifacts,
//	           creatures, and planeswalkers you control"  Counter == "" && Among
//	any kinds
//	off self   "Remove two counters from Ghost-Spider"
//	                                     Counter == "" && Among && From == nil
//
// The sixth is #943's: Tekuthal, Inquiry Dominus removes three
// counters of WHATEVER kinds happen to be there, so the payment names
// a kind per permanent as well as a count. It is the among form with the kind question asked
// once per part instead of once per payment — not a sixth component.
//
// #3987 adds the any-kind among form's self case: Ghost-Spider, Gnarlbark
// Elm, Loch Mare and Reaping Willow remove two counters of whatever kinds
// they hold from THEMSELVES, so the payment splits across the source's
// kinds rather than across permanents. It is the among payment with the
// source as its one candidate, every part naming the source.
//
// One type, one validator, one candidate walk, one client picker and
// one enumerator arm cover all seven. The alternative — a sibling
// type per shape — was rejected in the ADR 0020 addendum: four
// validators that must agree about "you control it and it is not
// targeted" is four chances to disagree, and #544's lesson is that
// the enumerator and the engine disagreeing is the expensive bug.
//
// #789 also adds the other direction, a cost that ADDS a counter
// (Devoted Druid's "Put a -1/-1 counter on this creature"), as
// AbilityCost.AddCounter. Adding is genuinely a different operation
// — nothing is chosen, and CR 118.3's "you can't pay what you can't
// pay" bites on a prohibition rather than on a supply — so it is its
// own small type rather than a sixth answer here.
//
// Both halves share one rule with the loyalty cost that predates
// them: a counter-doubling replacement applies only to a counter
// placed by an EFFECT (CR 614.16), so neither the
// removal nor the placement is a replaceable event. Doubling Season
// does nothing to a Devoted Druid's -1/-1, and Vorinclex does
// nothing to a Vivid land's charge counter.

// CounterRemovalCost is the "remove N counters" component of an
// ability's cost. It is declared on an activated ability
// (AbilityCost.RemoveCounters) and, since #789, on a mana ability
// (ManaAbilityShape.RemoveCounters) — ONE type with two owners, so
// that Vivid Creek and Heart of Kiran are validated, enumerated,
// priced and rendered by the same code.
type CounterRemovalCost struct {
	// Counter is the kind removed ("loyalty", "+1/+1", "charge",
	// "storage"). Empty means "a counter" of ANY kind, and the
	// activator names the kind at announce alongside the permanent
	// (Fain, the Broker).
	//
	// An any-kind cost from ONE permanent removes N counters of the
	// one kind chosen, and effects.Register refuses N > 1 for it: a
	// single kind choice could not say how a mixed payment was made.
	// With Among set the kinds are asked per permanent instead
	// (#943), so "remove three counters from among …" of any kind is
	// a shape — Tekuthal, Inquiry Dominus prints it, and a loyalty
	// counter off a planeswalker plus two +1/+1 counters off a
	// creature is a legal payment. "Remove two counters from this
	// creature" is the same question asked of the source's kinds, so
	// it is spelled Among with no From (#3987).
	Counter string

	// Kinds narrows an any-kind cost (empty Counter) to a short list of
	// kinds: Ion Storm's "Remove a +1/+1 counter or a charge counter from a
	// permanent you control". The activator still names the kind with the
	// permanent, but only a listed kind is offered or accepted. Empty means
	// every kind. Only meaningful with an empty Counter; effects.Register
	// refuses it beside a printed kind. Additive.
	Kinds []string

	// N is how many counters are removed — or, when Variable is set,
	// the FLOOR on how many the activator may announce. Always at
	// least 1 for a fixed cost; effects.Register panics at boot
	// otherwise. A variable cost may print a floor of 0 ("any
	// number", Mage-Ring Network).
	N int

	// From is the "from a planeswalker you control" clause: a
	// predicate over permanents, reused from TargetSpec exactly as
	// SacrificeOther reuses it. It does NOT target — the permanent is
	// chosen as a cost, so hexproof, shroud and protection never
	// apply — and the controller restriction ("you control") is
	// enforced by the engine rather than asked of the spec.
	//
	// Nil means the source itself ("Remove a +1/+1 counter from
	// Mikaeus").
	From *TargetSpec

	// Among is the "from AMONG artifacts you control" form (#789):
	// the N counters may be split across any number of the
	// permanents From matches, in whatever per-permanent amounts the
	// activator names, as long as they total exactly N. Iron Spider,
	// Stark Upgrade's "Remove two +1/+1 counters from among
	// artifacts you control" is the shape; so is Hopeful Initiate's.
	//
	// Without From it is the any-kind self form (#3987): "Remove two
	// counters from Ghost-Spider" takes two counters of whatever kinds
	// the source holds, one part per kind, every part on the source. A
	// +1/+1 and a shield counter is a legal payment. Register accepts
	// that only for an empty Counter and a fixed N: with a printed kind
	// there is one part and RemoveCountersFromThis already says it.
	// With Variable the activator announces BOTH the
	// total and the split (#3276, Jetfire, Ingenious Scientist's "one
	// or more +1/+1 counters from among artifacts you control"):
	// the parts may total anything from N up to what the matched
	// permanents hold, and the total is the paid-cost record.
	// Register accepts that shape for a printed kind and a floor of at
	// least one only.
	//
	// The payment is validated as a SET, the way a crew payment is:
	// every named (permanent, kind) must be distinct, the permanent
	// controlled by the activator, matched by From and holding at
	// least the count named against it, and the counts must sum to
	// exactly N. Any failure refuses the whole activation with no
	// counter removed.
	//
	// The set's key is (permanent, KIND) rather than the permanent
	// alone because of #943's any-kind form: one creature carrying a
	// +1/+1 and a shield counter may pay both, and those are two
	// parts of one payment. For a printed kind the two keys are the
	// same thing, so a fixed-kind among payment that names one
	// permanent twice is refused exactly as it was before.
	Among bool

	// Variable is "Remove X counters" / "Remove any number of
	// counters" (#789): the count is announced at activation, the
	// way MinX announces an {X} in a mana component, and N is the
	// floor rather than the amount. Crucible of the Spirit Dragon
	// prints the X form and Mage-Ring Network the any-number form;
	// they are the same thing, because what a cost's X can be is
	// bounded by what the payer can actually pay and by nothing
	// else.
	//
	// The paid count reaches the effect through the ONE paid-cost
	// record (PaidCost.CountersRemoved) — on the stack item for an
	// activated ability, and handed to ProducedForPaid for a mana
	// ability, which is what lets "Add {C} for each storage counter
	// removed this way" be a fact about the announcement rather than
	// a re-read of a board that no longer holds those counters.
	Variable bool

	// OnePermanent makes an Among cost take every counter from a SINGLE
	// permanent (of whatever kinds it holds, one part per kind): Moxite
	// Refinery's "Remove X counters from an artifact or creature you
	// control". It is the any-kind among form with the parts all on one
	// permanent, so a payment that names two permanents is refused
	// (ErrInvalidParam). Only meaningful with Among and From; additive.
	OnePermanent bool

	// All is "Remove ALL <kind> counters from this permanent" (Catti-brie
	// of Mithral Hall): the cost is paid with every counter of Counter the
	// source holds, never fewer (CR 118.3), and the number removed is the
	// paid-cost record, as for Variable. Only the self form with a printed
	// kind and a variable count: effects.Register refuses it elsewhere. An
	// announcement of any other count is refused (ErrInvalidParam), and an
	// empty one is the all-of-them payment, which with none held is zero.
	// The view floors the stepper at the held count. Additive.
	All bool

	// CountIsX is "{X}, …, Remove X <kind> counters from this permanent"
	// (Talon of Pain, #6085): the count removed is the X announced for
	// the {X} in the SAME activation cost, not a second number. CR
	// 107.3a: "While an activated ability is on the stack, any X in its
	// activation cost equals the announced value." See counter_cost_x.go.
	// Only the self, printed-kind, Variable form with a floor of 0 beside
	// an {X} mana symbol; effects.Register refuses it elsewhere. Additive.
	CountIsX bool

	// Grantor is "Remove all <kind> counters from <the permanent that
	// granted this ability>" (Hankyu's "Equipped creature has '{T}, Remove
	// all aim counters from Hankyu: …'"): the self form's one permanent is
	// the row's grantor (AbilityOrigin.GrantedBy, ADR 0093) instead of the
	// ability's source. CounterCostHolder names it for every reader — the
	// activation, the option walk, the view and the legal moves — so the
	// counters are counted and removed from the Equipment, and the number
	// removed is the paid-cost record as for All. Only beside All, on a
	// granted row; effects.Register refuses it elsewhere. Additive.
	Grantor bool

	// OrSuspendedCardYouOwn widens a From cost to "… from a permanent you
	// control OR SUSPENDED CARD YOU OWN" (Rift Elemental, #5594): a card
	// in exile that its owner, the activator, owns, that has suspend and a
	// time counter on it (CR 702.62b) may pay as a permanent From matches
	// does. Chosen, not targeted (CR 601.2h). Its counter comes off where
	// it is, so the last time counter removed this way is suspend's "when
	// the last time counter is removed" (CR 702.62a) like any other.
	// Only meaningful with From; additive.
	OrSuspendedCardYouOwn bool
}

// CounterCostHolder is the permanent a self-form counter removal is paid
// from: the ability's source, or, for a Grantor cost, the permanent that
// granted the row. uuid.Nil for a Grantor cost on a row nothing granted, so
// the cost can never be paid there.
func CounterCostHolder(sourceID uuid.UUID, rc *CounterRemovalCost, origin AbilityOrigin) uuid.UUID {
	if rc == nil || !rc.Grantor {
		return sourceID
	}
	if !origin.Granted() {
		return uuid.Nil
	}
	return origin.GrantedBy
}

// suspendedCostCardLocked is the suspended card (CR 702.62b) `id` that
// `playerID` owns, for an OrSuspendedCardYouOwn cost, or nil. A pointer
// into the exile zone, good for this call. Caller must hold g.mu.
func (g *Game) suspendedCostCardLocked(playerID, id uuid.UUID) *Card {
	if g.Exile == nil {
		return nil
	}
	for i := range g.Exile.Cards {
		c := &g.Exile.Cards[i]
		if c.InstanceID == id {
			if c.Owner == playerID && CardHasSuspend(*c) && c.Counters[CounterTime] > 0 {
				return c
			}
			return nil
		}
	}
	return nil
}

// CounterAddCost is a cost that PUTS a counter on the source —
// Devoted Druid's "Put a -1/-1 counter on this creature" (#789). It
// is always the source: no printed card pays a cost by putting a
// counter on something else, and inventing the clause would mean
// inventing a picker for it.
type CounterAddCost struct {
	// Counter is the kind placed ("-1/-1", "+1/+1"). Required;
	// effects.Register panics on an empty kind.
	Counter string

	// N is how many go on. At least 1, and 1 on every printed card
	// that has this cost today.
	N int
}

// CounterCostKind is one counter kind a permanent holds that could pay
// a CounterRemovalCost, with how many of that kind it has.
type CounterCostKind struct {
	Kind  string
	Count int
}

// CounterCostOption is one permanent that could pay a
// CounterRemovalCost right now, and the kinds on it that could. For a
// fixed-kind cost Kinds has exactly one entry; for an any-kind cost it
// lists every kind with at least N counters, most counters first.
type CounterCostOption struct {
	CardID uuid.UUID
	Kinds  []CounterCostKind
}

// most is the largest count across the option's kinds, the ordering
// key both the protocol view and the move enumerator use.
func (o CounterCostOption) most() int {
	m := 0
	for _, k := range o.Kinds {
		if k.Count > m {
			m = k.Count
		}
	}
	return m
}

// counterFloor is how many counters ONE permanent must hold to be
// worth offering for this cost: N for a fixed single-permanent cost,
// and 1 for the among and variable forms, where a permanent that
// holds a single counter is a legal part of a payment.
func counterFloor(rc *CounterRemovalCost) int {
	if rc.Among || rc.Variable {
		if rc.N <= 0 {
			return 1
		}
		return 1
	}
	return rc.N
}

// CounterCostOptionsForEffect is the set of (permanent, kind) choices
// that could contribute to paying `rc` for an activation of an
// ability on `sourceID` by `playerID`, ordered most counters first
// (ties keep battlefield order). Empty when the cost cannot be paid
// at all.
//
// ONE walk shared by the protocol view (the client's picker), the
// legal-move enumerator (the bots) and — through the same predicates
// — validateCounterRemovalLocked, so the three cannot disagree about
// which permanent pays. It is the NON-targeting candidate walk
// (SpecCandidatesForEffect): choosing a permanent to pay a cost does
// not target it, so a hexproof planeswalker still pays Heart of
// Kiran's crew.
//
// For the among form it lists every permanent that holds at least one
// counter of the kind; whether they add up to N is the PAYMENT's
// question, answered by CounterCostPayable and by the validator, not
// by this walk — a list that pre-filtered to "sets that total N"
// would have to enumerate subsets, which is the combinatorial
// expansion #544 warns about.
//
// Caller must hold g.mu (read or write).
func (g *Game) CounterCostOptionsForEffect(playerID, sourceID uuid.UUID, rc *CounterRemovalCost) []CounterCostOption {
	if rc == nil || (rc.N <= 0 && !rc.Variable) {
		return nil
	}
	var ids []uuid.UUID
	if rc.From == nil {
		ids = []uuid.UUID{sourceID}
	} else {
		ids = g.costCandidatesLocked(playerID, sourceID, rc.From).Cards
	}
	floor := counterFloor(rc)
	var out []CounterCostOption
	for _, id := range ids {
		if rc.From != nil && rc.From.ExcludeSource && id == sourceID {
			continue
		}
		c := findBattlefieldCard(g, id)
		if c == nil || !counterCostPayerMayUse(c, playerID, sourceID, rc) {
			continue
		}
		kinds := g.counterKindsPaying(c, rc.Counter, floor)
		if len(rc.Kinds) > 0 && rc.Counter == "" {
			kept := kinds[:0:0]
			for _, k := range kinds {
				if rc.admitsKind(k.Kind) {
					kept = append(kept, k)
				}
			}
			kinds = kept
		}
		if len(kinds) == 0 {
			continue
		}
		out = append(out, CounterCostOption{CardID: id, Kinds: kinds})
	}
	if rc.From != nil && rc.OrSuspendedCardYouOwn && g.Exile != nil {
		// Rift Elemental (#5594): "or suspended card you own".
		for i := range g.Exile.Cards {
			c := g.suspendedCostCardLocked(playerID, g.Exile.Cards[i].InstanceID)
			if c == nil {
				continue
			}
			if kinds := g.counterKindsPaying(c, rc.Counter, floor); len(kinds) > 0 && (rc.Counter != "" || len(rc.Kinds) == 0) {
				out = append(out, CounterCostOption{CardID: c.InstanceID, Kinds: kinds})
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].most() > out[j].most() })
	return out
}

// admitsKind reports whether a counter of `kind` may pay rc's any-kind
// cost: always, unless Kinds narrows it.
func (rc *CounterRemovalCost) admitsKind(kind string) bool {
	if rc.Counter != "" || len(rc.Kinds) == 0 {
		return true
	}
	for _, k := range rc.Kinds {
		if k == kind {
			return true
		}
	}
	return false
}

// counterCostPayerMayUse reports whether `c` may pay part of `rc` for
// an activation by `playerID` of an ability of `sourceID`. A cost that
// names other permanents ("from a creature you control") is paid with
// the activator's own. The SELF form ("Remove a charge counter from this
// enchantment") names the source, whoever controls it: the activation
// path has already decided this player may activate the ability, and
// for an "Any player may activate this ability" row (Mana Cache, #1864,
// CR 602.1a) that is a player who does not control it. For every other
// row the activation gate has already required the controller, so the
// answer there is unchanged.
func counterCostPayerMayUse(c *Card, playerID, sourceID uuid.UUID, rc *CounterRemovalCost) bool {
	if c.Controller == playerID {
		return true
	}
	return rc.From == nil && c.InstanceID == sourceID
}

// CounterCostPayable reports whether `rc` could be paid at all right
// now — the question the auto-tapper, the legal enumerator and the
// client's greyed menu row all ask before offering an activation.
//
// For the single-permanent forms that is "some option exists". For
// the among form it is the extra question the option list does not
// answer: do the counters that could pay, across the matched
// permanents, total at least N? For a printed kind that is one kind's
// total; for #943's any-kind among (Tekuthal) every kind counts,
// because every kind can pay.
//
// Caller must hold g.mu (read or write).
func (g *Game) CounterCostPayable(playerID, sourceID uuid.UUID, rc *CounterRemovalCost) bool {
	if rc == nil {
		return true
	}
	opts := g.CounterCostOptionsForEffect(playerID, sourceID, rc)
	if len(opts) == 0 {
		return rc.Variable && rc.N <= 0
	}
	if !rc.Among {
		return true
	}
	total := 0
	for _, o := range opts {
		for _, k := range o.Kinds {
			if rc.Counter == "" || k.Kind == rc.Counter {
				total += k.Count
			}
		}
	}
	return total >= rc.N
}

// counterKindsPaying lists the kinds on c that could contribute at
// least `floor` counters, most counters first and then by name so
// the order is deterministic. An empty `kind` is the any-kind form.
func (g *Game) counterKindsPaying(c *Card, kind string, floor int) []CounterCostKind {
	if floor < 1 {
		floor = 1
	}
	if kind != "" {
		if n := c.Counters[kind]; n >= floor && !g.counterRemovalLockedLocked(c, kind) {
			return []CounterCostKind{{Kind: kind, Count: n}}
		}
		return nil
	}
	var out []CounterCostKind
	for k, n := range c.Counters {
		if k == "" || n < floor || g.counterRemovalLockedLocked(c, k) {
			continue
		}
		out = append(out, CounterCostKind{Kind: k, Count: n})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Kind < out[j].Kind
	})
	return out
}

// counterPaymentPart is one permanent's share of a counter-removal
// payment: which kind comes off it, and how many.
//
// The kind lives on the PART rather than on the payment because of
// #943: an any-kind among cost is paid in whatever kinds the
// permanents hold. Every other shape simply repeats one kind across
// its parts, which is what makes this one field rather than two
// payment types.
type counterPaymentPart struct {
	cardID uuid.UUID
	kind   string
	n      int
}

// counterPayment is a validated CounterRemovalCost: the per-part
// split, each part naming its permanent, kind and count. The zero
// value (no parts) means the ability has no counter component.
type counterPayment struct {
	parts []counterPaymentPart
	total int
}

// cardIDs lists the permanents this payment removes counters from, one
// entry per part (a permanent paying in two kinds appears twice). The
// paused-exit gate reads it (#1474): a counter taken off a permanent an
// effect has already sent on its way is a cost paid by an object that
// is gone.
func (p counterPayment) cardIDs() []uuid.UUID {
	out := make([]uuid.UUID, 0, len(p.parts))
	for _, part := range p.parts {
		out = append(out, part.cardID)
	}
	return out
}

// counterPartKey is the identity of one part of a payment. A
// permanent may appear in two parts only with two different kinds
// (#943); naming the same (permanent, kind) twice is refused, so a
// fixed-kind payment still cannot name one permanent twice.
type counterPartKey struct {
	cardID uuid.UUID
	kind   string
}

// CounterCostPayment is the announce-time payment for a counter
// component, as it arrives from the wire. It is ONE shape for all
// five printed forms, and that is deliberate: the single-permanent
// forms are the one-part case of the among form, and a second wire
// shape for them would be a second thing to keep in step.
//
//   - SourceIDs names the permanents paid from. Empty is legal only
//     for the self form, where the source pays.
//   - Counts is the per-permanent split, parallel to SourceIDs.
//     Empty means "the printed count, from the one named permanent"
//     — the shape every #625 client already sends.
//   - Kind is the counter kind, for the any-kind form: ONE kind for
//     the whole payment.
//   - Kinds is #943's parallel array, one kind per part, for the
//     any-kind AMONG form where the parts may differ. It is an
//     EXTENSION of the triple above rather than a rival encoding of
//     it: a payment whose parts all share a kind still sends Kind and
//     no Kinds, so every client that already speaks this payload
//     keeps working untouched, and the array appears only on the one
//     printed cost that needs it.
type CounterCostPayment struct {
	SourceIDs []uuid.UUID
	Counts    []int
	Kind      string
	Kinds     []string
}

// empty reports a payment the client did not send at all.
func (p CounterCostPayment) empty() bool {
	return len(p.SourceIDs) == 0 && len(p.Counts) == 0 && p.Kind == "" && len(p.Kinds) == 0
}

// announcesNoCounters reports a payment of zero against a variable
// self cost whose printed floor is zero: no payment fields at all, or
// the source's own ID and a single count of 0, with no kind that
// disagrees with the cost's.
func announcesNoCounters(rc *CounterRemovalCost, sourceID uuid.UUID, pay CounterCostPayment) bool {
	if !rc.Variable || rc.N != 0 || rc.From != nil || rc.Among {
		return false
	}
	if len(pay.Kinds) > 0 || (pay.Kind != "" && pay.Kind != rc.Counter) {
		return false
	}
	if len(pay.SourceIDs) > 1 || (len(pay.SourceIDs) == 1 && pay.SourceIDs[0] != sourceID) {
		return false
	}
	return len(pay.Counts) == 0 || (len(pay.Counts) == 1 && pay.Counts[0] == 0)
}

// validateCounterRemovalLocked resolves a RemoveCounters component
// into the concrete removal to perform, without removing anything —
// the validate half of ADR 0020 §3's "validate everything, then pay
// everything". Shared by the activated-ability path and the mana-
// ability path, which is what makes "one type, two owners" true
// rather than aspirational.
//
// What it enforces, in the order the errors matter:
//
//   - A payment sent for an ability with no counter component is
//     rejected rather than ignored, as crew_ids and sacrifice_ids
//     are: a client that sends one is confused about which ability
//     it is firing.
//   - The self form takes no permanent, or the source's own ID.
//     The other and among forms name permanents, which must be on
//     the battlefield, controlled by the activator
//     (ErrCardCallerMismatch) and matched by From WITHOUT the
//     targeting gate (ErrIllegalTarget) — a cost does not target
//     (CR 601.2h).
//   - No (permanent, KIND) may be named twice. Naming one twice
//     would let a single artifact pay both halves of "remove two
//     +1/+1 counters from among artifacts you control". The kind is
//     part of the key only because #943's any-kind among cost lets
//     one permanent pay in two kinds; for a printed kind the rule is
//     the old one, one part per permanent.
//   - The counts must total exactly N — or at least N, for a
//     variable cost, where the announced total IS the payment.
//   - Every permanent must hold at least the count named against it,
//     else ErrInsufficientCounters. For the any-kind form that is
//     also the answer when the named kind simply is not on it.
//
// Caller must hold g.mu.
func (g *Game) validateCounterRemovalLocked(playerID, sourceID uuid.UUID, rc *CounterRemovalCost, pay CounterCostPayment) (counterPayment, error) {
	if rc == nil {
		if !pay.empty() {
			return counterPayment{}, ErrInvalidParam
		}
		return counterPayment{}, nil
	}
	if rc.N < 0 || (rc.N == 0 && !rc.Variable) {
		// Register refuses this at boot; an intrinsic ability built in
		// a test or a token template could still carry one.
		return counterPayment{}, ErrInvalidParam
	}

	// "Remove any number of counters from this permanent" prints a
	// floor of zero, and zero is a real announcement: Black Mana
	// Battery adds {B} for it. Nothing is removed and nothing is
	// owed, so the payment is the empty one. Only the self form with
	// a zero floor reads it this way; an among part that removes
	// nothing is still refused below.
	if rc.All {
		return g.validateAllCountersLocked(sourceID, rc, pay)
	}
	if announcesNoCounters(rc, sourceID, pay) {
		return counterPayment{}, nil
	}

	// --- the permanents ------------------------------------------
	ids := pay.SourceIDs
	if rc.From == nil && rc.Among {
		// #3987's self among form: every part is the source, once per
		// kind it pays in. The (permanent, kind) key below is what stops
		// one kind being named twice.
		var err error
		if ids, err = selfAmongIDs(sourceID, pay); err != nil {
			return counterPayment{}, err
		}
	} else if rc.From == nil {
		switch {
		case len(ids) == 0:
			ids = []uuid.UUID{sourceID}
		case len(ids) == 1 && ids[0] == sourceID:
			// The client named the source explicitly; same thing.
		default:
			return counterPayment{}, ErrInvalidParam
		}
	} else if len(ids) == 0 {
		return counterPayment{}, ErrInvalidParam
	} else if !rc.Among && len(ids) != 1 {
		// Only an among cost is paid by more than one permanent.
		return counterPayment{}, ErrInvalidParam
	}

	if rc.OnePermanent {
		// "from an artifact or creature you control": every part comes
		// off the same permanent.
		for _, id := range ids {
			if id != ids[0] {
				return counterPayment{}, ErrInvalidParam
			}
		}
	}

	// --- the split -----------------------------------------------
	counts := pay.Counts
	switch {
	case len(counts) == 0:
		// The #625 shape: one permanent, the printed count. A
		// variable cost has no printed count, so it must say.
		if rc.Variable || len(ids) != 1 {
			return counterPayment{}, ErrInvalidParam
		}
		counts = []int{rc.N}
	case len(counts) != len(ids):
		return counterPayment{}, ErrInvalidParam
	}

	// --- the kinds -----------------------------------------------
	kinds, err := counterPaymentKinds(rc, pay, len(ids))
	if err != nil {
		return counterPayment{}, err
	}

	total := 0
	seen := make(map[counterPartKey]bool, len(ids))
	parts := make([]counterPaymentPart, 0, len(ids))
	for i, id := range ids {
		n, kind := counts[i], kinds[i]
		if n < 1 {
			// A part that removes nothing is not a part. Refusing it
			// keeps the total honest and stops a client padding the
			// list with permanents it never paid from.
			return counterPayment{}, ErrInvalidParam
		}
		key := counterPartKey{cardID: id, kind: kind}
		if seen[key] {
			return counterPayment{}, ErrInvalidParam
		}
		seen[key] = true
		c := findBattlefieldCard(g, id)
		suspended := false
		if c == nil && rc.From != nil && rc.OrSuspendedCardYouOwn {
			// Rift Elemental (#5594): a suspended card the activator owns.
			c = g.suspendedCostCardLocked(playerID, id)
			suspended = c != nil
		}
		if c == nil {
			return counterPayment{}, ErrCardNotFound
		}
		// "a planeswalker you control": a cost is paid with your own
		// permanents. The source itself is the exception (#1864): see
		// counterCostPayerMayUse.
		if !suspended && !counterCostPayerMayUse(c, playerID, sourceID, rc) {
			return counterPayment{}, ErrCardCallerMismatch
		}
		// specMatchLocked(..., false), not targetLegalLocked: choosing
		// a permanent to pay a cost does not target it (CR 601.2h /
		// 602.2b), so the CR 702 keyword gate must not apply.
		if !suspended && rc.From != nil && !g.specMatchLocked(g.costSourceLocked(playerID, sourceID), rc.From, TargetRef{Kind: TargetCard, ID: id}, false) {
			return counterPayment{}, ErrIllegalTarget
		}
		// "from among OTHER permanents": the source is not one of them.
		if rc.From != nil && rc.From.ExcludeSource && id == sourceID {
			return counterPayment{}, ErrIllegalTarget
		}
		if c.Counters[kind] < n || g.counterRemovalLockedLocked(c, kind) {
			return counterPayment{}, ErrInsufficientCounters
		}
		total += n
		parts = append(parts, counterPaymentPart{cardID: id, kind: kind, n: n})
	}

	// --- the total -----------------------------------------------
	if rc.Variable {
		// "Remove X counters" / "any number": the announcement is the
		// payment, bounded below by the printed floor and above by
		// what the permanents actually hold — which the per-part
		// check above has already enforced. There is deliberately no
		// ceiling of our own, for the same reason AbilityCost has no
		// MaxX.
		if total < rc.N {
			return counterPayment{}, ErrInvalidParam
		}
	} else if total != rc.N {
		return counterPayment{}, ErrInvalidParam
	}
	return counterPayment{parts: parts, total: total}, nil
}

// selfAmongIDs is the permanent list of a payment for #3987's self among
// form ("Remove two counters from Ghost-Spider"): the source, once per
// part. A payment may leave the permanents out, as every self payment
// does, and then has one part per count it sends (one part, the printed
// count, when it sends none); or it may name the source for every part.
// Naming any other permanent is refused: the cost takes counters from
// the source and nothing else.
func selfAmongIDs(sourceID uuid.UUID, pay CounterCostPayment) ([]uuid.UUID, error) {
	if len(pay.SourceIDs) > 0 {
		for _, id := range pay.SourceIDs {
			if id != sourceID {
				return nil, ErrInvalidParam
			}
		}
		return pay.SourceIDs, nil
	}
	n := len(pay.Counts)
	if n == 0 {
		n = 1
	}
	ids := make([]uuid.UUID, n)
	for i := range ids {
		ids[i] = sourceID
	}
	return ids, nil
}

// counterPaymentKinds resolves the counter kind each part of a
// payment removes — one per named permanent, in the same order
// (#943).
//
//	printed kind        rc.Counter, for every part.
//	any kind, one kind  pay.Kind, for every part — the #625 shape,
//	                    and still what a payment sends whenever its
//	                    parts happen to share a kind.
//	any kind, mixed     pay.Kinds, one per part. Only an any-kind
//	                    AMONG cost can produce this, because only it
//	                    asks the kind question more than once.
//
// A payment may send both fields; they must then agree, so the two
// can never describe different payments. An empty kind in the array
// is refused rather than defaulted: "a counter of no kind" is not a
// thing a permanent holds, and letting it fall through to
// Counters[""] would read a map entry no counter ever writes.
func counterPaymentKinds(rc *CounterRemovalCost, pay CounterCostPayment, n int) ([]string, error) {
	if len(pay.Kinds) > 0 {
		if len(pay.Kinds) != n {
			return nil, ErrInvalidParam
		}
		out := make([]string, n)
		for i, k := range pay.Kinds {
			if k == "" {
				return nil, ErrInvalidParam
			}
			if rc.Counter != "" && k != rc.Counter {
				return nil, ErrInvalidParam
			}
			if !rc.admitsKind(k) {
				return nil, ErrInvalidParam
			}
			if pay.Kind != "" && k != pay.Kind {
				return nil, ErrInvalidParam
			}
			out[i] = k
		}
		return out, nil
	}
	kind := rc.Counter
	if kind == "" {
		if pay.Kind == "" || !rc.admitsKind(pay.Kind) {
			return nil, ErrInvalidParam
		}
		kind = pay.Kind
	} else if pay.Kind != "" && pay.Kind != kind {
		return nil, ErrInvalidParam
	}
	out := make([]string, n)
	for i := range out {
		out[i] = kind
	}
	return out, nil
}

// validateCounterRemovalCostLocked is validateCounterRemovalLocked
// for an activated ability's whole AbilityCost. Kept as the named
// entry point the activation path reads, so the cost-component list
// in activated.go stays one call per component.
//
// Caller must hold g.mu.
func (g *Game) validateCounterRemovalCostLocked(playerID, sourceID uuid.UUID, cost AbilityCost, pay CounterCostPayment) (counterPayment, error) {
	return g.validateCounterRemovalLocked(playerID, sourceID, cost.RemoveCounters, pay)
}

// payCounterRemovalLocked removes the validated counters.
//
// applyCounterLocked, NOT AddCounterForEffect, and for the same reason
// the loyalty cost uses it: removing counters to pay a cost is not an
// effect and not a replaceable event (CR 614.1 / 118.3), so nothing
// that modifies counter placement or removal gets a say — the printed
// number comes off, no more and no fewer.
//
// It never touches LoyaltyActivatedThisTurn. Removing a loyalty counter
// from a planeswalker to pay a DIFFERENT permanent's cost is not
// activating a loyalty ability (CR 606.3 is about the walker's own
// abilities), so the walker can still activate one this turn. A walker
// left at 0 loyalty is put into its owner's graveyard by the CR 704.5i
// state-based action the activation runs on its way out — after the
// ability is on the stack.
//
// The parts come off in the order the activator named them, each in
// its own kind (#943: an any-kind among payment mixes kinds). They
// are all part of one payment, so nothing can happen between them.
//
// Caller must hold g.mu.
func (g *Game) payCounterRemovalLocked(pay counterPayment) error {
	for _, part := range pay.parts {
		if part.n <= 0 {
			continue
		}
		if err := g.applyCounterLocked(part.cardID, part.kind, -part.n); err != nil {
			return err
		}
	}
	return nil
}

// canPlaceCounterLocked reports CR 118.3 for an AddCounter cost: can
// this permanent have that counter put on it right now? A cost you
// cannot pay is a cost that stops the activation, so the answer is
// checked in the validate block and never at payment time.
//
// Today there is exactly one way to answer no — the permanent is not
// on the battlefield under the payer's control any more — because the
// engine models no "counters can't be put on …" prohibition
// (Solemnity, Melira). That is stated here rather than hidden: this
// predicate is the ONE place such a prohibition plugs in, and the
// refusal it drives is already wired through the validator, the legal
// enumerator, the protocol view and the client's greyed row. See the
// #789 addendum to ADR 0020.
//
// Note what this is NOT asking. Whether a counter-placement
// REPLACEMENT (Doubling Season, Hardened Scales, Vizier of Remedies)
// applies is a question for the CR 614 window itself, opened by
// payCostCounterLocked below — the ADR 0073 2026-09-28 amendment (#1710).
// This predicate is only CR 118.3's "can the counter be put here at
// all", asked before anything is spent.
//
// Caller must hold g.mu (read or write).
func (g *Game) canPlaceCounterLocked(playerID, cardID uuid.UUID, ac *CounterAddCost) bool {
	if ac == nil {
		return true
	}
	if ac.Counter == "" || ac.N < 1 {
		return false
	}
	c := findBattlefieldCard(g, cardID)
	// #4692: "can't have counters put on it" is the prohibition this
	// predicate was waiting for (CR 118.3).
	return c != nil && c.Controller == playerID && !g.cantHaveCounterKindLocked(c, ac.Counter)
}

// CanPlaceCounterForEffect is canPlaceCounterLocked on the *ForEffect
// surface, for the readers that have to agree with the activation
// path without being it: the legal-move enumerator (so a bot is never
// offered an activation the engine refuses — #544) and the protocol
// view (so the client greys the row for the same reason the server
// would bounce it).
//
// Caller must hold g.mu (read or write).
func (g *Game) CanPlaceCounterForEffect(playerID, cardID uuid.UUID, ac *CounterAddCost) bool {
	return g.canPlaceCounterLocked(playerID, cardID, ac)
}

// payCounterAddLocked puts the cost's counter on the source, THROUGH
// the CR 614 counter window — payCostCounterLocked below — marked
// CounterFromCost. It used to call applyCounterLocked directly, on the
// reasoning that a counter-doubling replacement applies only to a
// counter placed by an effect (CR 614.16), so a Doubling Season does
// NOT double the -1/-1 counter a Devoted Druid puts on itself to
// untap.
//
// That reasoning is still right about Doubling Season — it names "an
// effect" and payCostCounterLocked's CounterFromCost mark is exactly
// what keeps it out — but it went too far and skipped EVERY
// replacement, including the ones CR 614.16 does not exclude. A
// replacement that names no effect — Vizier of Remedies' "if one or
// more -1/-1 counters would be put", Winding Constrictor's "if one or
// more counters would be put" — replaces the event like it would any
// other, which is the long-standing Devoted Druid + Vizier of Remedies
// ruling (ADR 0073's 2026-09-28 amendment, #1710). The untapper still
// costs nothing extra under Doubling Season; it costs nothing AT ALL
// under Vizier, which is the point of that combo.
//
// Returns the delta that actually landed — 0 under a Vizier, 2 under a
// Winding Constrictor, 1 with no replacement in play — for the caller
// to record on PaidCost.CountersAdded. The cost is paid whatever the
// window settles on: a Vizier that erases the counter still lets the
// untap resolve, which is what makes the Druid + Vizier loop free
// rather than merely cheap.
//
// Caller must hold g.mu.
func (g *Game) payCounterAddLocked(playerID, cardID uuid.UUID, ac *CounterAddCost) (int, error) {
	if ac == nil || ac.N < 1 {
		return 0, nil
	}
	return g.payCostCounterLocked(playerID, cardID, ac.Counter, ac.N)
}

// payCostCounterLocked puts (or removes) `delta` counters of `name` on
// `cardID` as part of PAYING A COST — Devoted Druid's -1/-1
// (payCounterAddLocked above), a loyalty ability's +/-N
// (activated.go's payAbilityCostLocked and mutations.go's
// ActivateLoyalty) — through the CR 614 counter window with
// CounterFromCost set, rather than writing the counter-map mutation
// directly.
//
// The rule this rests on is CR 614.16, read the way blightLocked's
// comment (teamwork_blight_cost.go) reads it for the same reason: "if
// an effect would put" only covers the effect of a resolving spell or
// ability, and a cost payment is neither, so Doubling Season — which
// names "an effect" — does not double a cost-paid counter (it reads
// this mark to say so). A replacement that names no effect at all —
// Vizier of Remedies, Winding Constrictor, Vorinclex, Monstrous
// Raider — replaces the EVENT, and a cost's counters are as much an
// event as any other placement's, so those DO apply. That asymmetry is
// the Devoted Druid + Vizier of Remedies ruling, and it is why this
// helper opens the window at all instead of mutating the map inline as
// applyCounterLocked would.
//
// A LOYALTY cost's negative delta (a "-3" ability) is a removal, not a
// placement, and every registered counter-placement replacement
// already gates on a positive delta (CR 614.1's "would put", not
// "would remove") — so a minus ability's counters are unaffected here,
// as printed.
//
// A zero delta is a no-op with no event, matching
// AddCounterByKeyedForEffect's own zero guard: a [0] loyalty ability
// still pays its cost (and burns the turn's activation) whether or not
// anything moves.
//
// mustSettleNow (CR 601.2h / CR 602.2b): a cost is paid in one
// indivisible step, so a CR 616 ordering question between two
// applicable replacements is answered by applying the gathered order
// rather than pausing to ask — the same posture blightLocked and every
// other cost-shaped counter or life payment takes.
//
// Returns the delta that actually landed, for a caller that records it
// (PaidCost.CountersAdded). `playerID` rides onto the event as
// CounterPlacer (CR 120.3d) — in every caller today that is also the
// target's controller, so this makes no observable difference to a
// replacement that falls back to the target's controller when no
// placer is named, but it is the fact the rule asks for and the
// precedent blightLocked already set.
//
// Caller must hold g.mu.
func (g *Game) payCostCounterLocked(playerID, cardID uuid.UUID, name string, delta int) (int, error) {
	if delta == 0 {
		return 0, nil
	}
	return g.addCounterMustSettleNowLocked(&ReplacementEvent{
		Kind:            RepEventCounter,
		CounterTarget:   cardID,
		CounterName:     name,
		CounterDelta:    delta,
		CounterPlacer:   playerID,
		CounterFromCost: true,
	})
}

// validateAllCountersLocked is the payment of an All cost: every counter of
// the printed kind the source holds, whatever the client announced as long
// as it names that number (or nothing). Caller must hold g.mu.
func (g *Game) validateAllCountersLocked(sourceID uuid.UUID, rc *CounterRemovalCost, pay CounterCostPayment) (counterPayment, error) {
	if rc.From != nil || rc.Among || rc.Counter == "" || len(pay.Kinds) > 0 || (pay.Kind != "" && pay.Kind != rc.Counter) {
		return counterPayment{}, ErrInvalidParam
	}
	if len(pay.SourceIDs) > 1 || (len(pay.SourceIDs) == 1 && pay.SourceIDs[0] != sourceID) {
		return counterPayment{}, ErrInvalidParam
	}
	c := findBattlefieldCard(g, sourceID)
	if c == nil {
		return counterPayment{}, ErrCardNotFound
	}
	held := c.Counters[rc.Counter]
	if len(pay.Counts) > 1 || (len(pay.Counts) == 1 && pay.Counts[0] != held) {
		return counterPayment{}, ErrInvalidParam
	}
	if held == 0 {
		return counterPayment{}, nil
	}
	if g.counterRemovalLockedLocked(c, rc.Counter) {
		return counterPayment{}, ErrInsufficientCounters
	}
	return counterPayment{
		parts: []counterPaymentPart{{cardID: sourceID, kind: rc.Counter, n: held}},
		total: held,
	}, nil
}
