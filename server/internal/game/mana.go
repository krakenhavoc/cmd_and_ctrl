package game

import (
	"math/bits"
	"strconv"

	"github.com/google/uuid"
)

// mana.go is the per-player mana economy: a `ManaPool` slice of
// `ManaToken` RUNS (#3041), each standing for Count identical mana,
// with the helpers the cost validator + auto-tapper consume. The pool
// is a SLICE, not a multiset, so:
//   - Insertion order is observable (S15+ pain-source preview, S17+
//     filter-land sub-payment routing).
//   - Each run can carry its own restrictions independently of
//     other same-color runs (Cavern of Souls' tribe restriction
//     when it lands, snow-source tagging if S17 enforces it).
//
// Runs, not one token per mana (#3041): a Marwyn at a million power
// taps for a million {G}, and a pool of a million 90-byte tokens made
// every undo entry, restore point and view of the table cost hundreds
// of megabytes. AddMana merges a token into the LAST run when the two
// are the same mana in every respect but the count (sameRun), so
// insertion order is kept and nothing that tells mana apart is lost.
// The rule every helper here keeps is EXPANSION EQUIVALENCE: expand
// each run into Count copies and the result is exactly what the
// one-token-per-mana pool would have done.
//
// The pool is per-player. Pool-wide invariants (CR 106.4 "empty at
// end of step") are enforced from the step-advance path, not on the
// pool struct itself.
//
// Added in S15 sub-PR 2.

// ManaToken is one unit of mana sitting in a player's pool. Color
// is one of "W"/"U"/"B"/"R"/"G"/"C". Source is the permanent that
// produced it (uuid.Nil when produced by a non-card affordance like
// the admin "give mana" debug action that may land later).
// Restrictions is a list of opaque tags the cost validator can
// honour ("cast_creature_only", "spend_on_X_type"). Empty for
// vanilla basics + Sol Ring; populated by S22's Cavern-of-Souls-
// style cards.
type ManaToken struct {
	Color        string
	Source       uuid.UUID
	Restrictions []string

	// SourceKinds is what the producing permanent WAS when this mana
	// was made (#1212, mana_source.go): snow, Treasure, creature,
	// land, artifact, enchantment.
	//
	// A snapshot rather than a second look through Source, because
	// the commonest reader asks about a source that is gone. A
	// Treasure sacrifices itself to pay for its own mana ability, so
	// "if mana from a Treasure was spent to cast it" is asked of a
	// permanent that has ceased to exist (CR 111.7) — the uuid names
	// nothing and a lookup would answer no. Zero for a mana that came
	// from something that is not a permanent.
	SourceKinds ManaSourceKinds

	// Rainbow is S8-19's ManaSourceRainbow for this mana: its source could
	// add two or more colours, so it pays a {Z}. Kept out of SourceKinds,
	// whose recorded value every existing snapshot fixes, and read with it
	// through Kinds. Additive.
	Rainbow bool `json:",omitempty"`

	// LifeLoss is ManaSourceLifeLoss for this mana (S82 seam S11-08): the
	// mana ability that made it caused its controller to lose life
	// (Yawgmoth's Day Planner). Kept out of SourceKinds like Rainbow, and
	// read with it through Kinds. Additive.
	LifeLoss bool `json:",omitempty"`

	// Riders are what this mana does WHEN IT IS SPENT (#1547,
	// mana_spend_rider.go): Cavern of Souls' "that spell can't be
	// countered", Pyromancer's Goggles' copy, Hall of the Bandit Lord's
	// haste. Copied from the ability at mint, fired when the token pays
	// for a spell or ability its filter admits, and stamped Applied on
	// the copy in StackItem.Paid.Mana. Nil for ordinary mana.
	Riders []ManaSpendRider `json:"riders,omitempty"`

	// Count is how many identical mana this entry stands for (#3041).
	// 0 and 1 both mean one, and a run of one is always written as 0,
	// so a single token, its JSON and every older restore point read
	// exactly as they did before runs existed. Read it through N, never
	// directly. A token with Riders is never merged, so its Count is
	// always one: a rider fires per production and is stamped Applied
	// on the copy that paid (mana_spend_rider.go).
	Count int `json:"count,omitempty"`

	// ForX is set on a SPENT run that paid for the {X} part of the
	// cost, as opposed to the rest of it (#3941, ADR 0068 amendment
	// 2026-10-16). The pool solver is the one place that knows which
	// requirement a mana was matched to, so it writes the match here,
	// and a resolving spell reads "the amount of {B} spent on X" as a
	// fact (ManaSpent.OnX). Never set on mana in a pool: only on the
	// tokens a payment returns, and on the paper mana a caster declared
	// for an X slot.
	//
	// Recorded only for the part of X a "spend only <colours> mana on X"
	// clause restricts, which the cost folds into coloured requirements
	// (spend_only.go). An unrestricted {X} is generic mana, which any
	// mana pays and the solver does not tell from the rest; no printed
	// card reads that.
	ForX bool `json:"forX,omitempty"`
}

