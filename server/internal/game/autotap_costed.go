package game

import (
	"slices"
	"strconv"
	"strings"

	"github.com/google/uuid"
)

// autotap_costed.go is #2455: the auto-tapper funds a mana ability
// that owes MANA — a Signet's "{1}, {T}: Add {W}{B}", a filter land's
// "{W/U}, {T}" — from the plan's other sources.
//
// Before this, the planner left every such source out
// (autoTapAbilityAccepts' mana-cost bullet). The legal-move list
// therefore had no cast that needed a Signet's colours, smart autopass
// found nothing to play and passed the player's own main phase, and
// the card sat dimmed in hand although tapping a Plains for the {1}
// and the Signet for {W}{B} paid for it (#2455, #2456).
//
// The rules: CR 605.3a lets a player activate a mana ability while
// paying for a spell or ability, which is what every auto-tapped
// payment is, and nothing stops one of those activations being a
// Signet whose own {1} the mana of an earlier activation pays. What
// the planner has to respect is ORDER: a Signet's cost is paid when it
// is activated, out of mana already made. Its own mana cannot pay for
// it, and two Signets cannot pay for each other.
//
// # The model
//
// A costed plan is the ordinary plan with an ordered chain of costed
// sources K = k0, k1, …, k(m-1) behind it. Every source has a
// POSITION: mana floating before the plan began is -2, an ordinary
// source -1, chain member kj is j, and the cost being paid is m. Each
// mana requirement has an OWNER — kj's cost is owned by j, the spell's
// by m — and a slot may pay a requirement only when its source's
// position is below the owner's. That one inequality is the whole of
// the cycle rule: kj's mana pays only k(j+1) onward and the spell,
// never kj itself and never anything before it, so no chain can loop,
// and a Signet funding another Signet is fine exactly when the mana
// nets out.
//
// The coloured requirements (the spell's, and a filter land's {W/U})
// are placed slot by slot by depth-first backtracking, as the ordinary
// solver places them, with the eligibility test added. The generic
// ones are then counted owner by owner, lowest first: the slots
// eligible for owner j are a subset of those eligible for every later
// owner, so taking any eligible free slot is as good as any other, and
// an unused ordinary source is recruited (position -1, eligible for
// all) when a prefix runs short.
//
// The chains are tried shortest first (one Signet before two), and
// among chains of one length in the order sortTapSources ranks the
// candidates, so a plan never taps a Signet it does not need and
// reaches for the same tiers the ordinary planner does. Two candidates
// with the same shape (two Orzhov Signets) are tried in one order
// only. Every node shares AutoTapBudget, and a search that exhausts it
// answers "no plan", the same answer for the move list and the
// payment, because both ask this function.
//
// # The plan and the executor
//
// The plan is EXPLICIT where the ordinary one is not: every entry
// carries the colour it books for each mana it makes (plannedTap.Slots)
// and a costed entry the tokens that fund it (plannedTap.FundedBy, by
// source and colour). The executor (materializePlanLocked) runs the
// ordinary entries first, then the chain in order, and pays each
// costed entry's cost out of exactly the tokens the plan named, before
// tapping it — the component order ActivateManaAbility pays in (mana,
// then the tap). The two halves therefore cannot disagree about which
// mana paid the Signet, which is what would otherwise spend the {W}
// the spell needed on the Signet's {1}.
//
// planFundsLocked still runs every auto-tapped payment on a clone
// first, so a plan the executor could not carry out is refused with
// nothing tapped.
//
// # What it does not plan
//
// Weaker than printed, never stronger — each one is a card the player
// still activates by hand from its ability menu:
//
//   - a derived or paid-for output (DerivedMatch, ProducedForPaid), and
//     a computed one (ProducedFunc) while the payer has mana floating:
//     Doubling Cube reads the very pool the plan is filling. With the
//     pool empty a computed output is planned as it reads now (tap45),
//     so Cabal Coffers and Nykthos fund a big cast and the Cube, which
//     then doubles nothing, is no source;
//   - an ability with spend riders or a pre-rider (Opal Palace);
//   - a cost with {X}, Phyrexian, snow or a widened symbol, or one
//     that makes fewer mana than it costs;
//   - any board with a CR 614 mana replacement on it (Mana
//     Reflection): the executor's slots would not be the planner's;
//   - restricted or rider-carrying floating mana, which the plan
//     neither counts nor spends;
//   - a chain longer than maxCostedChain.
//
// And it runs only when the ordinary planner has found no plan, so
// every payment that planner already made is made exactly as before.

// maxCostedChain caps how many costed sources one plan chains.
const maxCostedChain = 4

// autoTapCostedCost reports whether a battlefield mana ability owes
// mana a costed plan can fund (#2455), and returns that mana priced
// through the CR 601.2f pass. Every exclusion autoTapAbilityAccepts
// makes besides the mana cost is made here too.
//
// Caller must hold g.mu.
func (g *Game) autoTapCostedCost(asker uuid.UUID, source Card, a ManaAbilityShape, gate *ImposedSacrificeGate) (ParsedCost, bool) {
	// #5382: a tap-only ability an activation cost increase taxes owes
	// mana as surely as a Signet does.
	if !g.manaAbilityChargesManaGatedLocked(asker, source, a, gate) || !g.autoTapAcceptsBesidesManaCost(asker, source, a, nil, gate) {
		return ParsedCost{}, false
	}
	return g.autoTapCostedPrice(asker, source, a)
}