// N is how many mana this run stands for: Count, or one when Count is
// zero.
func (t ManaToken) N() int {
	if t.Count <= 1 {
		return 1
	}
	return t.Count
}

// withN returns the run resized to n mana, written as Count 0 when n
// is one (see Count).
func (t ManaToken) withN(n int) ManaToken {
	if n <= 1 {
		t.Count = 0
	} else {
		t.Count = n
	}
	return t
}

// sameRun reports whether u can join t's run: the same mana in every
// respect a reader can tell apart. A token with spend riders never
// joins a run (see Count).
func (t ManaToken) sameRun(u ManaToken) bool {
	if t.Color != u.Color || t.Source != u.Source || t.SourceKinds != u.SourceKinds || t.Rainbow != u.Rainbow || t.LifeLoss != u.LifeLoss || t.ForX != u.ForX ||
		len(t.Riders) > 0 || len(u.Riders) > 0 || len(t.Restrictions) != len(u.Restrictions) {
		return false
	}
	for i := range t.Restrictions {
		if t.Restrictions[i] != u.Restrictions[i] {
			return false
		}
	}
	return true
}

// appendRun appends t to runs, merging it into the last run when
// sameRun allows.
func appendRun(runs []ManaToken, t ManaToken) []ManaToken {
	if n := len(runs); n > 0 && runs[n-1].sameRun(t) {
		runs[n-1] = runs[n-1].withN(runs[n-1].N() + t.N())
		return runs
	}
	return append(runs, t)
}

// TotalMana is how many mana a run slice stands for: the sum of N.
func TotalMana(runs []ManaToken) int {
	n := 0
	for _, t := range runs {
		n += t.N()
	}
	return n
}

// ManaPool is a player's current mana pool. Order matters — see the
// file-level comment. nil and len-0 are equivalent; helpers preserve
// nil-when-empty so JSON encoding stays sparse.
type ManaPool []ManaToken

// AddMana appends one or more tokens to the pool, each merged into the
// last run when it is the same mana (#3041). Empty tokens (zero Color)
// are dropped on the floor — defensive.
func (p *ManaPool) AddMana(tokens ...ManaToken) {
	for _, t := range tokens {
		if t.Color == "" {
			continue
		}
		*p = appendRun(*p, t)
	}
}

// Total is how many mana the pool holds. len(pool) is how many RUNS
// it holds (#3041), which is not the same thing.
func (p ManaPool) Total() int { return TotalMana(p) }

// Units is the pool one token per mana, in order: each run expanded
// into N copies of itself with Count cleared. It costs O(mana), so it
// is for tests and for readers that know the pool is small; the
// engine's own readers walk the runs.
func (p ManaPool) Units() []ManaToken {
	return unitsOf(p)
}

// unitsOf expands runs one token per mana (see Units).
func unitsOf(runs []ManaToken) []ManaToken {
	var out []ManaToken
	for _, t := range runs {
		one := t.withN(1)
		for range t.N() {
			out = append(out, one)
		}
	}
	return out
}

// CountColor is how many mana of one symbol the pool holds.
func (p ManaPool) CountColor(symbol string) int {
	n := 0
	for _, t := range p {
		if t.Color == symbol {
			n += t.N()
		}
	}
	return n
}

// EmptyPool drops every token. Used by the step-advance hook
// (CR 106.4: pools empty at end of step / phase). Returns how many
// mana were cleared so callers can emit one event per drop if they
// want (the engine emits a single EventManaPoolEmptied per affected
// player today).
func (p *ManaPool) EmptyPool() int {
	n := p.Total()
	*p = nil
	return n
}

// CanPay reports whether the pool currently holds enough mana to
// cover `cost`, spending only UNRESTRICTED tokens. Dry-run; does not
// mutate the pool.
//
// Prefer CanPayFor: this shorthand passes the zero spend context,
// which no restriction matches, so a pool of Ancient Ziggurat mana
// reads as empty here. That is the safe default for a caller with no
// object in hand — see mana_restriction.go — but every real payment
// path knows what it is paying for and should say so.
//
// `xValue` is the announce-time X value the caller picked; the
// pool needs cost.GenericWithX(xValue) generic-tradeable
// mana. Pass 0 for spells without X.
func (p ManaPool) CanPay(cost ParsedCost, xValue int) bool {
	return p.CanPayFor(cost, xValue, ManaSpendContext{})
}