// autoTapCostedPrice is autoTapCostedCost's second half: the static
// output a costed plan can book and the priced mana it owes, with
// every cost shape the solver cannot fund refused. Shared with the
// off-battlefield costed picker (autoManaExileCostedFor, #5896), so a
// graveyard source and a Signet are priced by one rule.
//
// Caller must hold g.mu.
func (g *Game) autoTapCostedPrice(asker uuid.UUID, source Card, a ManaAbilityShape) (ParsedCost, bool) {
	// The planner books the output it reads now. A pre-rider or a spend
	// rider is a closure it cannot price, and a derived or paid-for
	// output depends on the payment itself. A computed output
	// (ProducedFunc) is admitted (tap45): Cabal Coffers counts Swamps and
	// Nykthos counts devotion, which no tap changes. The one that reads
	// what the plan changes, Doubling Cube's pool, is kept out by the
	// gather (costedComputedOutputOK), which plans a computed output only
	// while the payer's pool is empty, so the Cube reads nothing there.
	if a.DerivedMatch != nil || a.ProducedForPaid != nil ||
		a.PreRider != nil || len(a.SpendRiders) > 0 || a.Random != nil {
		return ParsedCost{}, false
	}
	// #9681: priced as if another artifact's ability went first in the
	// plan (costedPriceBefore), so a first-activation discount is never
	// counted here. The executor re-finds the entry by this same price and
	// pays the price it really owes, which can only be lower.
	priced, err := g.manaAbilityManaCostAfterLocked(asker, source, a, costedPriceBefore)
	if err != nil || priced.Empty() {
		// Priced to nothing is the ordinary planner's source (#1191).
		return ParsedCost{}, false
	}
	if priced.XSlots > 0 || priced.HasPhyrexian || priced.HasSnow {
		return ParsedCost{}, false
	}
	for _, r := range priced.Required {
		if r.Phyrexian || r.HasNumericAlt || r.SourceOnly() || r.SnowAny || r.AnyMana || len(r.Options) == 0 {
			return ParsedCost{}, false
		}
	}
	return priced, true
}

// costedComputedOutputOK reports whether a gather may plan the costed
// candidate `a` (tap45). A computed output (ProducedFunc) is read when
// the plan is made, so it is planned only while the payer's own pool is
// empty: then an output that reads the pool (Doubling Cube's "double the
// unspent mana") makes nothing and is no source, and one that reads the
// board (Cabal Coffers' Swamps, Nykthos's devotion) reads what the
// activation will. The executor re-finds the ability without this test,
// once the plan's own mana is in the pool. Every plan is still carried out
// on a clone first (planFundsLocked), so an output that changes in between
// (a counted permanent the plan sacrifices) refuses the plan with nothing
// tapped rather than paying wrong.
//
// Caller must hold g.mu.
func (g *Game) costedComputedOutputOK(controller uuid.UUID, a *ManaAbilityShape) bool {
	if a == nil || a.ProducedFunc == nil {
		return true
	}
	p := g.playerByIDLocked(controller)
	return p != nil && p.ManaPool.Total() == 0
}

// autoTapCostedAbilitiesFor is autoTapAbilitiesFor for the abilities
// that owe mana (#2455): every one autoTapCostedCost accepts, with its
// ref and its priced cost.
//
// Caller must hold g.mu.
func (g *Game) autoTapCostedAbilitiesFor(asker uuid.UUID, source Card) []autoTapCandidate {
	return g.autoTapCostedAbilitiesGatedFor(asker, source, nil)
}

// autoTapCostedAbilitiesGatedFor is autoTapCostedAbilitiesFor inside a
// gather, with the board's imposed sacrifices read through its gate.
//
// Caller must hold g.mu.
func (g *Game) autoTapCostedAbilitiesGatedFor(asker uuid.UUID, source Card, gate *ImposedSacrificeGate) []autoTapCandidate {
	abilities, origins := ManaAbilitiesWithOrigins(source)
	var out []autoTapCandidate
	for i := range abilities {
		o := origins.At(i)
		if o.lentOncePerTurn() {
			continue
		}
		cost, ok := g.autoTapCostedCost(asker, source, abilities[i], gate)
		if !ok {
			continue
		}
		out = append(out, autoTapCandidate{ab: abilities[i], ref: o.Ref, granted: o.Granted() || o.Borrowed, cost: cost})
	}
	return out
}

// plannedAbilityLocked is the ability a plan entry booked, re-found
// through the picker that offered it: the costed picker for a Costed
// entry (#2455), autoTapAbilityForRef for every other, under the spend
// context the plan was made in (#3874). Nil when the ability is no
// longer acceptable.
//
// Caller must hold g.mu.
func (g *Game) plannedAbilityLocked(asker uuid.UUID, source Card, planned plannedTap, spend *ManaSpendContext) *ManaAbilityShape {
	if !planned.Costed {
		// tap81 (#9110): a source whose restricted mana only funds a
		// costed entry is re-found under that entry's activation, the
		// payment its mana is spent on, not under the spell's.
		if planned.FundsFor != uuid.Nil {
			funded, ok := g.battlefieldCardLocked(planned.FundsFor)
			if !ok || funded == nil {
				return nil
			}
			ctx := ManaSpendForAbility(*funded)
			return g.autoTapAbilityForRef(asker, source, planned.Ref, &ctx)
		}
		return g.autoTapAbilityForRef(asker, source, planned.Ref, spend)
	}
	for _, cand := range g.autoTapCostedAbilitiesFor(asker, source) {
		if planned.Ref == "" || cand.ref == planned.Ref {
			ab := cand.ab
			return &ab
		}
	}
	return nil
}

// Positions of a costed solver's sources (see the file comment).
const (
	posFloating = -2
	posOrdinary = -1
)

// costedSrc is one source of a costed search: a candidate and where it
// stands in the activation order.
type costedSrc struct {
	tapSource
	pos int
	// ord is the source's index in the search's ordinary candidates
	// (costedTwins), or -1 for floating mana, chain members and funders.
	ord int
	// fundsOnly marks a funder (tap81, #9110): restricted mana that may
	// pay the chain's activations and never the cost being paid.
	fundsOnly bool
}

// ownedReq is one coloured requirement and the position that owes it.
type ownedReq struct {
	req   ColorRequirement
	owner int
}