// CanPayFor is CanPay with a spend context — the object the mana is
// being paid for. Tokens whose Restrictions the context does not
// satisfy are invisible to the solver.
//
// Algorithm: greedy, restriction-first. For each ColorRequirement in
// cost.Required, find the most-restricted SPENDABLE matching token
// (the token with the fewest remaining ways to be useful), so a
// creature spell paid out of a pool holding both a Ziggurat {G} and a
// Forest {G} burns the Ziggurat mana — which is the play a human
// makes, and the only one that doesn't waste it. Then satisfy generic
// from whatever's left, taking colorless first to preserve colored
// for later costs.
//
// S32 / #352: before this, the restriction-first wording in the
// comment described an intent the code never had — every token
// compared equal because nothing ever set Restrictions.
func (p ManaPool) CanPayFor(cost ParsedCost, xValue int, ctx ManaSpendContext) bool {
	_, _, ok := p.attemptSpend(cost, xValue, ctx, SpendPreserveColors)
	return ok
}

// ManaSpendStrategy chooses HOW the solver pays the generic half of a
// cost when it has a choice (#761). It never changes WHETHER a cost is
// payable: the coloured-requirement pass is identical under both
// strategies, and the generic pass walks every colour bucket either
// way — only the order within it differs. A solver whose preferences
// could make a payable cost unpayable is one nobody can reason about.
type ManaSpendStrategy uint8

const (
	// SpendPreserveColors is the default and the behaviour every
	// payment had before #761: colourless first, then W U B R G, so
	// the coloured mana survives for the next spell. It is the right
	// instinct for almost every cast.
	SpendPreserveColors ManaSpendStrategy = iota

	// SpendDistinctColors pays the generic half with a colour it has
	// not spent yet whenever it can. Converge (CR 207.2c) and
	// sunburst (CR 702.44) count the COLOURS spent, so the ordinary
	// instinct is exactly backwards for them: a Painful Truths paid
	// out of a five-colour pool should spend five colours, not three
	// colourless and a Swamp.
	//
	// Chosen by the SPELL — effects.Spec.WantsDistinctColors, read
	// through CatalogWantsDistinctColors — and not by the player, so
	// CR 601.2h's "the player chooses which mana to spend" is still
	// the engine choosing well rather than a prompt.
	SpendDistinctColors
)

// SpendManaForWith is SpendManaFor with an explicit strategy, and
// returns the tokens it spent (#761). The tokens are the record every
// converge, sunburst and adamant card reads; they are returned rather
// than stamped anywhere here, because the pool does not know what it
// is paying for.
func (p *ManaPool) SpendManaForWith(cost ParsedCost, xValue int, ctx ManaSpendContext, strategy ManaSpendStrategy) ([]ManaToken, bool) {
	remaining, spent, ok := p.attemptSpend(cost, xValue, ctx, strategy)
	if !ok {
		return nil, false
	}
	*p = remaining
	return spent, true
}

// SpendMana attempts to deduct `cost` from the pool using only
// unrestricted tokens. On success, the pool is mutated and the method
// returns true. On failure, the pool is left unchanged. Caller
// usually calls CanPay first for a dry-run, then SpendMana to commit;
// this two-step shape keeps the "warn-and-proceed" sandbox path (S15
// sub-PR 3) cheap.
//
// Prefer SpendManaFor — same reasoning as CanPay vs CanPayFor.
func (p *ManaPool) SpendMana(cost ParsedCost, xValue int) bool {
	_, ok := p.SpendManaFor(cost, xValue, ManaSpendContext{})
	return ok
}

// SpendManaFor is SpendMana with a spend context. Pair it with the
// CanPayFor that gated the payment: calling CanPayFor with one
// context and SpendManaFor with another would let a restricted token
// pay for something it was checked against differently.
//
// Since #761 it returns the TOKENS it spent alongside the bool. The
// pool is where that fact exists and nowhere else — a moment later the
// tokens are gone and the Treasure that made one may be in a graveyard
// — so every payment path records what it gets back on the
// announcement's PaidCost.
func (p *ManaPool) SpendManaFor(cost ParsedCost, xValue int, ctx ManaSpendContext) ([]ManaToken, bool) {
	return p.SpendManaForWith(cost, xValue, ctx, SpendPreserveColors)
}

// attemptSpend is the shared core of CanPayFor + SpendManaFor.
// Returns (remaining-pool, spent-runs, true) on success, (nil, nil,
// false) on failure. Never mutates or aliases the caller's slice.
//
// #761: the SPENT half is the point of the second return value. The
// pool is the only place the fact exists — a moment later the tokens
// are gone — and converge, sunburst, adamant and "if no mana was
// spent" all read it off the announcement's PaidCost.
//
// #3041: it works on RUNS, booking a count per run in `used`, so it
// costs O(runs × requirements) and not O(mana). What it spends is
// exactly what the one-token-per-mana solver spent, expanded.
func (p ManaPool) attemptSpend(cost ParsedCost, xValue int, ctx ManaSpendContext, strategy ManaSpendStrategy) (ManaPool, []ManaToken, bool) {
	used, xUsed, short := p.allocate(cost, xValue, ctx, strategy)
	if short {
		return nil, nil, false
	}
	out, spent := p.split(used, xUsed)
	return out, spent, true
}

// allocate books, run by run, the mana this pool would spend on `cost`
// and reports whether any of the cost was left unpaid (`short`). It is
// attemptSpend's solver and SpendWhatPaysForWith's. When the pool
// cannot cover the cost, the bookings are the most of it the pool can
// legally pay, under the same restrictions, order and strategy a funded
// payment uses (#3844); when it can, they are exactly the funded
// payment.
func (p ManaPool) allocate(cost ParsedCost, xValue int, ctx ManaSpendContext, strategy ManaSpendStrategy) (used, xUsed []int, short bool) {
	used, xUsed, unpaid, need := p.allocateRest(cost, xValue, ctx, strategy)
	return used, xUsed, len(unpaid) > 0 || need > 0
}

// allocateRest is allocate, also reporting WHAT it left unpaid: the
// coloured requirements no mana could take, and how much of the
// any-mana demand (generic, X, and widened slots) is still owed. That
// remainder is the shortfall a waived payment declares on paper
// (#3855, paper_payment.go). The unpaid requirements come back as runs
// (#3904), so a long one is one entry.
func (p ManaPool) allocateRest(cost ParsedCost, xValue int, ctx ManaSpendContext, strategy ManaSpendStrategy) (used, xUsed []int, unpaid []reqRun, need int) {
	used, xUsed, unpaid, need = p.allocateRestAsPrinted(cost, xValue, ctx, strategy)
	// tap80 (#9052): an auto-paid cast may pay a twobrid pip as two
	// generic to keep its colour for a held card (autotap_twobrid_keep.go).
	if len(unpaid) == 0 && need == 0 {
		used, xUsed = p.twobridKept(cost, xValue, ctx, strategy, used, xUsed)
		// tap84 (#9303): and a hybrid pip with a colour no held card
		// needs (autotap_hybrid_keep.go).
		used, xUsed = p.hybridKept(cost, xValue, ctx, strategy, used, xUsed)
		// tap102 (#9930): and a hybrid pip with mana the step's end
		// takes, before a colour the payer's statics keep
		// (mana_keep_spend.go).
		used, xUsed = p.hybridLasting(cost, xValue, ctx, strategy, used, xUsed)
	}
	return used, xUsed, unpaid, need
}

// allocateRestAsPrinted is allocateRest with each twobrid pip paid in its
// colour whenever that colour is there.
func (p ManaPool) allocateRestAsPrinted(cost ParsedCost, xValue int, ctx ManaSpendContext, strategy ManaSpendStrategy) (used, xUsed []int, unpaid []reqRun, need int) {
	// One pass decides which runs are legal here and in what order
	// the solver should prefer them. Every pass below walks `order`
	// rather than the pool, so the restriction-first preference
	// applies to colored requirements and to generic alike, and pool
	// insertion order still breaks ties — the auto-tapper preview
	// rendered alongside stays stable.
	return p.allocateInOrder(cost, xValue, ctx, strategy, spendOrder(p, ctx.narrowedBy(cost)))
}