// costedSolver is the state of one chain's search.
type costedSolver struct {
	srcs     []costedSrc
	used     []bool
	consumed [][]bool
	owner    [][]int
	color    [][]string
	// gen marks a slot booked for a generic mana (generic()), which any
	// colour pays (tap80, keepFunding).
	gen [][]bool
	// taken is the chain members' permanents, set before the first add.
	// Once sources are added, a permanent's membership in the plan is
	// held[card[i]] (eng29, #9062: the search asked the map once per
	// candidate per node); add seeds held from taken.
	taken map[uuid.UUID]bool
	// card[i] is source i's permanent, an index into held.
	card    []int
	cardIdx map[uuid.UUID]int
	held    []bool
	reqs    []ownedReq
	m       int
	// spellGeneric is the cost's own generic, X included.
	spellGeneric int
	// costGeneric[j] is chain member j's generic.
	costGeneric []int
	deferred    int
	pain        spendBudget
	budget      *int
	// genericOrder is every source in the generic recruiter's order
	// (orderUnusedByGenericPreference over none used), built at the
	// first generic() call. A source's rank reads only its own fields
	// and its permanent's colours across all of srcs, never which
	// sources are used, and srcs is fixed once the chain is built, so
	// the order over the unused ones at any leaf is this order with
	// the used ones skipped, as generic() skips them (perf5).
	genericOrder []int
	// twins is the search's classes of interchangeable ordinary
	// candidates (perf6, costedTwins).
	twins *costedTwins
	// generic()'s scratch, kept so a leaf allocates nothing (perf6).
	genBooked    []slotRef
	genRecruited []int
}

// autoTapCostedLocked is #2455's planner: a plan for `cost` that
// funds one or more costed sources from the plan's other sources and
// the floating pool. Called by autoTapTopUpLocked only when the
// ordinary planner found no plan for any shortfall. Read-only.
//
// The plan pays the WHOLE cost, not a shortfall: the floating mana is
// a source of the plan (position -2), because it may be what pays a
// Signet's {1}.
//
// Caller must hold g.mu.
func (g *Game) autoTapCostedLocked(
	p *Player,
	cost ParsedCost,
	xValue int,
	excluded map[uuid.UUID]bool,
	wish *autoTapWish,
) (tapPlan, bool) {
	return g.autoTapCostedKeepingLocked(p, cost, xValue, excluded, wish, nil)
}

// cheapSource is the candidate filter of #6779's costed retry: every
// candidate that is not dear (dearSource).
func cheapSource(s tapSource) bool { return !dearSource(s) }

// plainSource is the candidate filter of #6834's costed retry: a cheap
// candidate (cheapSource) with no Keep rank (#6690), so the plan it
// finds leaves every utility land, rock and mana creature untapped.
// tap63 (#8484): nor a row that removes a counter (keepLike), so the
// retry does not trade Birds of Paradise's tap for a Vivid land's charge
// counter.
func plainSource(s tapSource) bool { return cheapSource(s) && !s.keepLike() }

// keepLike reports whether booking the candidate spends what #6690's Keep
// steps weigh: a tap of a utility source or a mana creature (Keep), or a
// counter removed from its source (SpendsCounter, tap63 #8484). A tap
// comes back next turn and a counter does not, so a counter row counts
// at least as dear as a Keep source, and between the two the order
// (SpendsCounter above Keep in both comparators) decides.
func (s tapSource) keepLike() bool { return s.Keep != keepPlain || s.SpendsCounter }

// autoTapCostedKeepingLocked is autoTapCostedLocked over the candidates
// `keep` accepts (every candidate when it is nil). #6779's retry passes
// cheapSource, so a painland's {C} may still fund a Signet while its
// coloured half, which costs life, may not.
func (g *Game) autoTapCostedKeepingLocked(
	p *Player,
	cost ParsedCost,
	xValue int,
	excluded map[uuid.UUID]bool,
	wish *autoTapWish,
	keep func(tapSource) bool,
) (tapPlan, bool) {
	if p == nil {
		return nil, false
	}
	return g.autoTapCostedPooledLocked(p, p.ManaPool, cost, xValue, excluded, wish, keep)
}

// autoTapCostedPooledLocked is autoTapCostedKeepingLocked with `pool` as
// the floating mana the plan may spend: the player's own pool for a
// payment, none for #6858's question whether a held card could be paid
// for from the sources a payment leaves (heldJudge.payable), where the
// pool is the payment's and empties at the end of the step.
func (g *Game) autoTapCostedPooledLocked(
	p *Player,
	pool ManaPool,
	cost ParsedCost,
	xValue int,
	excluded map[uuid.UUID]bool,
	wish *autoTapWish,
	keep func(tapSource) bool,
) (tapPlan, bool) {
	if p == nil || g.producesManaReplacementsExistLocked() {
		return nil, false
	}
	// #3874: no restricted output in a costed plan. The solver books a
	// source's mana either to the cost or to fund a Signet's {1}, and
	// restricted mana may pay only the spell: the executor's funding
	// walk refuses it (payPlannedManaCostLocked), so a plan that booked
	// it there would be refused after planning. Weaker, never wrong.
	wish = wish.withoutRestricted()
	gathered := gatherSources(g, p.ID, excluded, wish, true)
	// tap57: a row that costs more than it makes but makes a colour
	// (School of the Unseen's "{2}, {T}: Add one mana of any color") is
	// tried only when the search without it finds no plan, so every
	// payment the planner made before is made exactly as before.
	// The search sorts and filters its candidates in place, and so does
	// netPositiveCosted, so each pass gets its own copy.
	lossy := lossyColorCosted(gathered)
	positive := netPositiveCosted(append([]tapSource(nil), gathered...))
	withLossy := append(append([]tapSource(nil), positive...), lossy...)
	plan, ok := g.searchCostedFromLocked(p, pool, positive, cost, xValue, excluded, wish, keep)
	if ok || len(lossy) == 0 {
		return plan, ok
	}
	return g.searchCostedFromLocked(p, pool, withLossy, cost, xValue, excluded, wish, keep)
}

// searchCostedFromLocked is autoTapCostedPooledLocked's search over the
// costed candidates `costed`, already gathered and pruned.
//
// Caller must hold g.mu.
func (g *Game) searchCostedFromLocked(
	p *Player,
	pool ManaPool,
	costed []tapSource,
	cost ParsedCost,
	xValue int,
	excluded map[uuid.UUID]bool,
	wish *autoTapWish,
	keep func(tapSource) bool,
) (tapPlan, bool) {
	if len(costed) == 0 {
		return nil, false
	}
	ordinary := gatherWishedSources(g, p.ID, excluded, wish)
	if keep != nil {
		costed, ordinary = keepSources(costed, keep), keepSources(ordinary, keep)
		if len(costed) == 0 {
			return nil, false
		}
	}
	// #6780: refused before the search when the costed sources, the
	// ordinary ones and the floating pool together cannot pay the cost
	// even with every mana ability's own cost waived.
	all := append(append(append([]tapSource(nil), costed...), ordinary...), floatingSources(pool)...)
	if planCannotExist(all, cost, xValue, false) {
		return nil, false
	}
	// #6690: the gather order, for the fallback in the old order.
	unkeptCosted := append([]tapSource(nil), costed...)
	unkeptOrdinary := append([]tapSource(nil), ordinary...)
	sortTapSources(costed)
	sortTapSources(ordinary)
	plan, ok, exhausted := g.searchCostedLocked(p, pool, costed, ordinary, cost, xValue, wish)
	if !ok && !exhausted {
		// tap81 (#9110): restricted mana that may fund the chain, tried
		// only when the search without it found no plan, so every plan
		// made before is made exactly as before.
		if funders := g.costedFundersLocked(p, costed, ordinary, excluded, keep); len(funders) > 0 {
			return g.searchCostedFundedLocked(p, pool, costed, ordinary, funders, cost, xValue, wish)
		}
	}
	if ok || !exhausted {
		return plan, ok
	}
	// #6690: the search budget ran out in the Keep order. The candidates
	// are the same either way, so a plan the old order found within its
	// budget is looked for again in that order.
	if kc, ko := withoutKeep(unkeptCosted), withoutKeep(unkeptOrdinary); !kc && !ko {
		return nil, false
	}
	sortTapSources(unkeptCosted)
	sortTapSources(unkeptOrdinary)
	plan, ok, _ = g.searchCostedLocked(p, pool, unkeptCosted, unkeptOrdinary, cost, xValue, wish)
	return plan, ok
}

// keepSources is the candidates of `sources` that `keep` accepts, in
// order.
func keepSources(sources []tapSource, keep func(tapSource) bool) []tapSource {
	out := sources[:0:0]
	for _, s := range sources {
		if keep(s) {
			out = append(out, s)
		}
	}
	return out
}

// searchCostedLocked is autoTapCostedLocked's chain search over sources
// already gathered and sorted. exhausted reports a failure that ran out
// of search budget rather than of candidates. `pool` is the floating
// mana it may spend (autoTapCostedPooledLocked).
func (g *Game) searchCostedLocked(p *Player, pool ManaPool, costed, ordinary []tapSource, cost ParsedCost, xValue int, wish *autoTapWish) (tapPlan, bool, bool) {
	plan, ok, exhausted, _ := searchCostedChains(costed, ordinary, floatingSources(pool), cost, xValue, autoTapSpendBudget(g, p.ID, wish), AutoTapBudget, wish.keepColors())
	return plan, ok, exhausted
}

// searchCostedChains is searchCostedLocked's search over every chain of
// costed sources, shortest first, with `budget` nodes. It also returns
// the budget left, which the twin skip must leave as it was
// (autotap_costed_twins.go).
//
// tap80 (#9051): `keep` is the colours the payer's held cards need
// (spendWish.keep); the solved chain's generic funding avoids them
// (keepFunding). Zero for every payment but an auto-paid cast.
func searchCostedChains(costed, ordinary, floating []tapSource, cost ParsedCost, xValue int, painBudget spendBudget, budget int, keep [5]int) (tapPlan, bool, bool, int) {
	return searchCostedChainsFunded(costed, ordinary, floating, nil, cost, xValue, painBudget, budget, keep)
}

// searchCostedChainsFunded is searchCostedChains with `funders`
// (costedFunder, tap81): sources that may fund a chain member and never
// pay the cost.
func searchCostedChainsFunded(costed, ordinary, floating []tapSource, funders []costedFunder, cost ParsedCost, xValue int, painBudget spendBudget, budget int, keep [5]int) (tapPlan, bool, bool, int) {
	keys := make([]string, len(costed))
	for i := range costed {
		keys[i] = costedShapeKey(costed[i])
	}
	chosen := make([]bool, len(costed))
	var seq []int
	twins := &costedTwins{ordinary: ordinary, start: budget}

	var try func(size int) (tapPlan, bool)
	try = func(size int) (tapPlan, bool) {
		if budget <= 0 {
			return nil, false
		}
		if len(seq) == size {
			return solveCostedChain(costed, seq, ordinary, floating, funders, cost, xValue, painBudget, &budget, twins, keep)
		}
		for i := range costed {
			if chosen[i] || chainHasCard(costed, seq, costed[i].CardID) {
				continue
			}
			// Two candidates of one shape are one choice: take them in
			// index order only.
			if earlierSameShapeFree(keys, chosen, i) {
				continue
			}
			chosen[i] = true
			seq = append(seq, i)
			if plan, ok := try(size); ok {
				return plan, true
			}
			seq = seq[:len(seq)-1]
			chosen[i] = false
			if budget <= 0 {
				return nil, false
			}
		}
		return nil, false
	}
	bound := ordinary
	if len(funders) > 0 {
		bound = append(append([]tapSource(nil), ordinary...), fundersSources(funders)...)
	}
	for size := minCostedChain(costed, bound, floating, cost, xValue); size <= len(costed) && size <= maxCostedChain; size++ {
		if plan, ok := try(size); ok {
			return plan, true, false, budget
		}
		if budget <= 0 {
			break
		}
	}
	return nil, false, budget <= 0, budget
}