// allocateInOrder is allocateRestAsPrinted walking the runs in `order`.
func (p ManaPool) allocateInOrder(cost ParsedCost, xValue int, ctx ManaSpendContext, strategy ManaSpendStrategy, order []int) (used, xUsed []int, unpaid []reqRun, need int) {
	used = make([]int, len(p))

	// Step 1 — colored requirements first (colouredPass). UNTOUCHED
	// by the spend strategy (#761), deliberately: this is the pass
	// that decides whether a cost can be paid at all, and a colour
	// preference that could steer it into a dead end would make
	// payability depend on what the spell happens to read.
	//
	// An unpaid requirement does not stop the walk (#3844): the
	// generic pass below still books what it can, so a waived payment
	// spends every mana that can pay. attemptSpend discards the
	// bookings of a short allocation, so a funded payment's answer is
	// what it always was.
	//
	// #3941: it also reports how much of each run it booked for the
	// {X} part of a spend-only cost (xUsed, nil when there is none),
	// and a spell that reads a colour spent on X (Soul Burn) has the X
	// part walk that colour's mana first.
	deferred, unpaid, xUsed := colouredPassX(p, used, order, cost.requirementRuns(), ctx.favoredOnX())
	// #4177: a {2/B} no colour paid is two generic (CR 107.4e).
	unpaid, twobridGeneric := foldUnpaidTwobrid(unpaid)
	nDeferred := reqRunsTotal(deferred)

	// Step 2 — generic requirement. Total = explicit Generic +
	// XSlots * xValue, plus the widened slots no printed colour paid
	// (#1600). The COLOUR ORDER is the strategy's one job:
	// colourless first to preserve colored for the next cast, or —
	// for a converge / sunburst spell — a colour this payment has
	// not spent yet, because those cards count colours rather than
	// mana. Every bucket is walked either way, so the answer to
	// "payable?" is the same under both.
	need = satAddMana(satAddMana(cost.GenericWithX(xValue), nDeferred), twobridGeneric)
	// #2170: mana that can't pay generic costs may still pay the
	// slots that only LOOK generic here — a widened coloured symbol
	// and a coloured symbol a cast permission folded into Generic. It
	// is spent on those first, because it can pay nothing else, and
	// never reaches the generic loops below.
	need -= spendNoGenericSlots(p, used, order, noGenericSlots(cost, nDeferred))
	if need > 0 && strategy == SpendDistinctColors {
		// One colour at a time, because the question is about the SET
		// of colours: a bucket loop that emptied {W} before touching
		// {U} would pay a two-generic cost out of two Plains and
		// converge for one.
		spentColors := make(map[string]bool, 5)
		for i, tok := range p {
			if used[i] > 0 && isColorSymbol(tok.Color) {
				spentColors[tok.Color] = true
			}
		}
		for need > 0 {
			idx, fresh := pickDistinctColor(p, used, order, spentColors)
			if idx < 0 {
				break
			}
			// A fresh colour is taken one mana at a time, since the
			// next pick wants a different one. Any other pick is the
			// one the one-token solver would have made again and
			// again until the run ran out or the need did: no colour
			// becomes fresh by spending, and the run stays first in
			// its tier while it has mana.
			take := 1
			if !fresh {
				take = min(need, p[idx].N()-used[idx])
			}
			used[idx] += take
			if isColorSymbol(p[idx].Color) {
				spentColors[p[idx].Color] = true
			}
			need -= take
		}
	} else if need > 0 {
		// #3853: mana that does something for THIS spell first, mana
		// whose rider would be wasted on it last. The same runs, only
		// walked in another order, so payability is untouched.
		need = spendGenericWished(p, used, order, need, ctx)
	}
	return used, xUsed, unpaid, need
}

// split divides each run into what `used` booked as spent and what is
// left, preserving order. Runs `order` excluded as unspendable were
// never booked and survive here, which is what has to happen: refusing
// to spend restricted mana on this cast must not delete it. The
// remaining pool is nil when nothing is left.
//
// xUsed (#3941) is how many of each run's booked mana paid the {X}
// part: they come out as their own run with ForX set, ahead of the
// run's other mana, so the record says which mana paid for what.
func (p ManaPool) split(used, xUsed []int) (ManaPool, []ManaToken) {
	out := make(ManaPool, 0, len(p))
	var spent []ManaToken
	for i, tok := range p {
		n, u := tok.N(), used[i]
		xu := 0
		if xUsed != nil {
			xu = min(xUsed[i], u)
		}
		if xu > 0 {
			x := tok.withN(xu)
			x.ForX = true
			spent = append(spent, x)
		}
		if u > xu {
			spent = append(spent, tok.withN(u-xu))
		}
		if n > u {
			out = append(out, tok.withN(n-u))
		}
	}
	if len(out) == 0 {
		return nil, spent
	}
	return out, spent
}

// SpendWhatPaysForWith spends the share of `cost` this pool can legally
// pay, and returns the tokens it spent and whether they covered the
// whole cost (#3844, ADR 0068 amendment 2026-10-15).
//
// It is the payment a WAIVED charge makes: an insufficient permissive
// pool, or a strict-mode Cast anyway. The pool pays what it can, with
// the allocation a funded payment uses (restrictions, the
// restriction-first order, the spell's colour strategy), and only the
// shortfall is waived. A pool that covers the whole cost is spent
// exactly as SpendManaForWith would spend it, and `full` is true.
//
// Mana the cost cannot use stays in the pool: a {U} floating beside a
// {R}{R} cost is not spent, and is still the player's to spend.
func (p *ManaPool) SpendWhatPaysForWith(cost ParsedCost, xValue int, ctx ManaSpendContext, strategy ManaSpendStrategy) (spent []ManaToken, full bool) {
	used, xUsed, short := p.allocate(cost, xValue, ctx, strategy)
	remaining, spent := p.split(used, xUsed)
	*p = remaining
	return spent, !short
}

// genericColorOrder is the default strategy's generic pass:
// colourless first, then W U B R G, so the coloured mana survives for
// the next spell. spendGeneric walks it for restricted mana first, then for
// the rest.
var genericColorOrder = [...]string{"C", "W", "U", "B", "R", "G"}