// netPositiveCosted drops a costed candidate that makes fewer mana
// than it costs: activating it can only shrink the pool, so no plan
// needs it.
func netPositiveCosted(in []tapSource) []tapSource {
	out := in[:0]
	for _, s := range in {
		if len(s.Slots) >= s.Cost.Generic+len(s.Cost.Required) {
			out = append(out, s)
		}
	}
	return out
}

// lossyColorCosted is the costed candidates netPositiveCosted drops
// that still make a colour (tap57). "{2}, {T}: Add one mana of any
// color" (School of the Unseen, Celestial Prism) shrinks the pool but
// changes its colour, so two Forests and School of the Unseen pay {U}.
// The costed planner adds them only as its last try.
func lossyColorCosted(in []tapSource) []tapSource {
	var out []tapSource
	for _, s := range in {
		if len(s.Slots) < s.Cost.Generic+len(s.Cost.Required) && makesAColor(s.Slots) {
			out = append(out, s)
		}
	}
	return out
}

// makesAColor reports whether any of the slots can make a white, blue,
// black, red or green mana.
func makesAColor(slots []ProducedManaEntry) bool {
	for _, slot := range slots {
		for _, o := range slot.Options {
			switch o {
			case "W", "U", "B", "R", "G":
				return true
			}
		}
	}
	return false
}

// floatingSources is the floating pool as costed-solver sources: one
// single-slot source per unrestricted, rider-free mana (N per run,
// #3041). Restricted
// mana is left out of the plan's arithmetic entirely; it stays in the
// pool for the payment that may spend it.
func floatingSources(pool ManaPool) []tapSource {
	var out []tapSource
	for _, tok := range pool {
		if len(tok.Restrictions) > 0 || len(tok.Riders) > 0 || tok.Color == "" {
			continue
		}
		for range tok.N() {
			out = append(out, tapSource{
				CardID: tok.Source,
				Slots:  []ProducedManaEntry{{Options: []string{tok.Color}}},
				// #5986: floating snow mana still pays an {S}.
				Snow: tok.SourceKinds.Has(ManaSourceSnow),
			})
		}
	}
	return out
}

// costedShapeKey names everything about a costed candidate the search
// can tell apart, so two Orzhov Signets are tried in one order only.
func costedShapeKey(s tapSource) string {
	var b strings.Builder
	b.WriteString(s.Cost.String())
	for _, slot := range s.Slots {
		b.WriteString("|")
		b.WriteString(strings.Join(slot.Options, ","))
	}
	b.WriteString("|" + s.OneColor + "|" + strings.Join(s.DifferentColors, ",") + "|" + strconv.Itoa(s.Pain) + "|" + strconv.Itoa(s.Energy))
	for _, bit := range []bool{s.Frozen, s.Sacrifices, s.SacrificesCreature, s.SacrificesLand, s.Wanted, s.GrantedCreature, s.Table, s.Depletes} {
		if bit {
			b.WriteString("1")
		} else {
			b.WriteString("0")
		}
	}
	return b.String()
}

// earlierSameShapeFree reports whether a candidate before i has i's
// shape and is not in the chain yet.
func earlierSameShapeFree(keys []string, chosen []bool, i int) bool {
	for j := 0; j < i; j++ {
		if keys[j] == keys[i] && !chosen[j] {
			return true
		}
	}
	return false
}

// chainHasCard reports whether a permanent is already in the chain
// (one permanent offers one candidate per ability, and taps once).
func chainHasCard(costed []tapSource, seq []int, id uuid.UUID) bool {
	for _, i := range seq {
		if costed[i].CardID == id {
			return true
		}
	}
	return false
}

// solveCostedChain searches for a plan with this chain of costed
// sources behind the ordinary ones. `twins` is the search's twin
// classes (autotap_costed_twins.go), shared by its chains.
func solveCostedChain(
	costed []tapSource,
	seq []int,
	ordinary, floating []tapSource,
	funders []costedFunder,
	cost ParsedCost,
	xValue int, painBudget spendBudget,
	budget *int,
	twins *costedTwins,
	keep [5]int,
) (tapPlan, bool) {
	m := len(seq)
	s := &costedSolver{
		twins:        twins,
		m:            m,
		taken:        map[uuid.UUID]bool{},
		spellGeneric: cost.GenericWithX(xValue),
		costGeneric:  make([]int, m),
		pain:         painBudget,
		budget:       budget,
	}
	for _, i := range seq {
		s.taken[costed[i].CardID] = true
	}
	for _, f := range floating {
		s.add(costedSrc{tapSource: f, pos: posFloating, ord: -1}, true)
	}
	for oi, o := range ordinary {
		if s.taken[o.CardID] {
			continue
		}
		s.add(costedSrc{tapSource: o, pos: posOrdinary, ord: oi}, false)
	}
	for _, f := range funders {
		if !s.taken[f.CardID] && f.fundsChain(costed, seq) {
			s.add(costedSrc{tapSource: f.tapSource, pos: posOrdinary, ord: -1, fundsOnly: true}, false)
		}
	}
	for j, i := range seq {
		s.add(costedSrc{tapSource: costed[i], pos: j, ord: -1}, true)
		s.pain.spend(costed[i])
		s.costGeneric[j] = costed[i].Cost.Generic
		for _, r := range costed[i].Cost.Required {
			s.reqs = append(s.reqs, ownedReq{req: r, owner: j})
		}
	}
	if s.pain.overdrawn() {
		return nil, false
	}
	for _, r := range widenedLast(cost.Required) {
		s.reqs = append(s.reqs, ownedReq{req: r, owner: m})
	}
	if !s.colored(0) {
		return nil, false
	}
	s.keepFunding(keep)
	return s.plan(), true
}

// add appends a source; `used` marks one the plan spends whatever the
// search decides (floating mana, a chain member).
func (s *costedSolver) add(src costedSrc, used bool) {
	s.srcs = append(s.srcs, src)
	s.used = append(s.used, used)
	n := len(src.Slots)
	s.consumed = append(s.consumed, make([]bool, n))
	owners := make([]int, n)
	for k := range owners {
		owners[k] = -1
	}
	s.owner = append(s.owner, owners)
	s.color = append(s.color, make([]string, n))
	s.gen = append(s.gen, make([]bool, n))
	c, ok := s.cardIdx[src.CardID]
	if !ok {
		if s.cardIdx == nil {
			s.cardIdx = map[uuid.UUID]int{}
		}
		c = len(s.held)
		s.cardIdx[src.CardID] = c
		s.held = append(s.held, s.taken[src.CardID])
	}
	s.card = append(s.card, c)
}

// isTaken reports whether permanent `id` is in the plan: a chain member
// or a source the search spends.
func (s *costedSolver) isTaken(id uuid.UUID) bool {
	if c, ok := s.cardIdx[id]; ok {
		return s.held[c]
	}
	return s.taken[id]
}

func (s *costedSolver) use(i int) {
	s.used[i] = true
	s.held[s.card[i]] = true
	s.pain.spend(s.srcs[i].tapSource)
}

func (s *costedSolver) unuse(i int) {
	s.used[i] = false
	s.held[s.card[i]] = false
	s.pain.refund(s.srcs[i].tapSource)
}

func (s *costedSolver) book(i, k, owner int, color string) {
	s.consumed[i][k] = true
	s.owner[i][k] = owner
	s.color[i][k] = color
}

func (s *costedSolver) unbook(i, k int) {
	s.consumed[i][k] = false
	s.owner[i][k] = -1
	s.color[i][k] = ""
	s.gen[i][k] = false
}

// usable reports whether an unused ordinary source may join the plan:
// its permanent is not already in it, and the pain budget covers it.
func (s *costedSolver) usable(i int) bool {
	src := &s.srcs[i]
	return src.pos == posOrdinary && !s.held[s.card[i]] && s.pain.covers(src.tapSource)
}

// colored places coloured requirement ri and every one after it, then
// the generic ones (see the file comment).
func (s *costedSolver) colored(ri int) bool {
	if *s.budget <= 0 {
		return false
	}
	*s.budget--
	if ri == len(s.reqs) {
		return s.generic()
	}
	r := s.reqs[ri]
	// #3604: a source the plan already spends is tried before one it
	// would have to tap. The chain members and the floating pool are
	// used from the start, so this is what makes a filter land fill
	// BOTH of its own slots with the {W}{W} the spell asked for rather
	// than book one and tap a further land for the other (the second
	// slot then floats a colour nobody asked for). Both passes try every
	// source, so which plans exist is unchanged; only the first one found.
	// perf6: an unused ordinary candidate whose twin (costedTwins) was
	// tried here and failed fails too, after exactly as many nodes; see
	// costedTwins for why. failed[k] is that count for twin key k, or -1.
	var failed []int
	for pass := 0; pass < 2; pass++ {
		for i := range s.srcs {
			// The cycle rule: only mana made before the owner pays it.
			if s.srcs[i].pos >= r.owner || (s.srcs[i].fundsOnly && r.owner == s.m) {
				continue
			}
			wasUsed := s.used[i]
			if wasUsed != (pass == 0) {
				continue
			}
			if !wasUsed && !s.usable(i) {
				continue
			}
			key := -1
			if !wasUsed {
				key = s.twinKey(i)
			}
			if key >= 0 {
				if failed == nil {
					failed = s.twins.blank(ri)
				}
				if n := failed[key]; n >= 0 {
					if *s.budget < n {
						*s.budget = 0
						return false
					}
					*s.budget -= n
					if *s.budget <= 0 {
						return false
					}
					continue
				}
			}
			before := *s.budget
			for _, k := range matchingFreeSlots(s.srcs[i].tapSource, s.consumed[i], r.req) {
				if !wasUsed {
					s.use(i)
				}
				s.book(i, k, r.owner, slotColorFor(s.srcs[i].Slots[k], r.req))
				if s.colored(ri + 1) {
					return true
				}
				s.unbook(i, k)
				if !wasUsed {
					s.unuse(i)
				}
				if *s.budget <= 0 {
					return false
				}
			}
			if key >= 0 {
				failed[key] = before - *s.budget
			}
		}
	}
	// #1600: a widened symbol of the cost being paid that no printed
	// colour can take is paid as generic, as the ordinary solver does.
	if r.req.AnyMana && r.owner == s.m {
		s.deferred++
		if s.colored(ri + 1) {
			return true
		}
		s.deferred--
	}
	return false
}