// spendGeneric pays up to `need` generic mana from the runs in `order`,
// restricted mana before the rest (ADR 0040 §4) and, within each, colour
// bucket by colour bucket (genericColorOrder), booking it in `used`, and
// returns how much is still owed. Restricted mana goes first whatever its
// colour: a commander's generic cost is paid with Jeweled Lotus's mana
// before Sol Ring's, since only Sol Ring's can pay for something else
// afterwards. Mana that can't pay generic costs (#2170) is skipped. Shared
// by the pool solver and MissingFor so the two cannot disagree.
func spendGeneric(pool ManaPool, used []int, order []int, need int) int {
	for _, restricted := range [...]bool{true, false} {
		for _, color := range genericColorOrder {
			for _, i := range order {
				if need == 0 {
					return 0
				}
				if pool[i].Color != color || pool[i].noGeneric() || (len(pool[i].Restrictions) > 0) != restricted {
					continue
				}
				take := min(need, pool[i].N()-used[i])
				used[i] += take
				need -= take
			}
		}
	}
	return need
}

// noGenericSlots is how many of a cost's "generic" demand a mana that
// can't pay generic costs may still pay (#2170): the widened coloured
// symbols that no printed colour paid (`deferred`) — whether the grant
// is a player's static or a cast permission's (#1928). They are
// coloured symbols in the rules (CR 107.4e, 609.4b), only represented
// as generic demand here.
func noGenericSlots(_ ParsedCost, deferred int) int {
	return deferred
}

// spendNoGenericSlots books up to n unbooked no-generic mana (in
// `order`) as spent and returns how many it took. Shared by the pool
// solver and MissingFor so the two cannot disagree.
func spendNoGenericSlots(pool ManaPool, used []int, order []int, n int) int {
	taken := 0
	for _, i := range order {
		if taken == n {
			break
		}
		if !pool[i].noGeneric() {
			continue
		}
		take := min(n-taken, pool[i].N()-used[i])
		used[i] += take
		taken += take
	}
	return taken
}

// pickDistinctColor chooses the run to pay the next generic mana from
// under SpendDistinctColors (#761), or -1 when nothing spendable is
// left, and reports whether it is a fresh colour (tier 1). Three
// tiers, in order:
//
//  1. a COLOUR this payment has not spent yet — the whole point;
//  2. colourless, which never widens the count and is the cheapest
//     thing to give up;
//  3. a colour already spent, which is the ordinary "any mana will
//     do" case.
//
// Within a tier it walks `order`, the restriction-first sequence
// every other pass uses, so the pick is deterministic and a
// restricted run is still burned before an unrestricted one.
//
// It always returns a run when one has mana left, in every tier, so
// this strategy can never fail a payment the default would have made:
// generic mana accepts any colour, so payability is a question of
// COUNT and nothing else.
func pickDistinctColor(pool ManaPool, used []int, order []int, spentColors map[string]bool) (int, bool) {
	fresh, colorless, repeat := -1, -1, -1
	for _, i := range order {
		if used[i] >= pool[i].N() || pool[i].noGeneric() {
			continue
		}
		switch {
		case isColorSymbol(pool[i].Color) && !spentColors[pool[i].Color]:
			if fresh < 0 {
				fresh = i
			}
		case pool[i].Color == "C":
			if colorless < 0 {
				colorless = i
			}
		default:
			if repeat < 0 {
				repeat = i
			}
		}
	}
	if fresh >= 0 {
		return fresh, true
	}
	if colorless >= 0 {
		return colorless, false
	}
	return repeat, false
}

// spendOrder returns the indices of the runs in `pool` that `ctx`
// permits, most-restricted first, then the mana that empties soonest
// (ManaToken.lasting), and pool order within a tier.
// Runs the context does not permit are omitted entirely — the
// solver never sees them, so they can neither pay nor be consumed.
// The mana of one run are identical, so ordering runs orders their
// mana exactly as the one-token-per-mana pool did (#3041).
//
// #9774: inside a restriction tier, and among mana that lasts as long
// (spendsBefore), mana that pays fewer of the source-kind symbols ({S},
// {L}, {Z}: symbolKindCount) comes first. Snow
// mana does everything the same colour from another source does and also
// pays an {S} (CR 107.4h), so spending it first only ever loses options:
// a snow {U} floated ahead of a plain {U} paid a Brainstorm and stranded
// a held {S} card. #3853's wish rank still runs after this, so a spell
// that reads a kind spent (#1212) takes that mana first.
func spendOrder(pool ManaPool, ctx ManaSpendContext) []int {
	order := make([]int, 0, len(pool))
	for i, tok := range pool {
		if !ctx.allowsToken(tok) {
			continue
		}
		order = append(order, i)
	}
	// Stable insertion sort by descending restriction count, then by
	// how long the mana lasts: of a Mountain's {R} and Birgi's, the
	// Mountain's is gone at the next step, so it is spent first. The
	// pool is a handful of entries in every real game, and an
	// insertion sort keeps the equal-count ordering identical to
	// pool insertion order without pulling in sort.SliceStable's
	// reflection.
	for i := 1; i < len(order); i++ {
		for j := i; j > 0; j-- {
			a, b := pool[order[j]], pool[order[j-1]]
			ra, rb := len(a.Restrictions), len(b.Restrictions)
			if ra < rb || ra == rb && !spendsBefore(a, b) {
				break
			}
			order[j], order[j-1] = order[j-1], order[j]
		}
	}
	// #3853: inside a restriction tier, mana that does something for the
	// object being paid for first and mana whose rider it would waste
	// last. A no-op for every context that names no object.
	rankPoolOrder(pool, order, ctx)
	return order
}