// generic counts the generic requirements onto free slots, owner by
// owner, recruiting ordinary sources when a prefix runs short. On
// failure it undoes everything it did, so the coloured search can try
// its next placement.
func (s *costedSolver) generic() bool {
	booked := s.genBooked[:0]
	recruited := s.genRecruited[:0]
	order := s.genericOrderOnce()
	next := 0
	for owner := 0; owner <= s.m; owner++ {
		units := s.spellGeneric + s.deferred
		if owner < s.m {
			units = s.costGeneric[owner]
		}
		// perf6: the scan for owner's next free slot resumes where the
		// last one stopped. Booking only takes slots, so the first free
		// one never moves back, until a recruit adds its own.
		var colourless, any slotCursor
		colourless.end, any.end = len(s.srcs), len(s.srcs)
		for units > 0 {
			i, k := s.nextFreeSlot(owner, &colourless, true)
			if i < 0 {
				i, k = s.nextFreeSlot(owner, &any, false)
			}
			if i < 0 {
				// Recruit the next ordinary source the generic order
				// prefers; position -1 is eligible for every owner.
				r := -1
				for ; next < len(order); next++ {
					if c := order[next]; !s.used[c] && s.usable(c) && (owner < s.m || !s.srcs[c].fundsOnly) {
						r = c
						next++
						break
					}
				}
				if r < 0 {
					for n := len(booked) - 1; n >= 0; n-- {
						s.unbook(booked[n].i, booked[n].k)
					}
					for n := len(recruited) - 1; n >= 0; n-- {
						s.unuse(recruited[n])
					}
					s.genBooked, s.genRecruited = booked[:0], recruited[:0]
					return false
				}
				s.use(r)
				recruited = append(recruited, r)
				// eng29 (#9062): both cursors had run off the end, so
				// every slot but r's own is taken; the first free slot
				// of either kind is r's, as a scan from the start finds.
				colourless, any = slotCursor{slotRef{r, 0}, r + 1}, slotCursor{slotRef{r, 0}, r + 1}
				continue
			}
			s.book(i, k, owner, genericColorFor(s.srcs[i].Slots[k]))
			s.gen[i][k] = true
			booked = append(booked, slotRef{i, k})
			units--
		}
	}
	s.genBooked, s.genRecruited = booked[:0], recruited[:0]
	return true
}

// slotRef is one slot of one solver source.
type slotRef struct{ i, k int }

// slotCursor is where generic()'s scan for a free slot resumes: from
// `at`, over the sources before `end`. Every free slot it may return at
// or past `end` is known to be taken (eng29, #9062: after a recruit,
// only the recruit's slots are free).
type slotCursor struct {
	at  slotRef
	end int
}

// nextFreeSlot is the first free slot at or after from.at, of a used
// source that may pay a generic mana owner `owner` owes (colourless-only
// slots alone when `colourless`), or (-1, -1). from.at moves to it. Before
// perf6, generic() scanned every source from the start for each generic
// mana (freeSlotFor): the first colourless-only slot, else the first
// free one. Two cursors, one per kind, give the same slot. A scan stops
// at from.end, past which no source has a free slot (see slotCursor).
func (s *costedSolver) nextFreeSlot(owner int, cur *slotCursor, colourless bool) (int, int) {
	from := &cur.at
	k := from.k
	for i := from.i; i < cur.end; i, k = i+1, 0 {
		if !s.used[i] || s.srcs[i].pos >= owner || (s.srcs[i].fundsOnly && owner == s.m) {
			continue
		}
		for ; k < len(s.srcs[i].Slots); k++ {
			if s.consumed[i][k] || (colourless && !colourlessOnly(s.srcs[i].Slots[k])) {
				continue
			}
			*from = slotRef{i, k}
			return i, k
		}
	}
	*from = slotRef{len(s.srcs), 0}
	return -1, -1
}

// colourlessOnly reports whether a slot makes only {C}.
func colourlessOnly(slot ProducedManaEntry) bool {
	return len(slot.Options) == 1 && slot.Options[0] == "C"
}

// genericOrderOnce is s.genericOrder, sorted on first use. Before
// perf5 every leaf of the coloured search copied every source and sorted
// them again, which on a 40-land board was most of a payment's search.
func (s *costedSolver) genericOrderOnce() []int {
	if s.genericOrder == nil {
		plain := make([]tapSource, len(s.srcs))
		for i := range s.srcs {
			plain[i] = s.srcs[i].tapSource
		}
		s.genericOrder = orderUnusedByGenericPreference(plain, make([]bool, len(s.srcs)))
	}
	return s.genericOrder
}

// plan turns a solved search into the explicit plan the executor
// carries out: the ordinary sources, then the chain in order.
func (s *costedSolver) plan() tapPlan {
	entry := func(i int) plannedTap {
		src := s.srcs[i]
		e := plannedTap{CardID: src.CardID, OneColor: src.OneColor, DifferentColors: src.DifferentColors, Ref: src.Ref}
		// ADR 0074 amendment (#4716): the source's own slots are the
		// executor's slots; what its triggers add is booked apart, in
		// TriggerColors, for the trigger's adder.
		own := src.ownSlots()
		e.Slots = make([]plannedSlot, own)
		for k, slot := range src.Slots {
			c := s.color[i][k]
			if c == "" {
				c = genericColorFor(slot)
			}
			if k >= own {
				e.TriggerColors = append(e.TriggerColors, c)
				continue
			}
			o := s.owner[i][k]
			e.Slots[k] = plannedSlot{Color: c, Funds: o >= 0 && o < s.m}
			if src.fundsOnly && o >= 0 && o < s.m && e.FundsFor == uuid.Nil {
				e.FundsFor = s.chainCard(o)
			}
		}
		return e
	}
	var out tapPlan
	for i, src := range s.srcs {
		if src.pos == posOrdinary && s.used[i] {
			out = append(out, entry(i))
		}
	}
	for j := 0; j < s.m; j++ {
		for i, src := range s.srcs {
			if src.pos != j {
				continue
			}
			e := entry(i)
			e.Costed = true
			for fi := range s.srcs {
				for k, o := range s.owner[fi] {
					if o == j {
						e.FundedBy = append(e.FundedBy, fundToken{Source: s.srcs[fi].tokenSource(k), Color: s.color[fi][k]})
					}
				}
			}
			out = append(out, e)
		}
	}
	return out
}

// tokenSource is the source the mana of slot k is minted with: the
// candidate's permanent for its own slots, and the trigger's permanent
// for a trigger slot (ADR 0074 amendment, #4716), which is what the token
// names (addTriggeredManaLocked).
func (s tapSource) tokenSource(k int) uuid.UUID {
	if t := k - s.ownSlots(); t >= 0 && t < len(s.TriggerFrom) {
		return s.TriggerFrom[t]
	}
	return s.CardID
}