// symbolKinds are the source kinds a cost symbol asks for: {S} snow
// (CR 107.4h), {L} legendary (S82 #6479) and {Z} rainbow (S8-19). Mana
// from such a source pays that symbol as well as everything the same
// mana from another source pays.
const symbolKinds = ManaSourceSnow | ManaSourceLegendary | ManaSourceRainbow

// symbolKindCount is how many of symbolKinds `tok` carries: the number
// of extra symbols its mana can pay. spendOrder spends the lower count
// first (#9774).
func symbolKindCount(tok ManaToken) int {
	return bits.OnesCount16(uint16(tok.Kinds() & symbolKinds))
}

// spendsBefore reports whether, inside one restriction tier, `a` is
// spent before `b`: mana that empties sooner first (#9832's lasting),
// and of mana that lasts as long, the one that pays fewer source-kind
// symbols first (#9774). Lasting comes first because mana that empties
// is lost whatever it could have paid; a snow {U} that empties at this
// step's end is spent before a plain {U} that lasts the turn.
func spendsBefore(a, b ManaToken) bool {
	if la, lb := a.lasting(), b.lasting(); la != lb {
		return la < lb
	}
	return symbolKindCount(a) < symbolKindCount(b)
}

// widenedLast returns reqs with every AnyMana slot (#1589) moved
// behind the slots that still name their colours, order otherwise
// kept. The pool solver pays requirements greedily, first match wins,
// so a slot that admits any mana must choose last or it can take the
// one token a narrower slot behind it needed — a Dismember under an
// any-colour grant, taxed {W} by a cost modifier, would spend the
// only Plains on a {B/P} any Swamp could have paid. Returns reqs
// itself, unallocated, when nothing is widened — every cost with no
// spend grant.
func widenedLast(reqs []ColorRequirement) []ColorRequirement {
	special := -1
	for i, r := range reqs {
		if r.AnyMana || r.isTwobrid() {
			special = i
			break
		}
	}
	if special < 0 {
		return reqs
	}
	// Plain symbols, then the two-mana hybrids (#4177), then the widened
	// ones: the same order requirementRuns gives the pool solver.
	out := make([]ColorRequirement, 0, len(reqs))
	for _, r := range reqs {
		if !r.AnyMana && !r.isTwobrid() {
			out = append(out, r)
		}
	}
	for _, r := range reqs {
		if !r.AnyMana && r.isTwobrid() {
			out = append(out, r)
		}
	}
	for _, r := range reqs {
		if r.AnyMana {
			out = append(out, r)
		}
	}
	return out
}

// matchColor reports whether `color` is in `options`. Empty options
// means "any color" — never produced by ParseCost today, but cheap
// to handle defensively for future requirement shapes.
func matchColor(color string, options []string) bool {
	if len(options) == 0 {
		return true
	}
	for _, o := range options {
		if o == color {
			return true
		}
	}
	return false
}

// Missing returns the list of cost symbols `pool` cannot cover, in
// the order they appear in the cost. Returns nil when the cost is
// fully payable (CanPay would return true). Used by the strict-mode
// gate (S15 sub-PR 3) to populate the structured error frame the
// client renders into the override-toast affordance.
func (p ManaPool) Missing(cost ParsedCost, xValue int) []string {
	return p.MissingFor(cost, xValue, ManaSpendContext{})
}

// MissingFor is Missing with a spend context, so the breakdown a
// player sees matches the payment the engine would actually attempt.
// Without it a pool holding two Ancient Ziggurat {G} would report
// "missing nothing" for a Lightning Bolt the engine then refuses.
func (p ManaPool) MissingFor(cost ParsedCost, xValue int, ctx ManaSpendContext) []string {
	if p.CanPayFor(cost, xValue, ctx) {
		return nil
	}
	used := make([]int, len(p))
	order := spendOrder(p, ctx.narrowedBy(cost))
	var missing []string

	// attemptSpend's two passes, mirrored: a widened slot no printed
	// colour paid waits for the generic pass (#1600).
	// A long run of one symbol — a folded "spend only black mana on X"
	// left unpaid is X of them — is named once, with its count (#3904).
	deferred, unpaid := colouredPass(p, used, order, cost.requirementRuns())
	unpaid, twobridGeneric := foldUnpaidTwobrid(unpaid)
	for _, r := range coalesced(unpaid) {
		missing = appendSymbolRun(missing, "{"+formatRequirement(r.req)+"}", r.n)
	}

	generic := satAddMana(cost.GenericWithX(xValue), twobridGeneric)
	nDeferred := reqRunsTotal(deferred)
	need := satAddMana(nDeferred, generic)
	need -= spendNoGenericSlots(p, used, order, noGenericSlots(cost, nDeferred))
	need = spendGeneric(p, used, order, need)
	// The widened slots are paid before the generic, so what is still
	// owed is the generic and then, past it, the widened slots from the
	// back — named by their printed symbol, as they were before #1600.
	if short := need - generic; short > 0 {
		for _, r := range lastOfReqRuns(deferred, short) {
			missing = appendSymbolRun(missing, "{"+formatRequirement(r.req)+"}", r.n)
		}
		need = generic
	}
	// #3895: a long generic shortfall is one {N} (maxListedGeneric),
	// the way a printed cost writes it.
	if need > maxListedGeneric {
		return append(missing, "{"+strconv.Itoa(need)+"}")
	}
	for need > 0 {
		missing = append(missing, "{1}")
		need--
	}
	return missing
}