// slotColorFor is the colour a slot makes to pay a requirement: its
// first option the requirement admits by a printed colour.
func slotColorFor(slot ProducedManaEntry, req ColorRequirement) string {
	for _, opt := range slot.Options {
		if matchColor(opt, req.Options) {
			return opt
		}
	}
	return slot.Options[0]
}

// genericColorFor is the colour a slot makes for generic mana or for
// nothing in particular: colourless when it can, else its first
// option, which is the identity-first order the activation offers.
func genericColorFor(slot ProducedManaEntry) string {
	for _, opt := range slot.Options {
		if opt == "C" {
			return opt
		}
	}
	return slot.Options[0]
}

// plannedSlotColor is the colour an explicit plan (#2455) booked for
// slot si of an entry, when the plan has one for it and the slot still
// offers it. A plan whose slot count no longer matches the source's
// (a one-colour pick, or an ordinary plan with no Slots at all) has
// none, and the executor colour-picks greedily as before.
func plannedSlotColor(planned plannedTap, si, n int, options []string) (plannedSlot, bool) {
	if len(planned.Slots) != n || si < 0 || si >= n {
		return plannedSlot{}, false
	}
	ps := planned.Slots[si]
	if !colorOffered(options, ps.Color) {
		return plannedSlot{}, false
	}
	return ps, true
}

// payPlannedManaCostLocked pays a Costed plan entry's mana cost (#2455)
// out of `p`'s pool, the way ActivateManaAbility pays it: priced
// through the CR 601.2f pass, widened by a spend grant, and spent under
// the activation's own context. It spends the tokens the plan named
// (`funded`) when they pay the cost, and the pool as a whole only when
// they do not, so the mana the plan meant for the spell stays in the
// pool. Returns the tokens spent, or false with the pool untouched.
//
// Caller must hold g.mu.
func (g *Game) payPlannedManaCostLocked(p *Player, source Card, ab *ManaAbilityShape, funded []fundToken, ahead int) ([]ManaToken, bool) {
	// #9960: `ahead` is the artifact activations the payment has made
	// before this one and not yet recorded (artifactActivationsAheadLocked).
	priced, err := g.manaAbilityManaCostAfterLocked(p.ID, source, *ab, ahead)
	if err != nil {
		return nil, false
	}
	ctx := ManaSpendForAbility(source)
	cost := g.costAsPaidByLocked(p.ID, ctx, priced, 0)
	if cost.Empty() {
		return nil, true
	}
	rest := append(ManaPool(nil), p.ManaPool...)
	var named ManaPool
	for _, f := range funded {
		for i, tok := range rest {
			// tapaudit18 (#7424): a token with a spend rider is spent
			// here as the plan named it. No rider fires on a mana
			// ability's own cost (mana_spend_rider.go), and the solver
			// books such a source to fund one like any other, so passing
			// it over left the pool as a whole to pay the cost: Faceless
			// Haven's {S}{S}{S} funded Arcum's Astrolabe from Path of
			// Ancestry's {W} (scry rider), the walk spent the Haven's
			// snow {C} instead, and the activation the move list offered
			// was refused (seed 104500).
			// tap81 (#9110): restricted mana is spent here only when the
			// activation admits it (a Powerstone's {C} funding a Signet).
			if tok.Source != f.Source || tok.Color != f.Color || (len(tok.Restrictions) > 0 && !ctx.allows(tok.Restrictions)) {
				continue
			}
			// One mana off the run (#3041): the run shrinks, and only
			// a run of one leaves the pool.
			named = append(named, tok.withN(1))
			if n := tok.N(); n > 1 {
				rest[i] = tok.withN(n - 1)
			} else {
				rest = append(rest[:i], rest[i+1:]...)
			}
			break
		}
	}
	if spent, ok := named.SpendManaFor(cost, 0, ctx); ok {
		pool := append(rest, named...)
		if len(pool) == 0 {
			pool = nil
		}
		p.ManaPool = pool
		return spent, true
	}
	return p.ManaPool.SpendManaFor(cost, 0, ctx)
}

// minCostedChain is the shortest chain searchCostedChains need try
// (judged97): no chain shorter makes the mana the cost needs, so the
// search skips those lengths instead of spending its budget on them.
//
// The Ur-Dragon's {6}{W}{U}{B}{R}{G} beside six lands, four Signets and
// a Talisman of Curiosity is eleven mana from eleven sources, and every
// Signet has to be in the chain. The search tried every chain of one,
// two and three Signets first, none of which can make eleven mana, and
// ran out of AutoTapBudget before it reached the four that pay: the
// move list dropped the cast the bot had just cast two rocks for.
//
// The bound counts, never undercounts, what a chain of k costed sources
// can make: every ordinary permanent's most productive candidate, the
// floating mana, and the k largest net gains (mana made less mana owed)
// among the costed candidates. A permanent that is both an ordinary and
// a costed candidate is counted twice, which only lowers the bound. So
// a length is skipped only when no chain of it could pay, every plan the
// search found before is found again in the same order, and a search
// that ran out of budget on the short chains now reaches the long ones.
func minCostedChain(costed, ordinary, floating []tapSource, cost ParsedCost, xValue int) int {
	need := cost.totalManaWithX(xValue)
	have := len(floating)
	best := map[uuid.UUID]int{}
	for _, o := range ordinary {
		best[o.CardID] = max(best[o.CardID], len(o.Slots))
	}
	for _, n := range best {
		have += n
	}
	if have >= need {
		return 1
	}
	gains := make([]int, 0, len(costed))
	for _, c := range costed {
		if g := len(c.Slots) - c.Cost.Generic - c.Cost.requiredCount(); g > 0 {
			gains = append(gains, g)
		}
	}
	slices.Sort(gains)
	slices.Reverse(gains)
	for k, g := range gains {
		have += g
		if have >= need {
			return k + 1
		}
	}
	// No chain makes enough; the search tries the longest and fails as
	// before.
	return max(1, min(len(costed), maxCostedChain))
}