// manaSpentEvent builds the EventManaSpent breadcrumb for a payment
// (#761). Before this the event carried an Actor and a Source and
// nothing about the mana — so the log said "mana was spent", which is
// the one thing everybody watching already knew. It now carries the
// amount and the distinct colours, in WUBRG order, which is what a
// player watching a converge spell resolve actually wants to see.
//
// An empty payment still emits: "this cast cost nothing" is a fact,
// and a reader that had to infer it from a missing event would be
// making exactly the "no record means nothing was spent" mistake
// PaidCost.OnPaper exists to prevent.
func manaSpentEvent(actor, source uuid.UUID, spent []ManaToken) Event {
	rec := PaidCost{Mana: spent}
	return Event{
		Kind:   EventManaSpent,
		Actor:  actor,
		Source: source,
		Amount: TotalMana(spent),
		Colors: rec.ColorsSpent(),
	}
}

// emptyAllManaPoolsLocked clears every seated player's mana pool
// and emits one EventManaPoolEmptied per affected player. Called
// from runStepEntryHooksLocked at every step boundary (CR 106.4).
// What a player is allowed to keep is mana_keep.go's (#2166).
// No-op for players whose pool is already empty so step-cycle
// chatter stays quiet. Caller must hold g.mu.
func (g *Game) emptyAllManaPoolsLocked() {
	for _, p := range g.Seats {
		if len(p.ManaPool) == 0 {
			continue
		}
		n := g.sweepManaPoolLocked(p)
		if n == 0 {
			continue
		}
		g.EmitEvent(Event{
			Kind:   EventManaPoolEmptied,
			Actor:  p.ID,
			Amount: n,
		})
		g.manaBurnLocked(p, n)
	}
}

// formatRequirement spells one requirement back the way it was
// printed, for the missing-symbols breakdown: "W", "W/U", "W/P",
// "W/U/P". The Phyrexian tail is printed because a player looking at
// "missing {W/U/P}" can see the payment the engine did not take —
// before #787 that symbol read as a plain "{W/U}" and the life option
// vanished from the message.
func formatRequirement(req ColorRequirement) string {
	// #5986: a snow slot is "{S}", never the "{C}" its Options hold.
	if req.Snow {
		return "S"
	}
	if req.Legendary {
		return "L"
	}
	if req.Rainbow {
		return "Z"
	}
	if len(req.Options) == 0 {
		return "?"
	}
	out := req.Options[0]
	for _, o := range req.Options[1:] {
		out += "/" + o
	}
	if req.Phyrexian {
		out += "/P"
	}
	return out
}

// Kinds is the token's source kinds, rainbow included (S8-19): SourceKinds
// with ManaSourceRainbow when Rainbow is set.
func (t ManaToken) Kinds() ManaSourceKinds {
	return withLifeLoss(withRainbow(t.SourceKinds, t.Rainbow), t.LifeLoss)
}

// withLifeLoss puts ManaSourceLifeLoss back into k when lifeLoss is set
// (S11-08), as withRainbow does for rainbow.
func withLifeLoss(k ManaSourceKinds, lifeLoss bool) ManaSourceKinds {
	if lifeLoss {
		return k | ManaSourceLifeLoss
	}
	return k
}

// splitRainbow takes ManaSourceRainbow out of k, for a record that keeps it
// in its own field (ManaToken.Rainbow, PendingChoice.ManaRainbow), and says
// whether it was there.
func splitRainbow(k ManaSourceKinds) (ManaSourceKinds, bool) {
	return k &^ (ManaSourceRainbow | ManaSourceLifeLoss), k.Has(ManaSourceRainbow)
}

// withRainbow puts ManaSourceRainbow back into k when rainbow is set.
func withRainbow(k ManaSourceKinds, rainbow bool) ManaSourceKinds {
	if rainbow {
		return k | ManaSourceRainbow
	}
	return k
}
