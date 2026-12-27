package game

import (
	"cmp"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/google/uuid"
)

// autotap.go is the S15 sub-PR 4 backtracking auto-tapper. Public
// API: `Game.AutoTapForCost(controller, cost, xValue)` returns a
// plan (the source IDs it would spend — tapped, cracked or, for a
// card in hand, exiled) that satisfies the parsed
// cost, or (nil, false) when no plan fits within the budget.
// `AutoTapForCostExcluding` accepts a set of "lock-tap" excluded
// sources the player has pre-pinned for a different purpose; the
// tapper solves the remaining cost from the surviving pool.
//
// Algorithm: greedy-with-backtracking, restriction-first heuristic.
// Each available source contributes a list of `ProducedManaEntry`
// slots — Sol Ring is `[{C}, {C}]`, Birds of Paradise is
// `[{W,U,B,R,G}]`, Arcane Signet (Bant) is `[{W,U,G}]`. For each
// colored requirement in `cost.Required`, the solver finds the
// most-restrictive un-used source whose first matching slot can
// cover it; on failure it backtracks to the previous requirement
// and tries the next-best source. After all colored requirements
// land, the remaining slots across used sources are tallied
// against `cost.GenericWithX(xValue)`; if short, the
// solver recruits additional unused sources (preferring colorless
// producers) until the budget is met or the source pool runs out.
//
// Budget cap: 10k node expansions. A pathological manabase
// (12+ duals + filter lands + tri-lands) can blow up the search
// tree; the cap returns (nil, false) cleanly so the client falls
// back to manual tapping. Real Commander manabases (38 lands +
// rocks) resolve in microseconds.
//
// What this sub-PR does NOT do: filter-land sub-payment (S17),
// Cavern of Souls tribe-locking (later sprint), phyrexian self-
// pay life cost (S17), hybrid-color preferences (greedy picks
// the first matching half), `{X}` mid-cast slider with live
// recompute (auto-tapper consumes the announced XValue verbatim).
//
// S15's "mana abilities are tap-cost-only" note is closed (#1215,
// #1242). A cost that sacrifices the SOURCE — a Treasure, a Lotus
// Petal — names no permanent and asks no question, so the planner can
// pay it; a cost that sacrifices OTHER permanents (Ashnod's Altar)
// asks which ones, and stays out of the source list. Since #1242 the
// sacrifice need not come with a {T}: a Gold token, an Eldrazi Spawn
// and an Eldrazi Scion print the sacrifice ALONE, and a plan entry is
// "a source this plan spends", not "a permanent this plan taps".
// Whether an entry is tapped is not carried on the plan — both halves
// read it off the one ability autoTapAbilityFor picks (ab.TapCost), so
// they cannot disagree about it, and an already-tapped Gold is a
// source because nothing about its cost asks it to be untapped.
//
// A sacrifice-self source is planned LAST, behind every ordinary
// source and behind a frozen one: cracking a Treasure to pay a generic
// pip a Mountain could have paid spends a resource the player never
// agreed to spend, which is the bar the life-cost and counter-adding
// exclusions are held to. Inside that tier a CREATURE the cost eats
// (an Eldrazi Spawn, a Scion) comes after one that is not (a Treasure,
// a Gold) — see tapSource.SacrificesCreature (#1242). One exception,
// made on the finished plan (#7562, autotap_spawn.go): an Eldrazi Spawn
// or Scion pays a generic pip before a Treasure or a Gold does.
//
// …and behind THAT, since #1228, a source that is not on the
// battlefield at all: a Spirit Guide's "Exile this card from your
// hand: Add {R}" (CR 113.6, ManaAbilityShape.Zones). It is the same
// argument one step further along — a Treasure is a resource the
// player agreed to have on the table, a card in hand is a spell they
// have not played yet, so a plan reaches for it only when neither an
// untapped permanent nor a crackable one could pay. See
// tapSource.LeavesHand for the whole ordering in one sentence.
//
// …and behind THAT, since #1621, a mana ability that costs its source
// NOTHING: Vivi Ornitier's "{0}: Add X mana …, Activate only during your
// turn and only once each turn". Nothing about paying it is spent for
// good, but the turn's one activation is — a Vivi booked for a two-drop
// is a Vivi that cannot fund the spell after it — so the owner's ruling
// (2026-09-30) is "only when nothing else can pay": the tier below every
// other tier, the hand included. And a costless ability is plannable
// only when something BOUNDS it: the declared OncePerTurn, which the
// planner can read and a Condition closure is not. See
// autoTapFreeOncePerTurn and tapSource.FreeOncePerTurn.
//
// …unless the spell being cast ASKED for it. #1212's source wish
// (tapSource.Wanted) is read before the last-resort tier in both
// comparators, because a card that reads "if mana from a Treasure was
// spent to cast it" wants the Treasure cracked — that is the whole
// text. The two features meet on exactly one kind of source and the
// card's own instruction wins; the tier governs only what the planner
// reaches for when nothing asked. See the sort in
// autoTapPreferringLocked and orderUnusedByGenericPreference.

// #2392: and a source that costs LIFE — Mana Confluence's "Pay 1 life",
// a horizon land's, a painland's coloured half and Ancient Tomb's damage
// rider (the rider only when it declares how much it deals:
// ManaAbilityShape.RiderSelfDamage) — is plannable since automation
// became the default (S59). It is its own tier, between a frozen source
// and a sacrificed one (tapSource.Pain), and a plan never spends more
// life than leaves its controller above 0 (painBudgetFor).

// AutoTapBudget is the maximum number of solver-recursion nodes
// the auto-tapper expands before bailing. Hit this cap and the
// public API returns (nil, false), signalling the client to fall
// back to manual tapping.
const AutoTapBudget = 10_000

// AutoTapForCost is the no-exclusions entry point — equivalent to
// AutoTapForCostExcluding(controller, cost, xValue, nil). Callers
// who haven't pre-pinned any sources should use this. The returned
// plan lists the permanent IDs in the order the solver picked them
// (colored requirements first, generic recruits second).
func (g *Game) AutoTapForCost(controller uuid.UUID, cost ParsedCost, xValue int) ([]uuid.UUID, bool) {
	return g.AutoTapForCostExcluding(controller, cost, xValue, nil)
}

// AutoTapForCostExcluding lets the caller pre-exclude a set of
// sources (lock-tap UI: the player wants Island #4 reserved for
// some other spell). Excluded sources never enter the candidate
// pool; the solver works only with what's left.
func (g *Game) AutoTapForCostExcluding(
	controller uuid.UUID,
	cost ParsedCost,
	xValue int,
	excluded map[uuid.UUID]bool,
) ([]uuid.UUID, bool) {
	var (
		plan tapPlan
		ok   bool
	)
	// A plan reads effective power and ability removal through the
	// untap-step restrictions. ReadSnapshot upgrades safely when a
	// layer pass is pending; recomputing while holding only RLock
	// would race the cache writes.
	g.ReadSnapshot(func() {
		plan, ok = g.autoTapLocked(controller, cost, xValue, excluded)
	})
	return plan.cardIDs(), ok
}

// AutoTapForCostForEffect is the *ForEffect-surface twin of
// AutoTapForCost for callers already under g.mu (the S31 legal-move
// enumerator runs inside ReadSnapshot). Read-only, same contract.
func (g *Game) AutoTapForCostForEffect(controller uuid.UUID, cost ParsedCost, xValue int) ([]uuid.UUID, bool) {
	plan, ok := g.autoTapLocked(controller, cost, xValue, nil)
	return plan.cardIDs(), ok
}

// AutoTapForCostForEffectExcluding is AutoTapForCostForEffect with
// the lock-tap exclusion set, for the one internal caller that needs
// it: an activated ability whose cost includes {T} must not fund
// itself by tapping its own source for mana first (CR 602.2b — the
// {T} and the mana are both components of the same cost). The
// legal-move enumerator has to exclude exactly what
// payAbilityManaCostLocked excludes, or it offers activations the
// engine refuses.
func (g *Game) AutoTapForCostForEffectExcluding(
	controller uuid.UUID,
	cost ParsedCost,
	xValue int,
	excluded map[uuid.UUID]bool,
) ([]uuid.UUID, bool) {
	plan, ok := g.autoTapLocked(controller, cost, xValue, excluded)
	return plan.cardIDs(), ok
}

// AutoTapForCostPreferringExcluding is AutoTapForCostExcluding with
// the spell's own SOURCE WISH (#1212): a card whose printed text
// reads which mana paid for it ("if mana from a Treasure was spent to
// cast it") would rather the plan tapped a source it can read back.
//
// The wish is an ORDERING HINT and never a filter — see
// autoTapPreferringLocked. It exists on the exported surface for one
// caller, the /autotap preview endpoint: the preview's plan is what
// the client actually taps, so a preview that ignored the wish would
// hand the player a payment the engine's own auto-tapper would not
// have made, and Hired Hexblade would draw a card through one route
// and not the other.
func (g *Game) AutoTapForCostPreferringExcluding(
	controller uuid.UUID,
	cost ParsedCost,
	xValue int,
	excluded map[uuid.UUID]bool,
	prefer ManaSourceKinds,
) ([]uuid.UUID, bool) {
	var (
		plan tapPlan
		ok   bool
	)
	g.ReadSnapshot(func() {
		plan, ok = g.autoTapPreferringLocked(controller, cost, xValue, excluded, prefer)
	})
	return plan.cardIDs(), ok
}

// AutoTapPlanEntry is one source of an auto-tap plan as a reader
// OUTSIDE this package sees it — the /autotap preview (#1285).
//
// The bare ID list the other exported entry points return was enough
// while every planned source was an untapped permanent: the client
// found the ID on the battlefield and drew a tap. Two issues broke
// that. #1228 made a planned source able to be a card in HAND (a
// Spirit Guide), which the battlefield lookup cannot find, so the
// preview said "ok" and showed fewer sources than the payment would
// spend — and the one it hid is the one that does not come back. #1242
// made a planned permanent able to be CRACKED without being tapped (a
// Gold, an Eldrazi Spawn), which "these permanents tap" misdescribes.
// So the entry says where the source is and what paying with it costs.
//
// Derived, not carried: describePlanLocked re-reads each planned card
// through the SAME two pickers the executor uses (autoTapAbilityFor on
// the battlefield, autoManaExileAbilityFor off it), under the same
// snapshot the plan was made in. The preview therefore names exactly
// the payment materializePlanLocked would make, and the plan itself
// stays {CardID, OneColor} — a zone or a payment kind stamped on it
// would be the second opinion ADR 0011's #1228 amendment §4 refuses.
type AutoTapPlanEntry struct {
	CardID uuid.UUID
	// Name is the card's name. The preview is only ever asked by the
	// seat whose sources these are, so a hand card's name is the
	// asker's own information.
	Name string
	// Zone is where the source is: the battlefield, or a zone its mana
	// ability functions from (CR 113.6 — the hand, today).
	Zone ZoneKind
	// Taps: the payment taps it ({T}). Sacrifices: the payment
	// sacrifices it. Exiles: the payment exiles it from Zone. A
	// Treasure is Taps+Sacrifices, a Gold or an Eldrazi Spawn is
	// Sacrifices alone, a Spirit Guide is Exiles, a land is Taps.
	Taps       bool
	Sacrifices bool
	Exiles     bool
	// OncePerTurn: the payment spends nothing but this turn's one use
	// of a costless "Activate only once each turn" ability (#1621 —
	// Vivi Ornitier's {0}). Taps, Sacrifices and Exiles are all false
	// for it, and without this bit the entry would read as a tap, which
	// it is not.
	OncePerTurn bool
	// Life is the life the payment pays as part of the ability's cost
	// (Mana Confluence's "Pay 1 life", #2392), and Damage the damage its
	// rider deals the controller after the mana (a painland's coloured
	// half, Ancient Tomb). Zero for a painless source.
	Life   int
	Damage int
	// Energy is the energy the payment pays as part of the ability's
	// cost (Aether Hub's "Pay {E}", ADR 0129 §5), so the preview lists
	// "Pay {E}" against the source before the player confirms.
	Energy int
}

// AutoTapPlanPreferringExcluding is AutoTapForCostPreferringExcluding
// with each planned source DESCRIBED (#1285) rather than projected to
// an ID. Same planner, same snapshot, same answer to "is this payable";
// the /autotap preview is the caller.
func (g *Game) AutoTapPlanPreferringExcluding(
	controller uuid.UUID,
	cost ParsedCost,
	xValue int,
	excluded map[uuid.UUID]bool,
	prefer ManaSourceKinds,
) ([]AutoTapPlanEntry, bool) {
	var (
		out []AutoTapPlanEntry
		ok  bool
	)
	g.ReadSnapshot(func() {
		var plan tapPlan
		plan, ok = g.autoTapPreferringLocked(controller, cost, xValue, excluded, prefer)
		if ok {
			out = g.describePlanLocked(controller, plan, ManaSpendContext{})
		}
	})
	return out, ok
}

// describePlanLocked is the projection AutoTapPlanPreferringExcluding
// returns: each planned card re-found, and its payment read off the
// ability the executor's own picker would fire. A card the walk cannot
// find (unreachable under one snapshot) is still listed, by ID alone,
// so the list never has fewer sources than the plan. A permanent the plan
// taps and then sacrifices (#7326) is one entry with both.
//
// `spend` is the context the plan was made under (#3874): the executor
// re-finds a restricted ability only in it, so the description must
// too, or a Cavern of Souls planned for an Elf would be listed with no
// payment at all.
//
// Caller must hold g.mu.
func (g *Game) describePlanLocked(controller uuid.UUID, plan tapPlan, spend ManaSpendContext) []AutoTapPlanEntry {
	if len(plan) == 0 {
		return nil
	}
	p := g.playerByIDLocked(controller)
	out := make([]AutoTapPlanEntry, 0, len(plan))
	for _, planned := range plan {
		entry := AutoTapPlanEntry{CardID: planned.CardID}
		if c, ok := g.cardInZoneLocked(g.Battlefield, planned.CardID); ok {
			entry.Name, entry.Zone = c.Name, ZoneBattlefield
			if ab := g.plannedAbilityLocked(controller, c, planned, &spend); ab != nil {
				_, last := depletesSource(&c, ab)
				entry.Taps, entry.Sacrifices = ab.TapCost, ab.SacrificeCost || last
				entry.OncePerTurn = autoTapFreeOncePerTurn(*ab)
				entry.Life, entry.Damage = ab.LifeCost, ab.RiderSelfDamage
				entry.Energy = ab.EnergyCost
			}
			out = append(out, entry)
			continue
		}
		for _, kind := range supportedManaAbilityZones {
			c, ok := g.cardInZoneLocked(playerManaZone(p, kind), planned.CardID)
			if !ok {
				continue
			}
			entry.Name, entry.Zone = c.Name, kind
			if ab := g.zoneManaAbilityForPlanLocked(controller, c, planned, kind); ab != nil {
				entry.Exiles = ab.ExileSelf
			}
			break
		}
		out = append(out, entry)
	}
	return mergePairedEntries(out)
}

// plannedTap is one entry of an auto-tap plan: the source to spend,
// and — for a "N mana of any one color" source (#779) — the ONE
// colour the solver booked it for.
//
// The colour is carried rather than re-derived by the executor
// because one activation of such a source is one pick for all N
// tokens (ProducedManaEntry.Amounts): a Gilded Lotus the solver
// booked for {U}{U} must not mint {W} because the executor's greedy
// walk reached a different answer. That disagreement between the two
// halves of the tapper is the #273 failure, one slot wider.
//
// OneColor is empty for every ordinary source, which is all of them
// but the Lotus family.
type plannedTap struct {
	CardID   uuid.UUID
	OneColor string
	// DifferentColors is the set of colours the solver booked a
	// "two mana of different colors" source for (#2558), carried for
	// OneColor's reason: the source is one pick of N colours, and the
	// executor must mint the set the plan priced, not re-derive one.
	// Nil on every other source.
	DifferentColors []string
	// Ref names the mana ability the solver booked (ADR 0093 Decision
	// 6): a permanent may offer several since the planner stopped
	// taking only the first, and the executor must fire the one the
	// plan was built on. Empty is "the first acceptable ability",
	// every plan's meaning before ADR 0093 and a hand source's now.
	Ref string

	// Prefer is the colour the planner recruited this source FOR when the
	// spell being cast reads colours (#3853): the colour a "{R} was
	// spent" card asked for, or a colour a converge spell had not spent
	// yet. The executor makes it when the source offers it and no still
	// unpaid coloured requirement would take the mana instead
	// (pickColorForPlanned), so it can steer a dual land's mana and
	// cannot leave a pip unpaid. Empty for every other entry.
	Prefer string

	// Costed marks an entry whose mana ability owes MANA (#2455): a
	// Signet's "{1}, {T}", a filter land's "{W/U}, {T}". The executor
	// pays that cost out of the pool, from the tokens FundedBy names,
	// before it taps the source. Only autoTapCostedLocked makes one,
	// and always behind every entry whose mana funds it.
	Costed bool

	// FundedBy names the mana that pays a Costed entry's cost: one
	// token per mana, by the source that made it and its colour. A
	// plan entry earlier in the same plan made it, or it was floating
	// before the plan began. Nil on every other entry.
	FundedBy []fundToken

	// Slots is the colour the plan booked for each mana this entry
	// makes, in slot order, and whether that mana funds a Costed
	// entry rather than the cost being paid (#2455). A plan with a
	// Costed entry carries it, and so does a candidate with two or more
	// picks that the planner expanded because a triggered mana ability
	// reads the colours (tapSource.PinnedSlots, ADR 0074 amendment of
	// 2026-10-30); there a slot left "" is a free pick. Every other plan
	// leaves the executor to colour-pick greedily, as before.
	Slots []plannedSlot

	// TriggerColors is the colour the plan booked for each mana the
	// triggered mana abilities add when this source is tapped
	// (tapSource.TriggerSlots), in firing order, "" for one booked to
	// nothing but generic (ADR 0074, amendment of 2026-10-30, item 5).
	// The executor hands it to the trigger's adder, which makes the
	// booked colour of a pick rather than a greedy one: the trigger fires
	// right after its own land, so a greedy walk can take the pip a later
	// source was booked for and leave a hybrid unpaid (the #273
	// disagreement). Nil on a source the plan counted no trigger mana on.
	TriggerColors []string
}

// fundToken names one mana of the pool by what made it and its colour
// (#2455). Two tokens a source made in one colour are interchangeable,
// so the pair is all the executor needs to find one.
type fundToken struct {
	Source uuid.UUID
	Color  string
}

// plannedSlot is the colour a plan booked for one mana a source makes,
// and whether that mana is spent on a Costed entry's cost (#2455).
type plannedSlot struct {
	Color string
	Funds bool
}

// tapPlan is the auto-tapper's answer: the sources to spend, in the
// order the solver picked them (coloured requirements first, generic
// recruits second). The public API projects it to a plain ID list —
// the lobby preview and the legal enumerator only ever wanted the
// IDs — and materializePlanLocked consumes the whole thing.
type tapPlan []plannedTap

// cardIDs is the projection the public auto-tap API returns.
func (p tapPlan) cardIDs() []uuid.UUID {
	if len(p) == 0 {
		return nil
	}
	out := make([]uuid.UUID, 0, len(p))
	for i, t := range p {
		if p[:i].hasCard(t.CardID) {
			continue // tapped, then sacrificed (#7326): one permanent
		}
		out = append(out, t.CardID)
	}
	return out
}

// hasCard reports whether this permanent is already in the plan.
//
// #779: one physical permanent can appear in the candidate list more
// than once — a "N mana of any one color" source contributes one
// tapSource PER OFFERED COLOUR, and they are alternatives, not
// additions. The solver would otherwise happily book a Gilded Lotus
// as three {W} AND three {U}, which is a plan the one-pick activation
// can never honour and a permanent that can only be tapped once.
//
// The one permanent a plan books twice is one it taps for mana and then
// sacrifices for more (#7326): autotap_paired.go solves the sacrifice under
// an ID of its own, so this stays the rule for every solver.
func (p tapPlan) hasCard(id uuid.UUID) bool {
	for _, t := range p {
		if t.CardID == id {
			return true
		}
	}
	return false
}

// autoTapLocked is the lock-aware core. Public callers enter through
// ReadSnapshot so effective characteristics are current; internal callers
// must already hold a lock and ensure the same freshness themselves.
// Read-only — does not mutate any game state, just inspects the battlefield
// and the catalog.
func (g *Game) autoTapLocked(
	controller uuid.UUID,
	cost ParsedCost,
	xValue int,
	excluded map[uuid.UUID]bool,
) (tapPlan, bool) {
	return g.autoTapPreferringLocked(controller, cost, xValue, excluded, 0)
}

// autoTapPreferringLocked is autoTapLocked with the announcement's
// SOURCE WISH (#1212): the kinds of mana source this cast would
// rather be paid with, because its own text reads them back.
//
// THE WISH IS AN ORDERING HINT, NOT A RULE, and the bound is the
// whole design. It reaches exactly two comparators — the candidate
// sort below and orderUnusedByGenericPreference — as a tiebreak
// applied AFTER Frozen and BEFORE the existing criteria. It does not
// touch gatherTapSources's candidate set, so:
//
//   - The SOURCES are identical with and without a wish. A cost that
//     was payable stays payable and one that was not stays not, which
//     is what lets internal/legal's enumerator keep calling the
//     wishless autoTapLocked for its bool and never offer a cast the
//     gate refuses.
//   - It can never make a "spend a Treasure" card uncastable because
//     no Treasure is out. Hired Hexblade off two Swamps is an
//     ordinary 2/2 that draws no card, which is the printed
//     behaviour.
//
// The one honest caveat is the one the Frozen ordering already
// carries: solveColored shares an AutoTapBudget, so reordering can in
// principle change which plan a pathological board finds first. It
// cannot change whether one exists within an exhausted budget, since
// the search space is the same set.
//
// A zero wish is every ordinary cast and every caller that has no
// card in hand, and compares equal for everything — so the sorts are
// byte-identical to what they were before this existed.
func (g *Game) autoTapPreferringLocked(
	controller uuid.UUID,
	cost ParsedCost,
	xValue int,
	excluded map[uuid.UUID]bool,
	prefer ManaSourceKinds,
) (tapPlan, bool) {
	wish := &autoTapWish{kinds: prefer}
	if plan, ok := g.autoTapWishedLocked(controller, cost, xValue, excluded, wish); ok {
		// #7562: a Spawn is sacrificed before a Treasure on a generic pip.
		plan = g.spawnForTreasureLocked(controller, plan, cost, xValue, excluded, wish)
		// #7919: a permanent's painless {C} before its painful colour.
		return g.painlessHalfLocked(controller, plan, cost, xValue, excluded, wish), true
	}
	// #7326: with no plan otherwise, a Ramos artifact's tap and sacrifice.
	short := cost
	short.Generic, short.XSlots, short.XReduced = cost.GenericWithX(xValue), 0, 0
	plan, _, ok := g.autoTapPairedLocked(controller, pairedAsk{shorts: []ParsedCost{short}, cost: cost, xValue: xValue}, excluded, wish)
	return plan, ok
}

// autoTapWishedLocked is autoTapPreferringLocked with the whole wish
// (#3853): the source kinds #1212 added, plus what the spell being cast
// reads back from its payment and what its spend riders would do — see
// autotap_wish.go. The bound is the same one, and it is the reason the
// wish is a parameter of the gather and of the two comparators and
// of nothing else: no candidate is added or dropped on its account.
func (g *Game) autoTapWishedLocked(
	controller uuid.UUID,
	cost ParsedCost,
	xValue int,
	excluded map[uuid.UUID]bool,
	wish *autoTapWish,
) (tapPlan, bool) {
	plan, ok, _ := g.autoTapWishedDearLocked(controller, cost, xValue, excluded, wish)
	return plan, ok
}

// planSpends is what an ordinary plan spends besides a plain tap, for
// the costed retries of autoTapTopUpMemoLocked.
type planSpends struct {
	// dear: a dear source (dearSource: a Treasure, a card in hand, life,
	// energy, a once-a-turn ability), for #6779's retry.
	dear bool
	// keep: a source with a Keep rank (#6690: a utility land or rock, a
	// mana creature), for #6834's retry.
	keep bool
}

// autoTapWishedDearLocked is autoTapWishedLocked that also reports what
// the plan spends besides plain taps (planSpends).
func (g *Game) autoTapWishedDearLocked(
	controller uuid.UUID,
	cost ParsedCost,
	xValue int,
	excluded map[uuid.UUID]bool,
	wish *autoTapWish,
) (tapPlan, bool, planSpends) {
	return g.autoTapWishedDearOrderLocked(controller, cost, xValue, excluded, wish, false)
}

// autoTapWishedDearOrderLocked is autoTapWishedDearLocked; with
// `keepBlind` it plans in the order the planner used before #6690, every
// candidate's Keep rank cleared (tap46, keepBlindHeldLocked). The
// candidates are the same either way.
func (g *Game) autoTapWishedDearOrderLocked(
	controller uuid.UUID,
	cost ParsedCost,
	xValue int,
	excluded map[uuid.UUID]bool,
	wish *autoTapWish,
	keepBlind bool,
) (tapPlan, bool, planSpends) {
	// solveColored books one requirement per step of AutoTapBudget, so
	// a cost with that many requirements has no plan. Said before a
	// folded run is written out for it, one requirement at a time
	// (#3909), so an X-sized run costs nothing to refuse.
	if cost.requiredCount() >= AutoTapBudget {
		return nil, false, planSpends{}
	}
	cost = cost.unfolded()
	// perf9: the candidates go into a pooled buffer, handed back (cleared)
	// when the plan is made. Nothing the solve returns keeps a candidate:
	// a plan entry and the spends are copies (plannedEntry, spendsOf).
	bufp := tapSourceBufs.Get().(*[]tapSource)
	sources := gatherSourcesInto(*bufp, g, controller, excluded, wish, false)
	defer func() {
		if cap(sources) > cap(*bufp) {
			*bufp = sources
		}
		clear((*bufp)[:cap(*bufp)])
		*bufp = (*bufp)[:0]
		tapSourceBufs.Put(bufp)
	}()
	if len(sources) == 0 && (len(cost.Required) > 0 || cost.GenericWithX(xValue) > 0) {
		return nil, false, planSpends{}
	}
	// #6780: a cost the board cannot pay at all is refused before the
	// search, which would otherwise spend its whole budget learning it.
	if planCannotExist(sources, cost, xValue, true) {
		return nil, false, planSpends{}
	}
	// #6690: the gather order, kept for the fallback below only when a
	// candidate carries a Keep rank (a board with a mana creature or a
	// utility land).
	var unkept []tapSource
	for i := range sources {
		if sources[i].Keep != keepPlain {
			unkept = append([]tapSource(nil), sources...)
			break
		}
	}
	if keepBlind {
		if unkept == nil {
			return nil, false, planSpends{}
		}
		withoutKeep(unkept)
		sortTapSources(unkept)
		plan, ok := g.solveTapPlanLocked(controller, unkept, cost, xValue, wish)
		return plan, ok, spendsOf(plan, sources)
	}
	// Sort sources by restrictiveness — fewer color options first.
	// The solver picks from the front of the slice for each
	// requirement, so restrictive sources get reserved for the
	// requirements that need them most.
	sortTapSources(sources)
	if plan, ok := g.solveTapPlanLocked(controller, sources, cost, xValue, wish); ok || unkept == nil {
		return plan, ok, spendsOf(plan, sources)
	}
	// #6690: the Keep order found nothing, so try the order the planner
	// used before it. The candidates are the same, so this can only
	// matter where the search or pain budget ran out; it keeps every
	// cost the old order paid payable.
	withoutKeep(unkept)
	sortTapSources(unkept)
	plan, ok := g.solveTapPlanLocked(controller, unkept, cost, xValue, wish)
	// `sources` still carries the Keep ranks withoutKeep cleared from
	// `unkept`; the candidates are the same.
	return plan, ok, spendsOf(plan, sources)
}

// tapSourceBufs holds the candidate buffers autoTapWishedDearLocked reuses
// (perf9). Each Get is one plan's alone, so concurrent trials under the
// read lock never share one.
var tapSourceBufs = sync.Pool{New: func() any { return new([]tapSource) }}

// dearSource reports whether paying with the candidate spends more than
// a tap: the thrift tiers above #6690's Keep (a sacrifice or a granted
// creature's mana, a card out of hand, a once-a-turn ability, energy,
// life, a rider on the table).
func dearSource(s tapSource) bool {
	return s.lastResort() || s.LeavesHand || s.FreeOncePerTurn || s.Energy > 0 || s.Pain > 0 || s.Table
}

// tapTriggerSelfDamage is the damage the source's own "whenever this
// becomes tapped, it deals N damage to you" triggers deal its controller
// when the ability taps it (TriggeredAbility.TapSelfDamage, #6994: City
// of Brass). Its mana ability is painless, so without this the planner
// ranked it with Command Tower. Ordering only: the trigger fires as it
// always has, on the tap the executor makes.
func tapTriggerSelfDamage(c *Card, picked *ManaAbilityShape) int {
	if picked == nil || !picked.TapCost {
		return 0
	}
	n := 0
	for _, t := range triggersOf(c) {
		n += t.TapSelfDamage
	}
	return n
}

// spendsOf reports what the entries of `plan` book besides plain taps:
// a dear candidate, a candidate with a Keep rank.
func spendsOf(plan tapPlan, sources []tapSource) planSpends {
	var out planSpends
	for _, e := range plan {
		for i := range sources {
			if sources[i].CardID != e.CardID || sources[i].Ref != e.Ref {
				continue
			}
			out.dear = out.dear || dearSource(sources[i])
			out.keep = out.keep || sources[i].keepLike()
		}
	}
	return out
}

// solveTapPlanLocked is autoTapWishedLocked's solve over sources already
// gathered and sorted: the coloured pass, then the generic recruit.
//
// #6993: when the cost has a widened symbol (AnyMana) and a dear
// candidate is among the sources, the solve is first tried with the dear
// candidates barred from paying a widened symbol's printed colour. Any
// mana pays that symbol, so a Swamp pays the {W} a Treasure would have:
// the dear candidate pays it only when no plan without that booking
// exists, and then the solve runs as it always has. Among cheap sources
// the printed colour still comes first (#1928), so a spell that reads
// the colours spent keeps its mode. Ordering only: the candidates and
// the cost are the same, so every cost payable before stays payable.
func (g *Game) solveTapPlanLocked(
	controller uuid.UUID,
	sources []tapSource,
	cost ParsedCost,
	xValue int,
	wish *autoTapWish,
) (tapPlan, bool) {
	if widenedBesideDear(sources, cost) {
		if plan, ok := g.solveTapPlanPassLocked(controller, sources, cost, xValue, wish, true); ok {
			return g.sacrificeAloneLocked(controller, sources, cost, xValue, wish, plan), true
		}
	}
	plan, ok := g.solveTapPlanPassLocked(controller, sources, cost, xValue, wish, false)
	if !ok {
		return plan, false
	}
	return g.sacrificeAloneLocked(controller, sources, cost, xValue, wish, plan), true
}

// sacrificeAloneLocked is #6994's second half. When a plan of two or more
// entries sacrifices a permanent, and that permanent has a candidate that
// pays the whole cost on its own (a Treasure under Goldspan Dragon, whose
// granted ability adds two mana), the plan is that candidate alone: the
// permanent is spent either way, and nothing else is tapped, so no
// painland's life and no other source is spent beside it. The lone
// candidate must cost nothing the plan's sacrifice did not (no life,
// energy, card or rider). Ordering only: the same candidates, and the
// plan is still checked on a clone before it is carried out.
func (g *Game) sacrificeAloneLocked(
	controller uuid.UUID,
	sources []tapSource,
	cost ParsedCost,
	xValue int,
	wish *autoTapWish,
	plan tapPlan,
) tapPlan {
	if len(plan) < 2 {
		return plan
	}
	for _, e := range plan {
		var own []tapSource
		sacrificed := false
		for i := range sources {
			if sources[i].CardID != e.CardID {
				continue
			}
			if sources[i].Ref == e.Ref && sources[i].Sacrifices {
				sacrificed = true
			}
			if sources[i].Sacrifices && !sources[i].LeavesHand && sources[i].Pain == 0 && sources[i].Energy == 0 && !sources[i].Table {
				own = append(own, sources[i])
			}
		}
		if !sacrificed || len(own) == 0 {
			continue
		}
		if alone, ok := g.solveTapPlanPassLocked(controller, own, cost, xValue, wish, false); ok && len(alone) == 1 {
			return alone
		}
	}
	return g.fewerBesideDearLocked(controller, sources, cost, xValue, wish, plan)
}

// fewerBesideDearLocked is #7032 and #7033: a plan that spends a dear
// source (dearSource: a sacrifice, energy, life) and taps others beside
// it, where the dear source's mana pays with fewer of the others. Two
// Treasures under Goldspan Dragon make two mana each and pay {3}{B}
// alone, but the plan cracked each for one and tapped a Swamp (seed
// 37705 r7); Command Tower, a Mountain and a Goldspan Treasure paid
// {2}{R} where the Treasure's two and one land do (seed 37902 r10);
// Conversion Apparatus's three mana for energy, a Mountain and a Plains
// paid Satya's {1}{U}{R}{W} and floated one (seed 37500 r7).
//
// The alternatives come from the plan's own permanents only. A dear one
// keeps the ability the plan booked, and a sacrificed one may also use
// any of its sacrifice candidates that costs nothing more (no life,
// energy, card or table cost). Every other one keeps its booked ability,
// and one of those that is not sacrificed is left out at a time, a dear
// one included (#7145: Talisman of Progress's {W} for 1 damage beside a
// Goldspan Treasure, where an untapped Plains pays it). Of the plans that
// pay with fewer entries, the one spending the least life, then energy,
// is taken (the first found on a tie), and the search goes on from it.
// So nothing dear is spent that the plan did not spend, no source is
// added, and a plan that pays without a dear source never reaches here.
// Ordering only, checked on a clone like any plan.
func (g *Game) fewerBesideDearLocked(
	controller uuid.UUID,
	sources []tapSource,
	cost ParsedCost,
	xValue int,
	wish *autoTapWish,
	plan tapPlan,
) tapPlan {
	if len(plan) < 2 {
		return plan
	}
	dear := map[uuid.UUID]bool{}
	sacrificed := map[uuid.UUID]bool{}
	for _, e := range plan {
		for i := range sources {
			if sources[i].CardID != e.CardID || sources[i].Ref != e.Ref {
				continue
			}
			if dearSource(sources[i]) {
				dear[e.CardID] = true
			}
			if sources[i].Sacrifices {
				sacrificed[e.CardID] = true
			}
		}
	}
	// #7246: a plan whose every entry is dear is weighed too, since a dear
	// entry that is not sacrificed may be left out (#7145). Obelisk Spider
	// {1}{B}{G} was paid with City of Brass, Sulfurous Springs' {B} and a
	// Goldspan Treasure's one mana, where the Springs and the Treasure's
	// two pay it (seed 45103 r7).
	if len(dear) == 0 || len(sacrificed) == len(plan) {
		return plan
	}
	pool := func(cur tapPlan, skip uuid.UUID) []tapSource {
		booked := map[uuid.UUID]string{}
		for _, e := range cur {
			booked[e.CardID] = e.Ref
		}
		var out []tapSource
		for i := range sources {
			s := sources[i]
			ref, in := booked[s.CardID]
			if s.CardID == skip {
				continue
			}
			if dear[s.CardID] {
				clean := sacrificed[s.CardID] && s.Sacrifices && !s.LeavesHand && s.Pain == 0 && s.Energy == 0 && !s.Table
				if (in && ref == s.Ref) || clean {
					out = append(out, s)
				}
				continue
			}
			if in && ref == s.Ref {
				out = append(out, s)
			}
		}
		return out
	}
	// #7145: what a shorter plan still spends beside its sacrifice. Every
	// one-out plan comes from the same booked candidates, so none spends
	// more than `cur`; of those that pay, the one spending the least life,
	// then energy, is taken, and the first found on a tie, as before.
	spent := func(c tapPlan) (pain, energy int) {
		for _, e := range c {
			if s, ok := sourceFor(sources, e); ok {
				pain += s.Pain
				energy += s.Energy
			}
		}
		return pain, energy
	}
	cur := plan
	for improved := true; improved && len(cur) > 1; {
		improved = false
		var best tapPlan
		bestPain, bestEnergy := 0, 0
		for _, e := range cur {
			// The sacrificed permanent is what the others are tapped
			// beside. A dear source that is not sacrificed (a painful
			// {W}, an energy payment) may be left out like any other
			// (#7145): Talisman of Progress's {W} for 1 damage beside a
			// Goldspan Treasure, where an untapped Plains pays it.
			if sacrificed[e.CardID] {
				continue
			}
			alt, ok := g.solveTapPlanPassLocked(controller, pool(cur, e.CardID), cost, xValue, wish, false)
			if !ok || len(alt) >= len(cur) {
				continue
			}
			pain, energy := spent(alt)
			if best == nil || pain < bestPain || (pain == bestPain && energy < bestEnergy) {
				best, bestPain, bestEnergy = alt, pain, energy
			}
			if pain == 0 && energy == 0 {
				break // nothing found later spends less
			}
		}
		if best != nil {
			cur, improved = best, true
		}
	}
	return cur
}

// widenedBesideDear reports whether the cost has a widened symbol and a
// candidate is dear (#6993): the only case the cheap-first pass of
// solveTapPlanLocked can change.
func widenedBesideDear(sources []tapSource, cost ParsedCost) bool {
	widened := false
	for _, r := range cost.Required {
		widened = widened || r.AnyMana
	}
	if !widened {
		return false
	}
	for i := range sources {
		if dearSource(sources[i]) {
			return true
		}
	}
	return false
}

// solveTapPlanPassLocked is one solve of solveTapPlanLocked. With
// cheapWidened a dear candidate books no slot for a widened symbol.
func (g *Game) solveTapPlanPassLocked(
	controller uuid.UUID,
	sources []tapSource,
	cost ParsedCost,
	xValue int,
	wish *autoTapWish,
	cheapWidened bool,
) (tapPlan, bool) {
	need := cost.GenericWithX(xValue)
	used := make([]bool, len(sources))
	// #2461: WHICH slots of each source a coloured requirement has
	// booked, not how many. A count cannot tell a Simic Growth
	// Chamber's {G} from its {U}: with one {U} booked the next search
	// started at slot 1 and found that same {U} again, so {U}{U} was
	// "paid" by one {G}{U} land.
	consumed := make([][]bool, len(sources))
	// ADR 0074 amendment (#4716): the colour each booked slot was booked
	// for, so a trigger slot's booking reaches the executor
	// (plannedTap.TriggerColors).
	booked := make([][]string, len(sources))
	for i := range sources {
		consumed[i] = make([]bool, len(sources[i].Slots))
		booked[i] = make([]string, len(sources[i].Slots))
	}
	// A plan taps each source at most once, so it is never longer than
	// the sources; the requirements can be as many as an announced X
	// (#3904).
	plan := make(tapPlan, 0, min(len(cost.Required), len(sources)))
	budget := AutoTapBudget
	// #1589: a Phyrexian slot a spend grant widened to any mana is
	// solved last, as the pool solver pays it last — the backtracking
	// would find the answer either way, but a wildcard tried first
	// spends the search budget on sources a narrower slot needed.
	//
	// #1600: and a widened slot no source of a colour it prints can
	// pay is DEFERRED to the generic recruit, exactly as the pool
	// solver defers it — so the plan and the payment agree on which
	// widened slots are paid as generic, and the planner never taps
	// an Orrery's colourless for a {R} a Mountain was there to pay.
	deferred := 0
	// #2392: the life a plan may spend on pain-tier sources, shared by
	// both passes — see painBudgetFor.
	pain := autoTapSpendBudget(g, controller, wish)
	if !solveColored(sources, used, consumed, booked, &plan, widenedLast(cost.Required), 0, &budget, &deferred, &pain, cheapWidened) {
		return nil, false
	}
	if budget <= 0 {
		return nil, false
	}
	// #6778: the recruit is greedy, so when it finds no plan it tries once
	// more letting a pick take any fuller candidate of its permanent, a
	// dearer one included (Ancient Tomb's {C}{C} beside its Urborg {B}),
	// within the pain budget. A plan the first pass finds is unchanged.
	usedBefore, planBefore, painBefore := append([]bool(nil), used...), len(plan), pain
	if !recruitGeneric(sources, used, consumed, &plan, need+deferred, &pain, false, newColorSpread(wish, cost, sources, used), wish.handNeeds(g, controller)) {
		copy(used, usedBefore)
		plan, pain = plan[:planBefore], painBefore
		if !recruitGeneric(sources, used, consumed, &plan, need+deferred, &pain, true, newColorSpread(wish, cost, sources, used), wish.handNeeds(g, controller)) {
			// #6833: the coloured pass may have booked a permanent's
			// smaller candidate, which the recruit cannot swap (the
			// permanent is in the plan, #779). Move each such booking
			// onto a fuller sibling and recruit once more.
			copy(used, usedBefore)
			plan, pain = plan[:planBefore], painBefore
			if !swapBookedForFullerSiblings(sources, used, consumed, booked, plan, &pain) {
				return nil, false
			}
			usedSwapped, painSwapped := append([]bool(nil), used...), pain
			if !recruitGeneric(sources, used, consumed, &plan, need+deferred, &pain, false, newColorSpread(wish, cost, sources, used), wish.handNeeds(g, controller)) {
				copy(used, usedSwapped)
				plan, pain = plan[:planBefore], painSwapped
				if !recruitGeneric(sources, used, consumed, &plan, need+deferred, &pain, true, newColorSpread(wish, cost, sources, used), wish.handNeeds(g, controller)) {
					return nil, false
				}
			}
		}
	}
	dropReadsAddingNoColor(sources, used, consumed, &plan, planBefore, need+deferred, &pain)
	stampTriggerColors(plan, sources, used, booked)
	stampBookedColors(plan, sources, used, booked)
	return plan, true
}

// stampBookedColors hands the executor the colour the solve booked each
// slot of a source with a choice of colours for, as plannedTap.Slots
// ("" for a slot the coloured pass left to generic, which stays a free
// pick). Without it the executor re-picked greedily, source by source in
// plan order, and the most restrictive pip came first: an Arcane Signet
// booked for Kaust's {R/W} made the {G} a Forest was booked for, and the
// Forest then had nothing to pay, so a cast the planner had proved
// payable was refused (#6694). Only an entry the planner has not
// already given its slots (a pinned candidate) is stamped, and only when
// one of its own slots offers two or more colours.
func stampBookedColors(plan tapPlan, sources []tapSource, used []bool, booked [][]string) {
	for i := range sources {
		s := &sources[i]
		if !used[i] || !hasMultiOptionSlot(s.Slots[:s.ownSlots()]) {
			continue
		}
		own := booked[i][:s.ownSlots()]
		hasBooking := false
		for _, c := range own {
			hasBooking = hasBooking || c != ""
		}
		if !hasBooking {
			continue
		}
		for p := range plan {
			if plan[p].CardID != s.CardID {
				continue
			}
			if plan[p].Slots == nil {
				plan[p].Slots = make([]plannedSlot, len(own))
				for k, c := range own {
					plan[p].Slots[k] = plannedSlot{Color: c}
				}
			}
			break
		}
	}
}

// sortTapSources orders candidates for the coloured pass: the wish
// first, then the tiers, then restrictiveness. Shared by the ordinary
// planner and #2455's costed planner, so the two reach for sources in
// the same order.
func sortTapSources(sources []tapSource) {
	sort.SliceStable(sources, func(i, j int) bool {
		// #1212: a source the spell can read back comes first. Above
		// restrictiveness rather than below it, because the point is
		// to get the wished source INTO the plan at all; the solver
		// backtracks, so preferring a less restricted source here
		// costs a little search and never an answer.
		//
		// #1215 raised it to the TOP, above the sacrifice tier below
		// and the frozen one. The wish is an explicit instruction from
		// the card being cast and the tiers are the planner's own
		// thrift, so the wish wins — and it has to, because the two
		// meet on exactly one kind of source: a Treasure is both the
		// commonest wished source and a self-sacrificing one, so a
		// wish ranked under the tier would never fire for the family
		// it was written for. See orderUnusedByGenericPreference for
		// the same order and the rest of the argument.
		if sources[i].Wanted != sources[j].Wanted {
			return sources[i].Wanted
		}
		// #1621: the costless once-each-turn ability is the LAST tier,
		// below even a card out of hand — tested first of the tiers
		// because the first key to differ decides.
		if sources[i].FreeOncePerTurn != sources[j].FreeOncePerTurn {
			return !sources[i].FreeOncePerTurn
		}
		// #1215: a source the cost EATS sorts behind everything else,
		// frozen sources included — the coloured pass takes the first
		// source that fits, so an UNWISHED Treasure is only reached
		// when no land, rock or creature on the board could have paid
		// the pip.
		// #1228: and the last-resort tier below the last-resort tier.
		// A source that LEAVES THE HAND to pay for itself is ranked
		// below a sacrifice source, so the order reads
		// ordinary → frozen → sacrificed → out of hand. It is a key
		// ABOVE Sacrifices because the keys are applied in order and
		// the first one to differ decides: putting it above is what
		// makes every hand source sort behind every Treasure.
		if sources[i].LeavesHand != sources[j].LeavesHand {
			return !sources[i].LeavesHand
		}
		// ADR 0093: a creature's granted mana ability shares the tier.
		if sources[i].lastResort() != sources[j].lastResort() {
			return !sources[i].lastResort()
		}
		// #1242: inside the sacrifice tier, a creature body last. It is
		// only ever set alongside Sacrifices, so among ordinary sources
		// both sides are false and the key is inert.
		if sources[i].SacrificesCreature != sources[j].SacrificesCreature {
			return !sources[i].SacrificesCreature
		}
		// tap51 (#8266): and among the noncreature sacrifices, a land
		// after a Treasure, a Gold or a Lotus Petal. Below the creature
		// key, so it never reaches past a Spawn. Inert outside the tier.
		if sources[i].SacrificesLand != sources[j].SacrificesLand {
			return !sources[i].SacrificesLand
		}
		// #2392: a source that costs life after every painless one,
		// frozen included, and before every sacrificed one (tested
		// after the sacrifice keys, so it ranks above them). Among two
		// pain sources, the cheaper first.
		// ADR 0129 §5, owner decision 2: the energy tier comes before
		// the pain tier, and inside it the source spending the least
		// energy first.
		if ti, tj := sources[i].costTier(), sources[j].costTier(); ti != tj {
			return ti < tj
		}
		if sources[i].Energy != sources[j].Energy {
			return sources[i].Energy < sources[j].Energy
		}
		if sources[i].Pain != sources[j].Pain {
			return sources[i].Pain < sources[j].Pain
		}
		// #6856: a permanent the cast sacrifices, before every other
		// source that costs only its tap. Below the cost tiers, so a
		// doomed painland's coloured half still costs its point of life.
		if sources[i].Doomed != sources[j].Doomed {
			return sources[i].Doomed
		}
		if sources[i].Frozen != sources[j].Frozen {
			return !sources[i].Frozen
		}
		// #3853: what the source's spend rider would do for THIS spell.
		// Below every tier above, for the reason the colour wish is: a
		// rider is a bonus, and a bonus does not pay for a Treasure or a
		// point of life. Above restrictiveness, because the point is to
		// get the source into the plan at all.
		if sources[i].RiderRank != sources[j].RiderRank {
			return sources[i].RiderRank < sources[j].RiderRank
		}
		// #3874: restricted mana this cast may spend before mana any
		// cast could — see tapSource.Restricted.
		if sources[i].Restricted != sources[j].Restricted {
			return sources[i].Restricted
		}
		// tap61 (#8484): a row that removes a counter from its source
		// after one that costs only a tap. Above Keep, so Birds of Paradise
		// pays a {W} before a Vivid land's charge counter does.
		if sources[i].SpendsCounter != sources[j].SpendsCounter {
			return !sources[i].SpendsCounter
		}
		// #6690: a plain source before a utility land or rock, and that
		// before a mana creature. Above restrictiveness, so a dual pays a
		// {G} before an Elf that makes only {G}.
		if sources[i].Keep != sources[j].Keep {
			return sources[i].Keep < sources[j].Keep
		}
		// ADR 0074 amendment (#4716): restrictiveness is the source's OWN
		// slots, and between two sources equal on those, the one triggers
		// add more to comes first. A Forest under Wild Growth then pays
		// {G}{G} alone, where scoring its extra {G} would rank it behind
		// the plain Forest and tap both. With no trigger slot anywhere both
		// keys are the old score and a tie, so the order is unchanged.
		if ri, rj := restrictivenessScore(sources[i]), restrictivenessScore(sources[j]); ri != rj {
			return ri < rj
		}
		if sources[i].TriggerSlots != sources[j].TriggerSlots {
			return sources[i].TriggerSlots > sources[j].TriggerSlots
		}
		// tap67 (#8575): between rows equal on their own slots, the row
		// whose permanent makes fewer colours across all its rows first,
		// as #6777 reads a permanent for the generic recruit. A Vivid
		// Grove's {G} row ties a Forest's, but tapping the Grove spends
		// its any-colour counter row too: the Forest pays and the Grove
		// stays open for any colour. A counter row is still last
		// (SpendsCounter, above).
		if sources[i].PermanentColors != sources[j].PermanentColors {
			return sources[i].PermanentColors < sources[j].PermanentColors
		}
		// tap17 (#7326): between sources equal on every key above, the
		// tap of a permanent that keeps a tapless row (Heart of Ramos's
		// sacrifice) before a Mountain: it still makes that mana after.
		if sources[i].KeepsTapless != sources[j].KeepsTapless {
			return sources[i].KeepsTapless
		}
		// #7558 (tap23): between two mana creatures equal on every key above,
		// the smaller body first, so a Werebear stays untapped to attack
		// or block and the Llanowar Elves pays.
		return sources[i].Fight < sources[j].Fight
	})
}

// painBudgetFor is how much life an auto-tap plan may spend on pain-tier
// sources (#2392): one less than the controller's life total, so the
// automatic payment never takes a player to 0 or below.
//
// That is a bar the planner holds itself to, not a rule. CR 119.4 lets a
// player pay life down to exactly 0, and a painland's damage is not a
// cost at all, so a player at 1 life may tap Mana Confluence or a Shivan
// Reef's coloured half and lose — but a click that casts a spell must
// never be the click that loses the game. They stay one deliberate tap
// away, from the permanent's own ability menu.
//
// The sum is the plan's, not each source's: two painlands at 2 life are
// one too many. A life cost's own CR 119.4 and CR 119.8 test is asked
// per ability by autoTapAbilityAccepts, which this budget then bounds.
//
// Caller must hold g.mu.
func painBudgetFor(g *Game, controller uuid.UUID) int {
	p := g.playerByIDLocked(controller)
	if p == nil || p.Life <= 1 {
		return 0
	}
	return p.Life - 1
}

// tapSource is one available mana ability on the battlefield. Slots
// is the parsed Produced string — a list of ProducedManaEntry,
// each with an Options set of legal colors. Sol Ring is two C
// slots; Birds of Paradise is one 5-color slot; Arcane Signet
// (Bant) is one 3-color slot (server-narrowed by commander
// identity at gather time).
type tapSource struct {
	CardID uuid.UUID
	Slots  []ProducedManaEntry
	Frozen bool

	// OffIdentity is a WUBRG bitmask of the colours outside the payer's
	// commander colour identity (stampOffIdentity, #8559). The generic
	// order counts them for nothing. Zero without a known identity.
	OffIdentity uint8

	// Sacrifices marks a source whose mana ability eats the source
	// as part of its cost (#1215) — a Treasure, a Lotus Petal. The
	// planner takes one only when nothing else can pay: it is the
	// LAST-resort tier, behind Frozen, because missing one untap is
	// a permanent coming back next turn and a cracked Treasure is a
	// resource gone for good.
	//
	// UNLESS Wanted is set. The spell that asked for Treasure mana
	// asked for the Treasure to be cracked, and its wish is read
	// first in both comparators — see the sort in
	// autoTapPreferringLocked.
	Sacrifices bool

	// Depletes marks a source whose row spends a counter its declared
	// rider sacrifices it without (#8134: the depletion lands, Gemstone
	// Mine). Each use is one of the land's last, so it shares the
	// sacrifice tier (lastResort): reached for only when nothing that
	// untaps could pay. The activation that takes the last counter also
	// sets Sacrifices.
	Depletes bool

	// SpendsCounter marks a row whose cost removes a counter from its
	// source (tap61, #8484): a Vivid land's or Tendo Ice Bridge's
	// "{T}, Remove a charge counter: Add one mana of any color", Mirrodin's
	// Core's. The land stays, but the counter is gone for every later turn,
	// so among sources equal on the tiers, the riders and the restriction it
	// comes after a row that costs only its tap: Truga Jungle's grant on the
	// same land, an Island, a Reflecting Pool or Birds of Paradise. Above
	// #6690's Keep, because a tap comes back next turn and a counter does not.
	SpendsCounter bool

	// Lone is how many of the colours this candidate's permanent makes no
	// other permanent the plan leaves untapped makes (tap63, #8560),
	// stamped by recruitGeneric before it orders the generic recruit
	// (genericRank.lone). Zero outside it.
	Lone int

	// PermanentColors is how many colours the permanent's candidates make
	// between them (tap67, #8575; permanentGenericTiers): a Vivid Grove's
	// {G} row is 5 while its counter row is a candidate, a Forest's 1.
	// Stamped at gather (stampPermanentColors), read by sortTapSources
	// below restrictiveness only.
	PermanentColors int8

	// SacrificesCreature marks a Sacrifices source that is a CREATURE
	// (#1242) — an Eldrazi Spawn, an Eldrazi Scion. Never set without
	// Sacrifices.
	//
	// The creature question #1242 left open, answered as an ORDER and
	// not as an exclusion. A Spawn kept back to chump-block is closer
	// to the TapOthers bar (#758) than a Treasure is, and the planner
	// cannot weigh combat — but the Spawn's own printed text names it
	// as a mana source, which Springleaf Drum's victim never is, and
	// refusing it would put the Eldrazi-ramp archetype back where
	// #1242 found it: a board of Spawn reading as "missing {3}" to the
	// preview, the strict gate and every bot. So a creature the cost
	// eats is the LAST sacrifice the planner reaches for — behind every
	// Treasure and Gold, still above a card out of hand — and a player
	// who wants one kept locks it in the preview, which is what the
	// lock exists for.
	//
	// #7562 (owner decision, 2026-12-23) narrows it: on a generic pip an
	// Eldrazi Spawn or Scion token goes before a Treasure or a Gold,
	// whose colour is worth more than the body. That is a step on the
	// finished plan (spawnForTreasureLocked), so this key and the order
	// of every other sacrifice are unchanged.
	SacrificesCreature bool

	// SacrificesLand marks a Sacrifices source that is a LAND (tap51,
	// #8266): Archaeological Dig's any-colour row, Crystal Vein's
	// {C}{C}, Svyelunite Temple's {U}{U}. Set only with Sacrifices or
	// Depletes (#8134: every use of a depletion land is one of its last).
	// A land sacrificed for mana is a source gone from every later turn,
	// where a Treasure, a Gold or a Lotus Petal was made to be used up
	// once. So inside the sacrifice tier a land comes after every
	// noncreature sacrifice. It stays ahead of a creature body
	// (SacrificesCreature, #1242) and is tested before that key, so the
	// order reads Treasure → land → Spawn, and #7562's blocker check
	// (autotap_spawn.go) still decides whether a Spawn is spent.
	SacrificesLand bool

	// OneColor is set on a candidate that exists only because its
	// permanent adds "N mana of any one color" (#779): the ONE colour
	// this candidate spends the source's single pick on, with Slots
	// already flattened to that colour's amount. A Gilded Lotus
	// contributes five such candidates, a Nyx Lotus one per colour it
	// has devotion to, and they are ALTERNATIVES — tapPlan.hasCard
	// keeps the solver from taking two of them.
	//
	// Empty on every ordinary source.
	OneColor string

	// DifferentColors is OneColor's sibling for an "N mana of different
	// colors" source (#2558): the one set of colours this candidate
	// spends the source's pick on, with Slots already expanded to one
	// fixed slot per colour. Firemind Vessel contributes ten such
	// candidates, one per pair, and they are alternatives exactly as a
	// Gilded Lotus's are. Nil on every other source.
	DifferentColors []string

	// Wanted marks a source whose kinds satisfy the announcement's
	// wish (#1212) — a Treasure, when the spell being cast reads "if
	// mana from a Treasure was spent to cast it".
	//
	// A preference and nothing more: it reorders two comparators and
	// is not consulted anywhere a source could be dropped. False on
	// every source of every ordinary cast, which is nearly all of
	// them.
	//
	// #1215: it is the FIRST key of both comparators, above
	// Sacrifices and Frozen. Until that issue the wished source could
	// not be planned at all — a Treasure was not a candidate — so the
	// hint's headline card was the one card it never reached.
	Wanted bool

	// RiderRank is what this ability's spend riders would do for the
	// spell being cast (#3853): -1 when one would fire, +1 when it has
	// riders and none would (the source is HELD BACK behind ordinary
	// ones), 0 for a source with no rider or one the planner cannot
	// judge. A TIER and not an exclusion: it reorders the two
	// comparators and is consulted nowhere a source could be dropped.
	// Zero on every source of every cast that names no object.
	RiderRank int8

	// Restricted marks a candidate whose mana carries a spend
	// restriction (#3874): Cavern of Souls' coloured half, a Delighted
	// Halfling's legendary-only half, Ancient Ziggurat. It is a
	// candidate at all only because the cast being paid for is one the
	// restriction admits (autoTapAdmitsRestricted). An ORDERING key below
	// RiderRank in both comparators: mana that can pay only for some
	// spells is spent on one it can pay for before mana that could pay
	// for anything, the rule the pool solver already spends by (ADR 0040
	// §4, restricted mana first).
	Restricted bool

	// Taps marks a candidate whose ability costs {T}. KeepsTapless marks
	// a {T} candidate whose permanent also has a candidate that needs no
	// {T} (a Ramos artifact's "Sacrifice this: Add {B}"), which stays a
	// source after the tap (tap17, #7326; see autotap_tapless.go). An
	// ORDERING key only, the last before the slot count.
	Taps         bool
	KeepsTapless bool

	// Fight is a mana creature's body (autoTapFightRank): its power,
	// then its toughness. Zero on every source that is not a creature.
	// The LAST key of both comparators (tap23): between two candidates
	// equal on everything else, the smaller creature taps first.
	Fight int16

	// Pair is the part the ability can play in a tap-then-sacrifice pair
	// (#7326): the one case where one payment may book two of a
	// permanent's candidates. Read only by autotap_paired.go.
	Pair manaPairRow

	// ReadsColor marks a source whose colours the spell being cast reads
	// back (#3853): it can make a colour a Spec.WantsColors card names,
	// or any colour at all for a converge / sunburst card. Read by the
	// generic recruit only. Same bound as Wanted.
	ReadsColor bool

	// LeavesHand marks a source that is NOT A PERMANENT: a card in
	// the controller's hand whose mana ability functions from there
	// (CR 113.6) and pays for itself by exiling the card (#1228) — a
	// Simian Spirit Guide, an Elvish Spirit Guide.
	//
	// It is the last tier of the ordering, below even Sacrifices, and
	// the whole argument is one sentence: a Treasure is a resource
	// the player already put on the table and a card in hand is a
	// spell they have not played yet, so the planner spends the
	// Treasure first. Both comparators read it immediately above
	// Sacrifices, which is what makes "below" true — the keys apply
	// in order and the first to differ decides.
	//
	// Nothing else reads it. The EXECUTOR does not: it re-finds the
	// planned card in whatever zone holds it now
	// (materializePlanLocked), for the same reason it re-asks the
	// gate, the sickness and the counter cost — a plan can arrive
	// stale, and a bit carried on the plan would be a second opinion
	// about where a card is.
	LeavesHand bool

	// Ref names the mana ability this candidate books (ADR 0093
	// Decision 6) — one permanent contributes one candidate per
	// acceptable ability, as mutually exclusive alternatives. Carried
	// onto the plan so the executor fires the ability the solver
	// priced, re-validated through the same picker. Empty for a hand
	// source, which has one.
	Ref string

	// GrantedCreature marks a candidate that is a CREATURE's GRANTED
	// mana ability (ADR 0093 Decision 6, owner decision 2026-09-24) —
	// every creature under Cryptolith Rite. It is planned only as a
	// last resort, in the tier #1215 gave the self-sacrificing
	// sources: an auto-paid cast must not tap the creatures the player
	// meant to attack or block with, and a Rite would otherwise turn
	// every body on the board into the first source the planner
	// reached for. A creature's OWN mana ability (Llanowar Elves) is an
	// ordinary source, as it always was, and so is a noncreature's
	// grant (a Forest under Chromatic Lantern). tap61 (#8486): so is
	// a grant on a creature that has a {T} mana row of its own, which
	// is tapped for mana either way (Birds of Paradise under Llanowar).
	GrantedCreature bool

	// FreeOncePerTurn marks a candidate whose mana ability costs its
	// source NOTHING and is bounded by "Activate only once each turn"
	// (#1621) — Vivi Ornitier's "{0}". See autoTapFreeOncePerTurn for
	// what "nothing" admits.
	//
	// The LAST tier of both comparators, below LeavesHand (owner
	// decision 2026-09-30: "only when nothing else can pay"). Paying
	// with it destroys nothing and taps nothing, but it spends the
	// turn's single activation, and a planner that reached for it to
	// save a Mountain would leave the player without it for the spell
	// they cast next. Below the hand tier too, because the ruling was
	// a floor under everything, not a slot between two tiers.
	FreeOncePerTurn bool

	// Pain is the life this candidate spends (#2392): its ability's
	// "Pay N life" cost plus the damage its declared rider deals the
	// controller (ManaAbilityShape.RiderSelfDamage). Mana Confluence is
	// 1, a painland's coloured half 1, Ancient Tomb 2; zero for every
	// painless source.
	//
	// A tier of both comparators: below a frozen source and above a
	// sacrificed one, so the planner spends life only when no untapped,
	// painless source could pay, and spends a point of life before it
	// cracks a Treasure. The solver also bounds a plan's total Pain by
	// painBudgetFor.
	Pain int

	// Table marks a candidate whose declared rider acts on the
	// controller's opponents (#4189): Grove of the Burnwillows gives each
	// of them life, Zhur-Taa Druid damages each. The planner taps it like
	// any source, but a click that casts a spell should not also feed or
	// ping the table when a quieter source could pay, so it shares the
	// pain tier (costTier) and is reached for only after every painless,
	// energy-free source. It spends nothing, so it needs no budget and
	// sorts ahead of a source that costs life (Pain is still 0).
	Table bool

	// Energy is the energy this candidate spends (ADR 0129 §5): its
	// ability's "Pay {E}" cost (Aether Hub). A tier of both comparators,
	// after every source that spends nothing but its tap and before the
	// pain tier (owner decision 2), and the solver bounds a plan's total
	// by the controller's energy (spendBudget).
	Energy int

	// Cost is the mana this candidate's ability owes, priced through
	// the CR 601.2f pass (#2455): a Signet's {1}. Zero on every source
	// the ordinary solver sees; only gatherCostedSources sets it.
	Cost ParsedCost

	// HandDemand is how many DISTINCT colours this candidate can make
	// that a spell still in the controller's hand (or the command zone)
	// prints in its cost (#3604, ADR 0136 amendment 2026-10-14). A
	// Forest is 1 while a green spell waits in hand and 0 otherwise;
	// Birds of Paradise is 2 when the hand wants green and red.
	//
	// An ORDERING key of the generic recruit and nothing else: it sorts a
	// source of a wanted colour behind one of an unwanted colour, so a
	// generic {1} is paid by the Island and not by the Forest the next
	// green spell needs. It never drops a candidate, so what is payable
	// is exactly what was payable before it existed.
	HandDemand int

	// TriggerSlots is how many of the LAST slots are not the source's
	// own mana but what triggered mana abilities add when it is tapped
	// (CR 605.1b, 605.4a; ADR 0074, amendment of 2026-10-30): Crypt
	// Ghast's {B} on a Swamp, Wild Growth's {G} on a Forest. The judge
	// that decides them is the one the executor fires them with
	// (manaTriggerFiringsLocked), so the plan counts exactly the mana
	// that arrives. Zero on every board with no mana trigger, and on a
	// source that is not tapped for mana. See autotap_trigger_mana.go.
	TriggerSlots int

	// TriggerFrom is the permanent each trigger slot's mana comes from
	// (the Aura, the Crypt Ghast), one per trigger slot: the token the
	// trigger mints names it, not the land, which is what #2455's costed
	// plan has to name when that mana funds a Signet (fundToken).
	TriggerFrom []uuid.UUID

	// Snow is whether the source's OWN slots make snow mana: the
	// permanent has the snow supertype (CR 205.4g) when it is gathered,
	// read off the same snapshot the minted tokens carry
	// (manaSourceKindsOf). Only snow mana pays an {S} (CR 107.4h,
	// #5986), so slotPays reads it. A trigger slot's mana comes from
	// the trigger's permanent, not this one, and is planned as nonsnow:
	// the weaker answer, and the clone check (planFundsLocked) is still
	// the payment's own solver. False for a card in a hand or graveyard,
	// which is not a permanent (manaSourceKindsLocked).
	Snow bool
	// Legendary is Snow for {L} (S82 #6479): the source's own slots make
	// mana from a legendary source.
	Legendary bool
	// Rainbow is Snow for {Z} (S8-19): the source could add two or more
	// colours of mana, so its own slots make rainbow mana.
	Rainbow bool

	// Keep is what leaving the source untapped is worth (#6690): a
	// creature's own mana ability, a land or rock with a non-mana
	// activated ability, or a plain source (keepPlain). An ORDERING key
	// of both comparators, below every thrift tier; see autotap_keep.go.
	// Never set on a source that is not a permanent.
	Keep int8

	// Doomed marks a candidate whose permanent this cast's own cost
	// sacrifices (#6856): it is named FALSE in the exclusions (ADR 0135
	// §4), so its mana abilities that do not sacrifice it are still
	// candidates. Tapping it costs nothing, since it leaves the
	// battlefield as the cost is paid; see autotap_doomed.go.
	Doomed bool

	// PinnedSlots fixes the colour of each of the source's own slots
	// for a candidate the planner expanded per pick (ADR 0074 amendment,
	// item 4): a source with two or more picks whose trigger mana
	// depends on them, so each combination is its own candidate. One
	// entry per own slot, "" for a slot that is not a pick. Carried to
	// plannedTap.Slots. Nil on every other candidate; a source with one
	// such pick carries it as OneColor instead.
	PinnedSlots []string
}

// plannedEntry is the plan entry booking this candidate, before the
// solve stamps what it booked (TriggerColors) or the generic recruit
// what it recruited the source for (Prefer).
func (s tapSource) plannedEntry() plannedTap {
	e := plannedTap{CardID: s.CardID, OneColor: s.OneColor, DifferentColors: s.DifferentColors, Ref: s.Ref}
	if len(s.PinnedSlots) > 0 {
		e.Slots = make([]plannedSlot, len(s.PinnedSlots))
		for k, c := range s.PinnedSlots {
			e.Slots[k] = plannedSlot{Color: c}
		}
	}
	if s.TriggerSlots > 0 {
		e.TriggerColors = make([]string, s.TriggerSlots)
	}
	return e
}

// ownSlots is how many of the candidate's slots are the source's own
// mana, the rest being trigger slots.
func (s tapSource) ownSlots() int { return len(s.Slots) - s.TriggerSlots }

// lastResort is the tier #1215 opened for the sources a plan should
// spend only when nothing else can pay: one the cost eats, and — ADR
// 0093 — a creature's granted mana ability. Read by both comparators.
func (s tapSource) lastResort() bool { return s.Sacrifices || s.GrantedCreature || s.Depletes }

// depletesSource reports the two #8134 marks of a row whose declared rider
// sacrifices its source when a counter runs out (RiderSacrificeWhenOutOf):
// that it depletes, and whether this activation takes the last counter,
// which sacrifices the source as surely as a Treasure's cost does.
func depletesSource(c *Card, ab *ManaAbilityShape) (depletes, last bool) {
	if c == nil || ab == nil || ab.RiderSacrificeWhenOutOf == "" {
		return false, false
	}
	left := c.Counters[ab.RiderSacrificeWhenOutOf]
	if rc := ab.RemoveCounters; rc != nil && rc.Counter == ab.RiderSacrificeWhenOutOf {
		left -= rc.N
	}
	return true, left <= 0
}

// gatherTapSources walks the battlefield and collects every mana
// ability the controller has access to. Foreign or excluded
// permanents are skipped, and so is a TAPPED one whose picked ability
// owes a {T} — a tapped Gold or Eldrazi Spawn is still a source
// (#1242), because its cost never asks it to be untapped. A card with
// several mana abilities the picker accepts contributes one candidate
// per ability (ADR 0093 Decision 6), as mutually exclusive
// alternatives — a Forest under Chromatic Lantern is both a {G} source
// and an any-colour one, and the solver books whichever the cost needs.
func gatherTapSources(g *Game, controller uuid.UUID, excluded map[uuid.UUID]bool, prefer ManaSourceKinds) []tapSource {
	return gatherSources(g, controller, excluded, &autoTapWish{kinds: prefer}, false)
}

// gatherWishedSources is gatherTapSources with the whole wish (#3853).
func gatherWishedSources(g *Game, controller uuid.UUID, excluded map[uuid.UUID]bool, wish *autoTapWish) []tapSource {
	return gatherSources(g, controller, excluded, wish, false)
}

// gatherSources is gatherTapSources with the one switch #2455 added:
// `costed` gathers the battlefield abilities that owe MANA
// (autoTapCostedAbilitiesFor, a Signet's "{1}, {T}") instead of the
// ones that owe none, through every other gate unchanged, and skips
// the hand: a Spirit Guide owes no mana. Each costed candidate carries
// its priced cost (tapSource.Cost).
func gatherSources(g *Game, controller uuid.UUID, excluded map[uuid.UUID]bool, wish *autoTapWish, costed bool) []tapSource {
	return gatherSourcesInto(nil, g, controller, excluded, wish, costed)
}

// gatherSourcesInto is gatherSources that writes a memoised gather into
// buf's array when it has the room (perf9, #3615): the copy of the memo's
// candidates each payment sorts and stamps was a tenth of a big board's
// allocation. A walk without the memo builds its own slice as before.
// The result is the caller's until it hands buf on again.
func gatherSourcesInto(buf []tapSource, g *Game, controller uuid.UUID, excluded map[uuid.UUID]bool, wish *autoTapWish, costed bool) []tapSource {
	// #6736: a pass that prices many payments gathers each seat once.
	if m := wish.memoFor(g); m != nil {
		out := wish.dropTapped(m.gatherInto(buf, g, controller, excluded, wish, costed))
		stampActivating(out, wish)
		stampDoomed(out, excluded)
		stampKeepsTapless(out)
		stampPermanentColors(out)
		wish.notePairs(out)
		return out
	}
	out := wish.dropTapped(gatherSourcesRaw(g, controller, excluded, wish, costed))
	stampHandDemand(g, controller, wish, out)
	wish.stampReads(out)
	stampActivating(out, wish)
	stampDoomed(out, excluded)
	stampKeepsTapless(out)
	stampPermanentColors(out)
	wish.notePairs(out)
	return out
}

// gatherSourcesRaw is gatherSources before #3604 stamps each candidate
// with the colours the rest of the hand needs.
// sourceFrozenLocked is #1242's Frozen: the untap step would not untap
// c. A function of its own, taking c by value, because the restriction
// check keeps the pointer it is handed: `&c` inline moved the loop's copy
// of every battlefield card to the heap on every gather, whether or not
// it taps (#3615).
func sourceFrozenLocked(g *Game, c Card, restrictions []boundUntapRestriction, controller uuid.UUID) bool {
	return untapStepRestrictedBy(&c, g, restrictions, false) || g.untapSkippedForLocked(&c, controller)
}

func gatherSourcesRaw(g *Game, controller uuid.UUID, excluded map[uuid.UUID]bool, wish *autoTapWish, costed bool) []tapSource {
	if g.Battlefield == nil {
		return nil
	}
	var out []tapSource
	restrictions := g.activeUntapStepRestrictionsLocked()
	var bars *WorldCostBars
	// The board's imposed sacrifices (Drought), asked once per gather
	// rather than once per mana ability: see ImposedSacrificeGate.
	var imposed ImposedSacrificeGate
	p := g.playerByIDLocked(controller)
	identity := commanderIdentityFor(g, p)
	// #1222: does anything on this board replace a mana production?
	// Asked ONCE, because the answer is no on ~every board and the
	// pricing below is a gather per colour per slot per source. See
	// producesManaReplacementsExistLocked.
	priceProduction := g.producesManaReplacementsExistLocked()
	// ADR 0074, amendment of 2026-10-30 (#4716): does any triggered mana
	// ability exist that a tap could fire? Asked ONCE, for the reason the
	// replacement question above is: on nearly every board the answer is
	// no, and then no production is built or judged and the gather is the
	// one it was. Off for the payers' fallback plan (countsTriggerMana).
	triggers := wish.countsTriggerMana() && g.manaTriggersExistLocked()
	// ADR 0166: while Word of Command makes this player play a card,
	// only their lands' mana abilities may be activated.
	landsOnly := g.LandManaOnlyLocked(controller)
	// #6204: under a Piracy permission another player's land is a source
	// too, for a CAST only (its mana may be spent only to cast spells),
	// never for the costed pass, and never while Word of Command limits
	// the player to their own lands.
	piracy := !costed && !landsOnly && wish.castSpend() != nil && g.MayTapForeignLandsLocked(controller)
	// tap55 (#8386, #8387): another permanent's toll on a tap for mana
	// (Manabarbs, Price of Glory), read once per gather. Nil on nearly
	// every board.
	tolls := g.tapTollsLocked(controller)
	active := g.activePlayerIDLocked()
	for _, c := range g.Battlefield.Cards {
		foreign := c.Controller != controller
		if foreign && (!piracy || !c.IsLand()) {
			continue
		}
		if landsOnly && !c.IsLand() {
			continue
		}
		// TRUE is excluded outright; a sacrifice-named permanent (FALSE,
		// ADR 0135 §4) is asked per ability below.
		if excluded[c.InstanceID] {
			continue
		}
		// S24: a permanent whose mana abilities can't be activated
		// (Arrest) is not a mana source, for the same reason a
		// gated ability isn't one below — planning it produces a
		// plan ActivateManaAbility then refuses with
		// ErrCantActivate, after the executor has already tapped
		// whatever came before it in the plan.
		if !CanActivateManaAbilities(&c) {
			continue
		}
		// ADR 0093 Decision 6: every acceptable ability is a candidate,
		// not only the first. The candidates of one permanent are
		// alternatives — tapPlan.hasCard keeps the solver from booking
		// two of them — and each carries the ref the executor fires by.
		//
		// #3874: the spend context the wish carries is what admits a
		// restricted ability (Cavern of Souls' coloured half for a
		// creature spell of the chosen type); the costed pass never
		// takes one — see autoTapWish.restrictedSpend.
		// #6690: asked once per permanent, and only of one with a
		// candidate (see keepOf below).
		keep, keepAsked := keepPlain, false
		keepOf := func() int8 {
			if !keepAsked {
				keep, keepAsked = autoTapKeepRank(g, &c), true
			}
			return keep
		}
		var cands []autoTapCandidate
		if costed {
			cands = g.autoTapCostedAbilitiesGatedFor(controller, c, &imposed)
		} else {
			cands = g.autoTapAbilitiesGatedFor(controller, c, wish.restrictedSpend(), &imposed)
		}
		// tap61 (#8486): a creature with a {T} mana row of its own is
		// tapped for mana either way, so a row granted to it taps no body
		// the planner would not already tap (Birds of Paradise under
		// Llanowar). Only a creature with no such row keeps ADR 0093
		// Decision 6's last-resort tier for its granted mana.
		ownTapRow := false
		for _, cand := range cands {
			if !cand.granted && cand.ab.TapCost {
				ownTapRow = true
				break
			}
		}
		for _, cand := range cands {
			picked := &cand.ab
			// tap45: a computed output only while the pool is empty
			// (costedComputedOutputOK).
			if costed && !g.costedComputedOutputOK(controller, picked) {
				continue
			}
			// S11-08: an ability whose mana could not pay this cast (a
			// painland's {C} for a cast that takes only mana from an
			// ability that cost life).
			if !wish.autoTapCandidateQualifies(c, picked) {
				continue
			}
			// #6204: of another player's land, only the {T} rows the
			// permission reaches (MayActivateManaLocked's own test).
			if foreign && !g.MayActivateManaLocked(controller, c, ZoneBattlefield, *picked) {
				continue
			}
			// ADR 0135 §4 (owner decision 3): a permanent named to a
			// sacrifice cost on this cast may still tap for mana (CR
			// 601.2g before 601.2h), but no ability that sacrifices it
			// may be planned — the cost would then have nothing to pay
			// with.
			if !autoTapMayUse(excluded, c.InstanceID, picked) {
				continue
			}
			// #1242: the tapped check lives AFTER the pick and asks only of
			// an ability that owes a {T}. It used to open the loop, which
			// was right while every planned ability tapped; a Gold that
			// something else tapped can still be sacrificed for mana. The
			// executor asks the same question through the same helper, so
			// the two cannot disagree.
			if g.manaSourceTappedOut(&c, picked) {
				continue
			}
			// #1445 / #1427: a source this ability would SACRIFICE or TAP
			// is not one while an effect has its exit paused on a CR 903.9
			// prompt — the card is already spent. See
			// refusePausedCostCardsLocked; the executor asks the same
			// question.
			if (picked.SacrificeCost || picked.TapCost) && g.zoneChangePausedLocked(c.InstanceID) {
				continue
			}
			// #3275: nor is one that can't be sacrificed, for an ability
			// that sacrifices it (the executor's validator refuses it).
			// #6753: the world rules are asked once per gather.
			if picked.SacrificeCost {
				if bars == nil {
					b := g.worldCostBarsLocked()
					bars = &b
				}
				if g.sacrificeCostBarredWithLocked(&c, *bars) {
					continue
				}
			}
			// #540: CR 302.6. A mana creature that entered this turn
			// cannot pay a {T} cost, and the auto-tapper is not a way
			// around the rule the hand-click path enforces — a Delighted
			// Halfling played this turn is not a mana source, and
			// planning it would produce a plan the executor now refuses,
			// stranding whatever it had already tapped.
			if g.manaTapBlockedBySicknessLocked(&c, picked, controller) {
				continue
			}
			// #1210, CR 602.5: the board-wide "can't be activated"
			// gate — Cursed Totem does not exempt mana abilities, so a
			// Birds of Paradise under one is not a mana source. THE
			// caller the cast gate has no equivalent of: the auto-tapper
			// never goes through ActivateManaAbility at all
			// (materializePlanLocked taps the permanent and mints its
			// mana directly), so this is not the usual "planning it would
			// produce a plan the executor refuses" — without it the plan
			// would SUCCEED and produce mana the rule forbids.
			if g.ActivationGateLocked(controller, c, ZoneBattlefield,
				ManaActivationAbilityOf(*picked)) != nil {
				continue
			}
			// S32 (#352): a gated ability is only a source while its
			// gate holds. Temple of the False God with four lands out
			// is not a mana source, and planning it would produce a
			// plan the executor then refuses with ErrConditionNotMet,
			// stranding whatever it had already tapped.
			if picked.Condition != nil && !picked.Condition(g, controller, c.InstanceID) {
				continue
			}
			// #789: a counter cost the planner can neither decide nor
			// afford. A Vivid land with no charge counters left is not a
			// mana source — planning it would produce a plan the
			// executor refuses, stranding whatever it had already
			// tapped, which is the same failure mode the sickness and
			// gate checks above exist to prevent.
			if !manaCounterCostPlannable(&c, picked) {
				continue
			}
			// What this source would really add — the derived or scaled
			// output, the activation's own option list (identity-first,
			// or the CR 903.4f narrowing) and the CR 106.12b window on
			// the amount, in that order. One helper since #1228, so the
			// hand walk below prices a source exactly as this one does;
			// see manaPlannableSlotsLocked for what each step is for.
			//
			// BEFORE the #1212 wish below, because this is the branch
			// that can still drop the source: a permanent the window
			// leaves with nothing to add is not a mana source, wished-for
			// or not, and tapping a land for no mana is worse than not
			// tapping it.
			slots, printed := manaPlannableSlotsShapeLocked(g, controller, c, picked, identity, priceProduction, true)
			if len(slots) == 0 {
				continue
			}
			// #1212: the wish, answered off the same snapshot the mana
			// this permanent produces will carry (manaSourceKindsOf), so
			// the planner and the record can never disagree about what
			// this source is. The AMOUNT it produces is priced above and
			// the KINDS it produces are unaffected by that — CR 106.12b
			// replaces how much mana is produced, not what produced it.
			kinds := manaSourceKindsOf(c)
			wanted := wish.kindSet() != 0 && kinds.HasAny(wish.kindSet())
			depletes, depletesLast := depletesSource(&c, picked)
			proto := tapSource{
				CardID: c.InstanceID,
				// #5986: what pays an {S} (CR 107.4h).
				Snow:      kinds.Has(ManaSourceSnow),
				Legendary: kinds.Has(ManaSourceLegendary),
				Rainbow:   kinds.Has(ManaSourceRainbow),
				// #3853: what this ability's spend riders would do for
				// the spell being cast.
				RiderRank: wish.riderRank(picked.SpendRiders),
				// #3874: restricted output the payment's spend context
				// admitted (the picker refuses it in every other).
				Restricted: manaAbilityRestricted(*picked) || foreign,
				// #1242: Frozen is a claim about an UNTAP the source would
				// miss, so it is asked only of a source this plan taps. A
				// sacrifice-only source is gone, not tapped.
				Frozen:             picked.TapCost && (sourceFrozenLocked(g, c, restrictions, controller) || tapTollLoss(tolls, c, controller, active)),
				Wanted:             wanted,
				Sacrifices:         picked.SacrificeCost || depletesLast,
				SacrificesCreature: picked.SacrificeCost && c.IsCreature(),
				// tap51 (#8266): a land last among the noncreature
				// sacrifices. #8134: a depletion land or Gemstone Mine
				// spends one of its last uses, so every use of it, not
				// only the one that sacrifices it, ranks there.
				SacrificesLand: (picked.SacrificeCost || depletes) && c.IsLand() && !c.IsCreature(),
				Depletes:       depletes,
				// tap61 (#8484): the counter the row removes.
				SpendsCounter: picked.RemoveCounters != nil,
				Taps:          picked.TapCost,
				Pair:          manaPairRowOf(picked),
				Ref:           cand.ref,
				// ADR 0093 Decision 6 (owner decision): a creature's
				// GRANTED mana is a last resort.
				GrantedCreature: cand.granted && c.IsCreature() && !ownTapRow,
				// #1621: the picker accepted an ability with no {T} and
				// no sacrifice, which it does only for a costless
				// once-each-turn one.
				FreeOncePerTurn: autoTapFreeOncePerTurn(*picked),
				// #2392: life the payment spends.
				Pain:  picked.LifeCost + picked.RiderSelfDamage + g.selfLifeGainLossLocked(controller, c.InstanceID, picked) + tapTriggerSelfDamage(&c, picked) + tapTollDamage(tolls, c, picked, controller, active),
				Table: picked.touchesOpponents() || tapTollGift(tolls, c, picked, controller, active),
				// ADR 0129 §5: energy the payment spends.
				Energy: picked.EnergyCost,
				// #2455: the mana the ability owes; zero unless costed.
				Cost: cand.cost,
				// #6690: what tapping it costs besides its mana.
				Keep: keepOf(),
				// tap23: the body a tap keeps out of combat.
				Fight: autoTapFightRank(&c),
			}
			// ADR 0074 amendment (#4716): CR 106.12 — only an ability
			// whose cost includes {T} taps the permanent for mana, so only
			// it can fire a triggered mana ability (the executor's own
			// `tapped` bit). A Gold, an Eldrazi Spawn and Vivi's {0} get
			// no trigger mana in the plan, as none fires in the pool.
			if triggers && picked.TapCost {
				out = g.appendTriggeredTapSourceLocked(out, proto, slots, c, controller, priceProduction, printed)
				continue
			}
			out = appendTapSource(out, proto, slots)
		}
	}
	if landsOnly {
		return stampOffIdentity(out, identity)
	}
	// #5896: the costed pass walks the same piles for a card whose mana
	// ability owes mana as well as its exile (Jack-o'-Lantern's "{1},
	// Exile this card from your graveyard"), through the costed picker.
	return stampOffIdentity(gatherManaZoneSources(g, controller, excluded, wish.kindSet(), identity, priceProduction, costed, out), identity)
}

// stampOffIdentity marks the colours outside the payer's commander
// colour identity on every candidate (tap65, #8559). Nothing in a
// Commander deck has a pip of such a colour, so a source makes it only
// for a generic cost: a stolen Castle Ardenvale's {W} in a Temur deck
// (#6204), or a donated permanent. The generic order counts the colour
// for nothing, as it counts {C}, so the Castle pays a generic before an
// Island. A game with no commander, or one whose commander's colours are
// unknown, is stamped with nothing and is unchanged.
func stampOffIdentity(out []tapSource, identity commanderIdentity) []tapSource {
	if identity.State != identityKnown || len(out) == 0 {
		return out
	}
	var off uint8
	for k, c := range "WUBRG" {
		if !containsColor(identity.Colors, string(c)) {
			off |= 1 << k
		}
	}
	if off == 0 {
		return out
	}
	for i := range out {
		out[i].OffIdentity = off
	}
	return out
}

// genericColourCount is the number of colours in `had` that count in
// the generic order: every one but those outside the payer's commander
// identity (stampOffIdentity).
func genericColourCount(had [5]bool, off uint8) int {
	n := 0
	for k, ok := range had {
		if ok && off&(1<<k) == 0 {
			n++
		}
	}
	return n
}

// gatherManaZoneSources is gatherTapSources' NON-BATTLEFIELD half
// (#1228, CR 113.6): the controller's own cards whose mana ability
// says it functions from the zone they are sitting in.
//
// The piles supportedManaAbilityZones admits: the hand (the two Spirit
// Guides) and the graveyard (Jack-o'-Lantern, #5896). The loop is
// written over the supported set rather than over `p.Hand` directly so
// that adding a zone is adding it in one place, the way
// legal.abilityZones and protocol.stampZoneAbilities are each one list.
//
// `costed` is gatherSources' switch (#2455): false offers the abilities
// that owe no mana (autoManaExileAbilityFor), true the ones that owe
// mana besides the exile (autoManaExileCostedFor, #5896), each carrying
// its priced cost for the costed solver.
//
// What it does NOT do, and each omission is a rule rather than a
// shortcut:
//
//   - no Tapped check and no {T}: the payment is the card LEAVING the
//     zone, which is what autoManaExileAbilityFor demands instead;
//   - no CanActivateManaAbilities: Arrest and Cursed Totem restrict a
//     PERMANENT, and layer 6 has nothing to say about a card in a
//     hand — the same omission ActivateManaAbility makes on this arm
//     and legal.activatedMoves makes on its own;
//   - no summoning-sickness check: CR 302.6 is about a permanent you
//     control, and a card in hand is neither;
//   - no untap-step (Frozen) tier: a card that is about to be exiled
//     will not miss an untap.
//
// The wish, the activation gate, the Condition, the CR 903.4f
// narrowing and the CR 614 production window are all asked exactly as
// the battlefield loop asks them, through the same helpers, because
// none of them is a fact about the battlefield.
//
// Caller must hold g.mu.
func gatherManaZoneSources(
	g *Game,
	controller uuid.UUID,
	excluded map[uuid.UUID]bool,
	prefer ManaSourceKinds,
	identity commanderIdentity,
	priceProduction bool,
	costed bool,
	out []tapSource,
) []tapSource {
	p := g.playerByIDLocked(controller)
	if p == nil {
		return out
	}
	for _, kind := range supportedManaAbilityZones {
		pile := playerManaZone(p, kind)
		if pile == nil {
			continue
		}
		for _, c := range pile.Cards {
			if excluded[c.InstanceID] {
				continue
			}
			var (
				picked *ManaAbilityShape
				cost   ParsedCost
			)
			if costed {
				picked, cost = g.autoManaExileCostedFor(controller, c, ManaAbilitiesForCard(c), kind)
			} else {
				picked = g.autoManaExileAbilityFor(controller, c, ManaAbilitiesForCard(c), kind)
			}
			if picked == nil || (costed && !g.costedComputedOutputOK(controller, picked)) {
				continue
			}
			// #1445: every source here leaves its zone to pay, so one
			// whose exit is already paused is already spent.
			if g.zoneChangePausedLocked(c.InstanceID) {
				continue
			}
			// #1210, CR 602.5: the board-wide "can't be activated"
			// gate, asked of the zone the card is in — the same call
			// ActivateManaAbility now makes, so a restriction that
			// reaches a hand activation reaches the planner too.
			if g.ActivationGateLocked(controller, c, kind,
				ManaActivationAbilityOf(*picked)) != nil {
				continue
			}
			if picked.Condition != nil && !picked.Condition(g, controller, c.InstanceID) {
				continue
			}
			slots := manaPlannableSlotsLocked(g, controller, c, picked, identity, priceProduction, false)
			if len(slots) == 0 {
				continue
			}
			out = appendTapSource(out, tapSource{
				CardID:     c.InstanceID,
				Wanted:     prefer != 0 && manaSourceKindsOf(c).HasAny(prefer),
				LeavesHand: true,
				// #5896: the mana the ability owes; zero unless costed.
				Cost: cost,
			}, slots)
		}
	}
	return out
}

// playerManaZone is the seat's own pile for a zone a mana ability may
// declare, or nil for a kind that is not one of a player's piles.
// Small and local because the one caller is the gather above; the
// view and the enumerator each have their own spelling of the same
// switch for their own projections.
func playerManaZone(p *Player, kind ZoneKind) *Zone {
	if p == nil {
		return nil
	}
	switch kind {
	case ZoneHand:
		return p.Hand
	case ZoneGraveyard:
		return p.Graveyard
	case ZoneCommand:
		return p.Command
	}
	return nil
}

// manaPlannableSlotsLocked is the produced-mana half of a gather: what
// this source would REALLY add right now, in the grammar the solver
// reasons in, or nil when it would add nothing and is therefore not a
// mana source at all.
//
// Factored out of gatherTapSources so the battlefield walk and the
// hand walk price a source identically (#1228). Three steps, each one
// the battlefield loop already took:
//
//  1. the derived or scaled output, computed rather than read off
//     Produced (Exotic Orchard, Cabal Coffers, Mage-Ring Network);
//  2. the activation's own option list — identity-first order, or the
//     CR 903.4f narrowing for a NarrowToCommanderIdentity source —
//     so the planner books exactly the colours the activation offers,
//     and a slot the narrowing empties is not a slot;
//  3. the CR 106.12b window on the AMOUNT (#1222), which can leave a
//     source with nothing to add.
//
// `fromTap` says whether the production being priced is a tap for mana
// (CR 106.12a). False for a hand source, which is not tapped and is
// not a permanent — so Mana Reflection's "if you tap a permanent for
// mana" does not double a Spirit Guide, which is the printed answer.
//
// Caller must hold g.mu.
func manaPlannableSlotsLocked(
	g *Game,
	controller uuid.UUID,
	c Card,
	picked *ManaAbilityShape,
	identity commanderIdentity,
	priceProduction, fromTap bool,
) []ProducedManaEntry {
	slots, _ := manaPlannableSlotsShapeLocked(g, controller, c, picked, identity, priceProduction, fromTap)
	return slots
}

// manaPlannableSlotsShapeLocked is manaPlannableSlotsLocked plus whether
// the CR 106.12b window left the slots as the activation prints them
// (`printed`): then the planner's slot k is the executor's slot k, and a
// colour pinned per slot (tapSource.PinnedSlots) means the same slot to
// both. True on every board with no production replacement.
//
// Caller must hold g.mu.
func manaPlannableSlotsShapeLocked(
	g *Game,
	controller uuid.UUID,
	c Card,
	picked *ManaAbilityShape,
	identity commanderIdentity,
	priceProduction, fromTap bool,
) (out []ProducedManaEntry, printed bool) {
	slots, err := manaAbilitySlotsLocked(g, controller, c.InstanceID, picked,
		g.maxCounterPaymentLocked(controller, c.InstanceID, picked.RemoveCounters))
	if err != nil || len(slots) == 0 {
		return nil, false
	}
	live := slots[:0]
	for _, slot := range slots {
		slot.Options = manaPickOptions(slot.Options, identity, picked.NarrowToCommanderIdentity)
		if len(slot.Options) == 0 {
			continue
		}
		live = append(live, slot)
	}
	slots = live
	if len(slots) == 0 {
		return nil, false
	}
	if priceProduction {
		priced := g.priceProducedSlotsLocked(controller, c.InstanceID, slots, fromTap)
		return priced, sameSlotShapes(slots, priced)
	}
	return slots, true
}

// sameSlotShapes reports whether two slot lists are the same slots: the
// same options in the same order, the same amounts and the same
// different-colours count, slot for slot.
func sameSlotShapes(a, b []ProducedManaEntry) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !sameOptions(a[i].Options, b[i].Options) || a[i].Distinct != b[i].Distinct || len(a[i].Amounts) != len(b[i].Amounts) {
			return false
		}
		for c, n := range a[i].Amounts {
			if b[i].Amounts[c] != n {
				return false
			}
		}
	}
	return true
}

// Return values of oneColorSlot.
const (
	// oneColorSlotNone: no slot is a "N mana of any one color" pick,
	// which is every source but the Lotus family.
	oneColorSlotNone = -1
	// oneColorSlotUnplannable: more than one such slot on one
	// ability. Two independent one-colour picks would be a cross
	// product of candidates for a shape no printed card has, so the
	// planner declines the source entirely and the player taps it by
	// hand — the same weaker-and-safe direction the restricted-output
	// exclusion takes.
	oneColorSlotUnplannable = -2
)

// oneColorSlot returns the index of the source's single "N mana of
// any one color" slot (ProducedManaEntry.OneColorAmounts), or one of
// the constants above.
func oneColorSlot(slots []ProducedManaEntry) int {
	found := oneColorSlotNone
	for i, slot := range slots {
		if !slot.OneColorAmounts() {
			continue
		}
		if found != oneColorSlotNone {
			return oneColorSlotUnplannable
		}
		found = i
	}
	return found
}

// appendTapSource turns one permanent's parsed slots into the
// candidate sources the solver may pick from.
//
// Usually that is exactly one candidate. #779: a permanent that adds
// "N mana of any one color" (Gilded Lotus, Lotus Field, Nyx Lotus,
// White Lotus Tile) contributes ONE CANDIDATE PER OFFERED COLOUR,
// each with the pick already flattened into that colour's amount —
// three {U} slots for a Gilded Lotus booked blue, four {G} slots for
// a Nyx Lotus with devotion G4. The solver then reasons about them
// with the model it already has (one slot, one mana, one colour), and
// the candidates are mutually exclusive because they name the same
// CardID (tapPlan.hasCard).
//
// This replaces #742's blanket skip. The skip was the weaker
// direction — a payable cast read as unpayable in strict mode, in the
// cast preview and to every bot (#779) — and the expansion is the
// stronger one that the one-pick activation can still honour, because
// each candidate spends the pick on exactly one colour.
//
// Surplus is not a problem the planner has to solve: a Gilded Lotus
// booked for {U}{U} leaves its third slot in the spare tally, which
// recruitGeneric spends on the generic half of the same cost, and
// anything still left floats (CR 106.4).
// `proto` carries everything about the source that is not its slots —
// the card, its tier bits and the wish — so the tiers can grow (#1215
// added Sacrifices, #1228 LeavesHand) without this function growing
// another positional bool for each.
func appendTapSource(out []tapSource, proto tapSource, slots []ProducedManaEntry) []tapSource {
	// #2558: an "N mana of different colors" slot is one candidate per
	// set of N colours, each with the slot expanded to one fixed slot
	// per colour — the Lotus expansion below, with a set in place of a
	// colour. A source that also has a one-colour pick, or two such
	// slots, is a shape no printed card has; the planner declines it
	// and the player taps it by hand.
	switch di := differentColorSlot(slots); di {
	case oneColorSlotNone:
	case oneColorSlotUnplannable:
		return out
	default:
		if oneColorSlot(slots) != oneColorSlotNone {
			return out
		}
		pick := slots[di]
		for _, set := range differentColorSets(pick.Options, pick.DistinctCount(pick.Options)) {
			variant, ok := expandDifferentColors(slots, set)
			if !ok {
				continue
			}
			candidate := proto
			candidate.Slots = variant
			candidate.DifferentColors = set
			out = append(out, candidate)
		}
		return out
	}
	idx := oneColorSlot(slots)
	switch idx {
	case oneColorSlotNone:
		proto.Slots = slots
		return append(out, proto)
	case oneColorSlotUnplannable:
		return out
	}
	pick := slots[idx]
	for _, color := range pick.Options {
		n := pick.AmountFor(color)
		if n <= 0 {
			// A zero-amount option adds nothing; ParseProducedMana
			// already drops those, so this is belt-and-braces.
			continue
		}
		variant := make([]ProducedManaEntry, 0, len(slots))
		variant = append(variant, slots[:idx]...)
		for k := 0; k < n; k++ {
			variant = append(variant, ProducedManaEntry{Options: []string{color}})
		}
		variant = append(variant, slots[idx+1:]...)
		candidate := proto
		candidate.Slots = variant
		candidate.OneColor = color
		out = append(out, candidate)
	}
	return out
}

// autoTapAbilityFor picks the one mana ability the auto-tapper is
// willing to fire on a permanent, or nil when none qualifies. Shared
// by the planner (gatherTapSources) and the executor
// (materializePlanLocked) so the two can never disagree about which
// ability index a planned card is going to be tapped for.
//
// A METHOD since #1183, because one of the exclusions is a fact about
// the game rather than about the ability shape: an exhaust ability
// this OBJECT has already activated is not a mana source. Putting it
// here rather than beside the sickness and gate checks at the two call
// sites is the point — a card with two mana abilities whose FIRST is a
// spent exhaust still auto-taps the second, which a per-source check
// outside the picker would have got wrong.
//
// One demand first: the ability has to cost the SOURCE something — a
// {T}, or the source itself (#1242). An ability with neither is bounded
// only by components the exclusions below refuse anyway, and a
// battlefield mana ability with no cost at all would be a source the
// planner could book without limit. Before #1242 the demand was "a
// {T}", which is what kept a Gold token, an Eldrazi Spawn and an
// Eldrazi Scion — "Sacrifice this: Add …" and nothing else — out of
// every plan.
//
// #1621 adds the one exception, and it is bounded rather than free: an
// ability that costs NOTHING and declares "Activate only once each
// turn" (Vivi Ornitier's {0}) — see autoTapFreeOncePerTurn. The bound
// is the declared bit, which is what keeps it from being the unlimited
// source the demand exists to refuse.
//
// Then eight exclusions, all for the same reason — the auto-tapper's
// contract is "no further player decisions and no hidden costs":
//
//   - an EXILE-A-CARD cost (#1283, Cadaverous Bloom's "Exile a card
//     from your hand"), on the ground the discard bullet below gives:
//     WHICH card is a decision. It is not the Spirit Guides'
//     ExileSelf, which names the source and asks nothing — that one
//     has its own picker, autoManaExileAbilityFor;
//
//   - a SPENT EXHAUST ability cannot be activated at all (#1183), and
//     the planner must not book mana the executor would then refuse to
//     mint. It is the strongest of the exclusions: the others are the
//     planner declining a decision it may not make, this one is the
//     rule;
//
//   - a sacrifice cost that names OTHER permanents (Ashnod's Altar's
//     "Sacrifice a creature") needs a permanent named, and naming one
//     is a decision the planner may not make. #1215: this used to read
//     `a.SacrificeCost`, which is the OTHER clause — the one that eats
//     the SOURCE (a Treasure, a Lotus Petal) and needs no decision at
//     all, because ActivateManaAbility pays it off the source's own
//     ID. The two were folded into one exclusion and the half that
//     asks nothing was excluded with the half that asks. A board of
//     Treasures read as unpayable to the cast preview, to the strict
//     gate and to every bot, and #1212's source wish could not reach
//     the one family it was built for;
//
//   - a cost that ADDS a counter spends a resource the player never
//     agreed to spend (#789) — a -1/-1 counter on Devoted Druid stays;
//
//   - a life cost the player cannot pay right now (CR 119.4, CR 119.8).
//     A payable one is planned since #2392, in the pain tier, and so is
//     a rider that declares its damage (RiderSelfDamage), the life it
//     gains (RiderSelfLifeGain, #4185) or what it does to each opponent
//     (RiderOpponentLifeGain, #4189); a rider that
//     declares none of these is a closure the planner cannot read, and
//     it stays out. A declared damage TRIGGER (TriggerOpponentDamage,
//     #4928) is no rider and no cost; it only tiers the source as Table;
//
//   - a MANA cost is recursive (the Signet cycle, Cabal Coffers): the
//     planner would have to solve a second cost to fund the first, so
//     the ORDINARY solver leaves such a source out — unless a CR 601.2f
//     modifier prices the component away to nothing (#1191: Boom
//     Scholar's exhaust discount reaches Loot, the Pathfinder's
//     "{G}, {T}"), in which case there is no second cost left to solve
//     and the source is plannable exactly as if it had never printed
//     one. #2455: when the ordinary solver finds no plan, the costed
//     planner (autotap_costed.go) solves the second cost too, funding
//     a Signet's {1} from the plan's other sources;
//
//   - RESTRICTED output (Ancient Ziggurat, Eldrazi Temple, Cavern of
//     Souls' and Delighted Halfling's coloured halves) is planned only
//     for a CAST (#3874, ADR 0040 amendment 2026-10-16) or an ACTIVATED
//     ABILITY (#7847, amendment 2026-12-24) its restrictions admit. With
//     the object known and the restriction satisfied the restriction is
//     a filter the payment already passes, not a decision: Cavern's mana
//     for the Elf it was named for is the mana the card exists to make,
//     and its rider fires. Every other payment — one the restriction
//     refuses, a prompt's cost, a payment with no stated object — still
//     plans around it, as S32 did for all of them ("a decision, not a
//     resource"): there the planner cannot know what the mana was being
//     kept for. See autoTapAdmitsRestricted.
//
// The mana-cost and restricted bullets are simplifications, both in the
// WEAKER-than-printed direction: the cards are fully activatable by hand
// from the permanent's ability menu, and mana already floated from them
// is spent by the cast path like any other (that is the point of the
// spend context — see mana_restriction.go).
//
// The painland and Talisman cycles offer the planner BOTH halves since
// #2392: the painless "{T}: Add {C}" is an ordinary candidate and the
// coloured half a pain-tier one, so a generic pip still taps the land
// for {C} and only a coloured pip nothing painless can pay costs the
// point of damage. Ancient Tomb and Mana Confluence are pain-tier
// sources outright. Before #2392 all of them were hand-tap only, and a
// spell only they could pay for read as uncastable.
//
// City of Brass deliberately does NOT drop out: its pain is a
// separate "whenever this land becomes tapped" TRIGGER, not part of
// the mana ability, and it fires on the EventTapCard that
// materializePlanLocked emits just as it does on a hand-clicked
// activation. Auto-tapping it costs the printed point of damage,
// which is the right answer.
//
// S15's other standing limitation — one ability per card — is gone
// since ADR 0093 (Decision 6): the planner offers every acceptable
// ability through autoTapAbilitiesFor, as mutually exclusive
// alternatives (tapPlan.hasCard keeps the solver from tapping one
// permanent twice). This function is now the "first acceptable" pick,
// kept for a plan entry that booked no particular ability.
//
// `source` is the permanent itself, not just its ID (#1191): pricing
// a ManaCost component through the CR 601.2f pass needs a Card to
// build the CostQuery from, exactly as abilityCostQueryLocked does for
// a CR 602 ability.
//
// Caller must hold g.mu.
func (g *Game) autoTapAbilityFor(asker uuid.UUID, source Card, abilities []ManaAbilityShape) *ManaAbilityShape {
	for i := range abilities {
		if g.autoTapAbilityAccepts(asker, source, abilities[i]) {
			a := abilities[i]
			return &a
		}
	}
	return nil
}

// autoTapCandidate is one mana ability of a permanent the auto-tapper
// is willing to fire, with the ref that names it (ADR 0093 Decision 5).
type autoTapCandidate struct {
	ab      ManaAbilityShape
	ref     string
	granted bool
	// cost is the priced mana the ability owes (#2455). Zero for every
	// candidate autoTapAbilitiesFor returns.
	cost ParsedCost
}

// autoTapAbilitiesFor is every mana ability of a permanent the
// auto-tapper is willing to fire, in ability-list order (ADR 0093
// Decision 6). Before ADR 0093 the planner took only the FIRST: a
// Llanowar Elves under Cryptolith Rite was only ever planned for {G}
// and a Forest under Chromatic Lantern only for {G}, so a payment that
// existed was not found. The planner now offers one candidate per
// ability, and the candidates of one permanent are mutually exclusive
// alternatives (tapPlan.hasCard), exactly as #779's per-colour
// candidates of one Gilded Lotus are.
//
// The executor re-finds the ability the plan booked by its ref
// (autoTapAbilityForRef), so the two halves still read one picker.
//
// `spend` is the payment the plan is for (#3874): a restricted ability
// is a candidate only when it admits it (autoTapAdmitsRestricted). Nil
// for a caller with no payment in hand, which admits none.
//
// Caller must hold g.mu.
func (g *Game) autoTapAbilitiesFor(asker uuid.UUID, source Card, spend *ManaSpendContext) []autoTapCandidate {
	return g.autoTapAbilitiesGatedFor(asker, source, spend, nil)
}

// autoTapAbilitiesGatedFor is autoTapAbilitiesFor inside a gather, which
// asks the board's imposed sacrifices once for every source it walks
// (ImposedSacrificeGate). A nil gate asks per ability.
//
// Caller must hold g.mu.
func (g *Game) autoTapAbilitiesGatedFor(asker uuid.UUID, source Card, spend *ManaSpendContext, gate *ImposedSacrificeGate) []autoTapCandidate {
	abilities, origins := ManaAbilitiesWithOrigins(source)
	var out []autoTapCandidate
	for i := range abilities {
		o := origins.At(i)
		// ADR 0155 Decision 7: a lent row of a once-each-turn borrow is
		// never planned. The executor writes no per-row tally, so it is
		// left to the click, which does.
		if o.Borrowed && o.Lent != nil && o.Lent.EachOncePerTurn {
			continue
		}
		if !g.autoTapAbilityAcceptsGatedFor(asker, source, abilities[i], spend, gate) {
			continue
		}
		// ADR 0155 §11: a borrowed row is planned like a granted one.
		out = append(out, autoTapCandidate{ab: abilities[i], ref: o.Ref, granted: o.Granted() || o.Borrowed})
	}
	return out
}

// autoTapAbilityForRef is the executor's (and the preview's) half of
// autoTapAbilitiesFor: the ability the plan booked, by its ref, still
// acceptable to the same picker — or nil. An empty ref is a plan entry
// that booked no particular ability (a hand-built plan, or a source
// whose planner has one ability) and gets the first acceptable one,
// which is what every plan meant before ADR 0093.
//
// `spend` is the context the plan was made under (#3874), so a
// restricted ability the planner booked for this cast is re-found and
// one it could not have booked is not. An empty ref ignores it: "the
// first acceptable ability" keeps the meaning it had before restricted
// output could be planned.
//
// Caller must hold g.mu.
func (g *Game) autoTapAbilityForRef(asker uuid.UUID, source Card, ref string, spend *ManaSpendContext) *ManaAbilityShape {
	if ref == "" && len(layeredBorrows(&source)) == 0 {
		return g.autoTapAbilityFor(asker, source, ManaAbilitiesForCard(source))
	}
	if ref == "" {
		// A borrower: the first candidate the planner would offer, so a
		// row it never plans (a once-each-turn lent row) is not fired.
		if cands := g.autoTapAbilitiesFor(asker, source, nil); len(cands) > 0 {
			ab := cands[0].ab
			return &ab
		}
		return nil
	}
	for _, cand := range g.autoTapAbilitiesFor(asker, source, spend) {
		if cand.ref == ref {
			ab := cand.ab
			return &ab
		}
	}
	return nil
}

// autoTapAbilityAccepts is autoTapAbilityFor's test for ONE ability —
// the demand and the exclusions documented above — for a payment whose
// object is not known, which admits no restricted output.
//
// Caller must hold g.mu.
func (g *Game) autoTapAbilityAccepts(asker uuid.UUID, source Card, a ManaAbilityShape) bool {
	return g.autoTapAbilityAcceptsFor(asker, source, a, nil)
}

// autoTapAbilityAcceptsFor is autoTapAbilityAccepts for the payment
// `spend` describes (#3874): the same test, with a restricted ability
// accepted when that payment is a cast or an activation its restrictions
// admit.
//
// Caller must hold g.mu.
func (g *Game) autoTapAbilityAcceptsFor(asker uuid.UUID, source Card, a ManaAbilityShape, spend *ManaSpendContext) bool {
	return g.autoTapAbilityAcceptsGatedFor(asker, source, a, spend, nil)
}

// autoTapAbilityAcceptsGatedFor is autoTapAbilityAcceptsFor with the
// board's imposed sacrifices read through a gather's gate.
//
// Caller must hold g.mu.
func (g *Game) autoTapAbilityAcceptsGatedFor(asker uuid.UUID, source Card, a ManaAbilityShape, spend *ManaSpendContext, gate *ImposedSacrificeGate) bool {
	if !g.autoTapAcceptsBesidesManaCost(asker, source, a, spend, gate) {
		return false
	}
	// #5382: asked of a tap-only ability too — an activation cost
	// increase (Skyseer's Chariot) can make one owe mana, and then it is
	// the costed planner's source, not a free one. #7005: whether any
	// such increase exists is asked once per gather.
	if g.manaAbilityChargesManaGatedLocked(asker, source, a, gate) {
		// #1191: priced rather than read off the printed string —
		// see the file header's MANA-cost bullet. Anything left to
		// pay after the CR 601.2f pass drops the source from the
		// ORDINARY planner; #2455's costed planner
		// (autoTapCostedLocked) is the one that funds it. An
		// unparseable cost or a modifier error is the same refusal a
		// printed cost would have given the activation path, so it is
		// treated as "still owes something" rather than plannable.
		priced, err := g.ManaAbilityManaCostForEffect(asker, source, a)
		if err != nil || !priced.Empty() {
			return false
		}
	}
	return true
}

// autoTapAcceptsBesidesManaCost is autoTapAbilityAccepts without its
// mana-cost exclusion: the demand and every other exclusion. The
// ordinary picker adds "and owes no mana"; #2455's costed picker
// (autoTapCostedCost) adds "and owes mana the plan can fund", and passes
// no spend context, so a costed source with restricted output is never
// planned.
//
// Caller must hold g.mu.
//
// `gate` answers "does anything impose a sacrifice?" for the pass (nil
// asks the board each time).
func (g *Game) autoTapAcceptsBesidesManaCost(asker uuid.UUID, source Card, a ManaAbilityShape, spend *ManaSpendContext, gate *ImposedSacrificeGate) bool {
	// CR 113.6 (#1228): an ability that functions only from a
	// HAND is not a battlefield permanent's mana ability, even
	// when the card somehow reaches the battlefield — a Simian
	// Spirit Guide cast as a creature is a 2/2 Ape with no
	// abilities, which is the paper card. Its own picker is
	// autoManaExileAbilityFor.
	// S82: a mana ability that waits on an "unless any player pays"
	// offer (Rhystic Cave) is never planned: it is activated only as an
	// instant, never mid-payment (rhystic_mana.go).
	if a.UnlessAnyPlayerPays != "" {
		return false
	}
	if !ManaAbilityFunctionsFromZone(a, ZoneBattlefield) {
		return false
	}
	// #1242: a {T} OR the source itself. A sacrifice-ONLY ability
	// (a Gold token, an Eldrazi Spawn) is a plan entry like any
	// other now — the executor reads ab.TapCost to decide whether
	// to tap it. See the demand in the doc above.
	//
	// #1621: OR nothing at all, bounded by a declared "once each
	// turn" (Vivi Ornitier's {0}) — the last-resort tier.
	if !a.TapCost && !a.SacrificeCost && !autoTapFreeOncePerTurn(a) {
		return false
	}
	// #1215: the sacrifice-OTHER half only. Sacrificing the source
	// itself is plannable — see the bullet above.
	if a.SacrificeOther != nil {
		return false
	}
	// #6205: nor a row the board makes cost a sacrifice (Drought on a
	// filter land): the permanents are the player's choice.
	if folded, _ := g.ImposedSacrificeManaAbilityWith(gate, asker, source, a); folded.SacrificeOther != nil {
		return false
	}
	// ADR 0130 §4 (owner decision 3): an exert is a cost the PLAYER
	// chooses, so the planner never pays one on its own — not as a last
	// resort, not at all. Arena of Glory's "{R}, {T}, Exert this land"
	// and Oasis Ritualist's "{T}, Exert this creature" are paid only
	// when the player activates the row; the same permanents' plain
	// "{T}: Add …" rows stay ordinary candidates. The cast gate, the
	// preview and the enumerator ask this same predicate, so none of
	// them counts an exert row's mana as mana the seat can auto-pay.
	if a.ExertCost {
		return false
	}
	// #1183: "Activate each exhaust ability only once", and this
	// object has. Not a decision the planner is declining — the
	// activation path would refuse it with ErrAbilityExhausted,
	// so planning it would strand whatever the plan had already
	// tapped, which is the failure mode every check around this
	// one exists to prevent.
	if g.ManaAbilityExhausted(asker, source.InstanceID, a) {
		return false
	}
	// #2392: a life cost is plannable — the automatic payment pays it
	// (CR 119.4: only from a life total at least that large; CR 119.8:
	// not at all while the total can't change) — and so is a rider
	// that declares the damage it deals. #4185: and so is one that
	// declares the life it gains (The Great Henge), which spends
	// nothing. #4189: and one that declares what it does to each
	// opponent (Grove of the Burnwillows, Zhur-Taa Druid). An opaque
	// rider stays out: the planner cannot know what it does.
	if a.Rider != nil && !a.riderDeclared() {
		return false
	}
	if a.LifeCost > 0 && !g.CanPayLifeForManaAbilityLocked(g.playerByIDLocked(asker), a.LifeCost) {
		return false
	}
	// ADR 0129 §5: an energy cost is plannable when the player has the
	// energy for this one source (CR 118.3); the plan's total is bounded
	// by spendBudget.
	if EnergyShortfall(g.playerByIDLocked(asker), a.EnergyCost) != nil {
		return false
	}
	// #3874, #7847: restricted output only for a payment it admits — see the
	// RESTRICTED bullet above and autoTapAdmitsRestricted.
	if manaAbilityRestricted(a) && !g.autoTapAdmitsRestricted(asker, source, a, spend) {
		return false
	}
	// #789: a cost that PUTS a counter on the source spends a
	// resource the player never agreed to spend, exactly as a
	// life cost does — Devoted Druid's -1/-1 is permanent and
	// the planner must not decide to take it. A cost that
	// REMOVES counters may be plannable; whether this particular
	// one is depends on the permanent, so it is asked separately
	// by manaCounterCostPlannable.
	if a.AddCounter != nil {
		return false
	}
	// #758: a cost that taps OTHER permanents spends a resource
	// the player was never asked about — auto-tapping Springleaf
	// Drum would tap a creature that was being kept back to
	// block. The same bar the life cost fails, and the planner
	// has no way to weigh it.
	if !a.TapOthers.Empty() {
		return false
	}
	// #1213: a discard cost, on the same ground one zone over —
	// auto-tapping Skirge Familiar would pitch a card the player
	// never offered, and WHICH card is a decision the planner
	// makes none of. A hand-clicked Skirge Familiar is a mana
	// source; an auto-tapped one is not.
	//
	// #1600: "Discard your hand" asks no WHICH, and is refused all
	// the same — on two further grounds. Throwing away a hand to pay
	// for a spell is a resource the player never agreed to spend,
	// even when the hand is empty and the price is nothing. And both
	// printed cards (Lion's Eye Diamond, Diamond Lion) say "Activate
	// only as an instant": the planner runs in the middle of a cast,
	// which is exactly where they may not be activated, and it cannot
	// read that out of their Condition closure. This line is the
	// whole of what keeps them out of a plan.
	if a.DiscardCards != nil {
		return false
	}
	// #1283: the exile-a-card clause, on the discard's ground one
	// verb over — Cadaverous Bloom asks which card leaves the hand.
	if a.ExileCards != nil {
		return false
	}
	// #6125: an X to announce (Wizard's Rockets, Springjack Pasture) —
	// how much to pay is the player's decision.
	if a.DemandsX() {
		return false
	}
	// #6101: "Choose a player. That player adds …" (Spectral
	// Searchlight) — which player is the activator's decision, and the
	// colour is the chosen player's. Never planned, whoever it would
	// choose (owner decision on #6101).
	if a.ChosenPlayerAdds {
		return false
	}
	// #5458 (S82): {Q} (Pili-Pala) untaps its source, which would have to
	// be tapped first: never a source the planner pays with.
	if a.UntapCost {
		return false
	}
	// #6085: "Reveal any number of …" (Rosheen, Roaring Prophet) asks
	// which cards to show, and keeping them hidden is the player's call.
	if a.RevealCards != nil {
		return false
	}
	// #1600: and the exile-a-permanent clause one zone over — Food
	// Chain asks which creature leaves the battlefield, and exiling a
	// creature the player was keeping is a decision the planner makes
	// none of.
	if !a.ExilePermanents.Empty() {
		return false
	}
	// #5397: an either/or cost (forage, Thornvault Forager) asks which
	// way to pay — three cards from the graveyard or a Food — and
	// spending either is a decision the planner makes none of. A
	// hand-clicked forage row is a mana source; an auto-tapped one is
	// never.
	if a.Branched() {
		return false
	}
	return true
}

// manaAbilityRestricted reports whether an ability's mana carries a spend
// restriction: a declared list (Delighted Halfling) or one computed at
// activation (Cavern of Souls' chosen type).
func manaAbilityRestricted(a ManaAbilityShape) bool {
	return len(a.Restrictions) > 0 || a.RestrictionsFunc != nil
}

// autoTapAdmitsRestricted reports whether the auto-tapper may plan a
// mana ability whose output is restricted, for the payment `spend`
// describes (#3874, ADR 0040 amendments 2026-10-16 and 2026-12-24).
// Three demands:
//
//   - the payment names the object it is for (plansRestricted): a CAST
//     (ManaSpendForCast and its siblings), an ACTIVATION whose context
//     names its source (ManaSpendForAbility and its siblings, #7847), or a
//     payment a restriction names by purpose: turn face up, foretell,
//     unlock, cumulative upkeep (#8364). Any other prompt's cost, a combat
//     tax, the planar die and a caller with no context leave restricted
//     output to the click, as S32 left all of it.
//   - the restrictions, resolved for this source exactly as the mint
//     will resolve them (restrictionsFor: Cavern's chosen type is read
//     now), admit the spell or the ability (ManaSpendContext.allows, the
//     one matcher the pool solver spends by). A Cavern with no type named admits nothing,
//     because its "subtype:" tag names no type.
//   - no symbol-level tag (ManaRestrictNoGeneric, Jegantha). Whether that
//     mana pays is a question about which SYMBOL it pays, which
//     `allows` cannot answer and the planner's slot arithmetic does not
//     ask: it would book the mana for a generic pip the payment then
//     refuses it for.
//
// The candidate set therefore depends on what is paid for, and the
// payability bound is kept by every payer asking with the same context:
// the cast gate (applyAutoTapLocked) and the two activation payers
// (payAbilityManaCostLocked, ActivateManaAbility), the legal-move
// enumerator (canPayExcluding, canAutoTap) and the preview all pass the
// payment's own context to autoTapTopUpLocked, and the executor re-finds
// the ability under the context the plan was made in
// (materializePlanInLocked).
//
// Caller must hold g.mu.
func (g *Game) autoTapAdmitsRestricted(asker uuid.UUID, source Card, a ManaAbilityShape, spend *ManaSpendContext) bool {
	if spend == nil || !spend.plansRestricted() {
		return false
	}
	return spend.admitsPlanned(restrictionsFor(g, &a, asker, source.InstanceID))
}

// plansRestricted reports whether the auto-tapper may consider restricted
// mana for this payment at all: a cast, an activated ability (a mana
// ability's own mana cost included) whose source the context names, or
// one of the payments a restriction names by its purpose (#8364): turning
// a permanent face up, foretelling, unlocking a door and paying a
// cumulative upkeep. Each of those contexts says exactly what the mana is
// spent on, so `allows` can answer for it as it does for a cast; the
// object-property tags (colorless, monocolored) still refuse them
// (hasPaidForObject).
func (ctx ManaSpendContext) plansRestricted() bool {
	switch ctx.Purpose {
	case SpendPurposeCast:
		return true
	case SpendPurposeActivate:
		return ctx.Object != uuid.Nil
	case SpendPurposeTurnFaceUp, SpendPurposeForetell, SpendPurposeUnlock, SpendPurposeCumulativeUpkeep:
		return true
	}
	return false
}

// admitsPlanned reports whether mana carrying `rs` may be planned for
// this payment: `allows`, less the symbol-level tag it cannot answer.
func (ctx ManaSpendContext) admitsPlanned(rs []string) bool {
	return !slices.Contains(rs, ManaRestrictNoGeneric) && ctx.allows(rs)
}

// autoTapFreeOncePerTurn reports whether a battlefield mana ability
// costs its source NOTHING and is bounded by a declared "Activate only
// once each turn" (#1621, owner decision 2026-09-30) — Vivi Ornitier's
// "{0}: Add X mana …". The one costless shape the planner takes, and
// only as its last-resort tier (tapSource.FreeOncePerTurn).
//
// Three demands, each the auto-tapper's standing contract applied to a
// cost with nothing in it:
//
//   - BOUNDED. OncePerTurn is the bound, and it is a declaration the
//     planner can read — a Condition is an opaque closure, and a
//     costless ability with nothing bounding it would be a source the
//     planner books on every cast. The bit's enforcement travels with
//     it (effects.manaShapes folds the gate into Condition), so the
//     planner's gather and the executor, which both ask Condition,
//     refuse a second use this turn the way the click path does.
//
//   - NO OTHER COST. Every component, not only the ones the picker's
//     exclusions refuse: a counter removal (Ramos's five +1/+1
//     counters) is plannable on a {T} source by manaCounterCostPlannable,
//     but a costless-tier ability that shrank its source would be a
//     non-mana cost the player never agreed to pay. A mana cost, a
//     life cost, a rider or a pre-rider, a discard, an exile, a
//     tap-others or a sacrifice-others are each refused below too.
//
//   - PREDICTABLE OUTPUT. The output is read by the same
//     manaPlannableSlotsLocked every source goes through — Vivi's
//     power-scaled ProducedFunc evaluated as the plan is made, so a
//     power-0 Vivi prices at nothing and is not a source. The one
//     output the planner cannot price is one computed from the
//     PAYMENT (ProducedForPaid), and with nothing paid that is not a
//     prediction, so it is refused.
//
// Pipe slots are fine: the executor answers each greedily against the
// cost (pickColorForSlot), as it does for a Birds of Paradise.
//
// A pure function of the shape, so the planner, the executor (through
// autoTapAbilityForRef) and the preview's description read one answer.
func autoTapFreeOncePerTurn(a ManaAbilityShape) bool {
	if !a.OncePerTurn || a.TapCost || a.SacrificeCost {
		return false
	}
	if a.SacrificeOther != nil || !a.TapOthers.Empty() || a.LifeCost > 0 || a.EnergyCost > 0 || a.ExertCost || a.ManaCost != "" {
		return false
	}
	if a.RemoveCounters != nil || a.AddCounter != nil || a.DiscardCards != nil || a.ExileCards != nil || a.RevealCards != nil || a.ExileSelf || a.ReturnSelf {
		return false
	}
	if !a.ExilePermanents.Empty() || a.Branched() {
		return false
	}
	if a.Rider != nil || a.PreRider != nil || a.ProducedForPaid != nil || a.SourceBecomesProducedColor || a.Random != nil {
		return false
	}
	return true
}

// riderDeclared reports whether the ability's Rider says what it does in
// data the planner can read: the damage or life it gives its controller,
// or what it gives each opponent. A Rider that declares none of them is
// an opaque closure and keeps its source out of every plan. Written once
// so the picker and the tier bit below cannot disagree about which
// riders are declared.
func (a ManaAbilityShape) riderDeclared() bool {
	return a.RiderSelfDamage > 0 || a.RiderSelfLifeGain > 0 || a.RiderOpponentLifeGain > 0 ||
		a.RiderSacrificeWhenOutOf != ""
}

// touchesOpponents reports whether activating the ability acts on the
// controller's opponents: a declared rider (Grove of the Burnwillows) or
// a declared damage trigger that goes on the stack (Zhur-Taa Druid,
// #4928), or a declared trigger that gives an opponent something else
// (Forbidden Orchard's Spirit, #8432). Such a source is planned, but in the last tier before
// life-spending ones (tapSource.Table).
func (a ManaAbilityShape) touchesOpponents() bool {
	return a.RiderOpponentLifeGain > 0 || a.TriggerOpponentDamage > 0 || a.TriggerActsOnOpponent
}

// autoManaExileAbilityFor is autoTapAbilityFor for a source that is
// NOT ON THE BATTLEFIELD (#1228): the one mana ability the planner is
// willing to fire on a card sitting in `zone`, or nil when none
// qualifies.
//
// Shared by the planner (gatherManaZoneSources) and the executor
// (materializePlanLocked) for exactly the reason its battlefield twin
// is: two copies of "which ability index is this card going to be
// spent for" drift, and when the planner's copy is the laxer one the
// executor strands whatever it had already tapped.
//
// A separate function rather than a zone parameter on the twin,
// because the two pickers exclude for different reasons. The
// battlefield picker's eight exclusions are all about a payment the
// planner may not decide or may not afford; this one's demands are
// about what a card in a hand even IS:
//
//   - the ability has to function from this zone (CR 113.6);
//
//   - it has to pay by EXILING ITSELF, and that has to be the whole
//     cost. A card in hand has nothing to tap and nothing to
//     sacrifice, and effects.Register refuses those components at
//     boot — but a mana ability off the battlefield with NO cost at
//     all would be a source the planner could spend infinitely, so
//     the demand is stated here rather than inferred from the boot
//     check two packages away;
//
//   - every other cost component is excluded for the SAME reasons the
//     battlefield picker excludes it: a mana or life cost, a rider, a
//     discard, restricted output and a spent exhaust ability are each
//     a decision the planner may not make or a rule it must not
//     break, and none of them becomes safe because the source is in a
//     hand.
//
// The cost this leaves is exactly "Exile this card from your hand:
// Add {R}" — the Spirit Guides, and nothing else the catalog can
// express.
//
// Caller must hold g.mu.
func (g *Game) autoManaExileAbilityFor(asker uuid.UUID, source Card, abilities []ManaAbilityShape, zone ZoneKind) *ManaAbilityShape {
	if zone == ZoneBattlefield {
		return nil
	}
	for i := range abilities {
		a := abilities[i]
		if !g.autoManaExileAccepts(asker, source, a, zone) {
			continue
		}
		// #5382: a taxed exile-only ability owes mana too. An ability
		// that owes mana is the costed pass's (autoManaExileCostedFor,
		// #5896), never this one's.
		if g.ManaAbilityChargesManaForEffect(asker, source, a) {
			priced, err := g.ManaAbilityManaCostForEffect(asker, source, a)
			if err != nil || !priced.Empty() {
				continue
			}
		}
		return &a
	}
	return nil
}

// autoManaExileAccepts is every demand autoManaExileAbilityFor makes
// of one ability except the mana it owes: split out (#5896) so the
// costed off-battlefield picker asks the same questions.
//
// Caller must hold g.mu.
func (g *Game) autoManaExileAccepts(asker uuid.UUID, source Card, a ManaAbilityShape, zone ZoneKind) bool {
	if !ManaAbilityFunctionsFromZone(a, zone) {
		return false
	}
	// The payment, and the whole of it. TapCost and
	// SacrificeCost are unpayable here (effects.Register refuses
	// them at boot) and a costless mana source would be an
	// infinite one, so the picker demands the exile rather than
	// merely tolerating it.
	if !a.ExileSelf || a.TapCost || a.SacrificeCost || a.SacrificeOther != nil {
		return false
	}
	if g.ManaAbilityExhausted(asker, source.InstanceID, a) {
		return false
	}
	if a.LifeCost > 0 || a.EnergyCost > 0 || a.ExertCost || a.Rider != nil {
		return false
	}
	if len(a.Restrictions) > 0 || a.RestrictionsFunc != nil {
		return false
	}
	if a.AddCounter != nil || a.RemoveCounters != nil {
		return false
	}
	if !a.TapOthers.Empty() || a.DiscardCards != nil || a.ExileCards != nil || a.RevealCards != nil || !a.ExilePermanents.Empty() || a.Branched() {
		return false
	}
	return true
}

// manaCounterCostPlannable reports whether the auto-tapper may plan
// this source for this ability given its RemoveCounters component
// (#789). The one copy of the rule the planner (gatherTapSources)
// and the executor (materializePlanLocked) share, for the same
// reason autoTapAbilityFor and manaTapBlockedBySicknessLocked are shared:
// two copies drift, and when the planner's is the laxer one the
// executor strands whatever the plan had already tapped.
//
// Three conditions, and all three are the auto-tapper's standing
// contract — "no further player decisions, no hidden costs" —
// applied to counters:
//
//   - The counters must come off the SOURCE. "Remove a counter from
//     a creature you control" and "from among artifacts you control"
//     both ask which permanent pays, and the planner answers no
//     questions.
//   - The kind and the count must be PRINTED. An any-kind cost asks
//     which kind; a variable cost ("Remove X storage counters", "any
//     number") asks how many, and the answer changes how much mana
//     arrives — the player decides that, not the planner.
//   - The permanent must hold enough RIGHT NOW. This is the "never
//     plan a Vivid land with no charge counters" rule, and it is
//     re-asked by the executor because a plan can arrive stale.
//
// Vivid Creek and Vivid Grove pass all three, which is the point:
// the commonest counter-cost mana ability in the game auto-taps like
// any other land until its second charge counter is gone, and then
// quietly stops being a five-colour source — exactly as it stops
// being one in paper.
func manaCounterCostPlannable(c *Card, ab *ManaAbilityShape) bool {
	if ab == nil || c == nil {
		return false
	}
	if ab.AddCounter != nil {
		return false
	}
	rc := ab.RemoveCounters
	if rc == nil {
		return true
	}
	if rc.From != nil || rc.Among || rc.Variable || rc.Counter == "" || rc.N < 1 {
		return false
	}
	return c.Counters[rc.Counter] >= rc.N
}

// manaTapBlockedBySicknessLocked reports whether CR 302.6 forbids tapping
// this permanent for the given mana ability right now. The one copy
// of the rule the auto-tapper's two halves share — the planner
// (gatherTapSources) and the executor (materializePlanLocked) — for
// the same reason autoTapAbilityFor is shared: two copies of a
// legality rule drift, and when the planner's copy is the laxer one
// the executor strands whatever the plan had already tapped.
//
// Only a {T} cost is gated: an ability with no tap symbol (a
// sacrifice or mana cost) is unaffected by summoning sickness, and
// CR 302.6 is about CREATURES — a Sol Ring, a Treasure and a
// fetchland all tap the turn they arrive. Haste is the read-time
// bypass, handled inside HasSummoningSickness, and an "as though those
// creatures had haste" static of the payer's (#3928) is the other,
// handled by ActivationSummoningSickLocked, the gate ActivateManaAbility
// asks.
//
// Layers must be fresh: both creature-hood and haste are effective
// characteristics. The planner enters through ReadSnapshot and the
// executor's callers already owe the same freshness for
// ManaAbilitiesForCard. Caller must hold g.mu.
func (g *Game) manaTapBlockedBySicknessLocked(c *Card, ab *ManaAbilityShape, payer uuid.UUID) bool {
	if c == nil || ab == nil || !ab.TapCost {
		return false
	}
	return g.ActivationSummoningSickLocked(c, payer)
}

// manaSourceTappedOut reports whether a permanent cannot pay the {T}
// the picked ability owes because it is already tapped (#1242). The
// one copy of the rule the planner (gatherTapSources) and the executor
// (materializePlanLocked) share, for the reason manaTapBlockedBySicknessLocked
// is shared.
//
// Only a {T} cost is gated, which is the point: until #1242 the planner
// skipped every tapped permanent before it had picked an ability at
// all, so a Gold or an Eldrazi Spawn that something else had tapped was
// not a mana source, although sacrificing it asks nothing about its
// tapped state (CR 701.21a). ActivateManaAbility has always asked the
// question this way round: `if ab.TapCost { if card.Tapped { … } }`.
//
// S11-06: a permanent that can't become tapped (Ood Sphere) is tapped out
// for a {T} mana ability too: the cost can't be paid (CR 118.3).
func (g *Game) manaSourceTappedOut(c *Card, ab *ManaAbilityShape) bool {
	if c == nil || ab == nil {
		return true
	}
	return ab.TapCost && (c.Tapped || g.CantBecomeTappedLocked(c))
}

// restrictivenessScore lower = more restrictive (better picked
// first). For multi-slot sources, the score is the sum of per-slot
// option counts — Sol Ring [{C},{C}] = 2, Forest [{G}] = 1,
// Birds [{W,U,B,R,G}] = 5, Arcane Signet (Bant) [{W,U,G}] = 3.
//
// Over the source's OWN slots: its trigger slots are left out (ADR 0074
// amendment, #4716), and sortTapSources breaks a tie toward the source
// triggers add more to.
func restrictivenessScore(s tapSource) int {
	n := 0
	for _, slot := range s.Slots[:s.ownSlots()] {
		n += len(slot.Options)
	}
	return n
}

// solveColored places each colored requirement onto a source slot
// via depth-first backtracking. Returns true on a complete
// assignment, false on dead-end. The shared budget counter halts
// pathological searches.
//
// A widened requirement (AnyMana — a spend grant's, #1589 / #1600) is
// placed on a slot of a colour it PRINTS when one is free, and
// otherwise counted in `deferred` for recruitGeneric to pay out of
// whatever is left. Any slot pays generic, so that is the same answer
// to "payable?" as placing it on any slot, and it is the answer the
// pool solver gives (ManaPool.attemptSpend): the two must agree on
// which widened slots end up paid as generic, or the plan would make
// mana the payment then spends differently.
//
// `booked` records the colour each consumed slot was booked for (the
// first colour it makes that the requirement prints), "" when the slot
// is free. Only a trigger slot's is read afterwards (stampTriggerColors).
func solveColored(
	sources []tapSource,
	used []bool,
	consumed [][]bool,
	booked [][]string,
	plan *tapPlan,
	reqs []ColorRequirement,
	reqIdx int,
	budget *int,
	deferred *int,
	pain *spendBudget,
	cheapWidened bool,
) bool {
	if *budget <= 0 {
		return false
	}
	*budget--
	if reqIdx >= len(reqs) {
		return true
	}
	req := reqs[reqIdx]
	for i := range sources {
		// Try each source — used or not. A used source can still
		// satisfy a requirement from one of its remaining slots.
		//
		// #779: a colour candidate of a permanent already in the plan
		// under a DIFFERENT colour is not available — the permanent
		// taps once and makes one pick.
		if !used[i] && plan.hasCard(sources[i].CardID) {
			continue
		}
		// #2392: a source whose life cost or rider the plan's
		// remaining pain budget cannot cover is not one.
		wasUsed := used[i]
		if !wasUsed && !pain.covers(sources[i]) {
			continue
		}
		// #6993: on the cheap-first pass a dear candidate does not pay a
		// widened symbol's printed colour; any cheap mana pays it.
		if cheapWidened && req.AnyMana && dearSource(sources[i]) {
			continue
		}
		// #2461: every free slot of this source that can pay the
		// requirement is a branch, not only the first one. A {W/U}
		// slot beside a {U} slot must be able to leave the {U} for a
		// later {U} pip. Slots identical to one already tried are
		// skipped, so Sol Ring's two {C} cost one branch, not two.
		for _, slotIdx := range matchingFreeSlots(sources[i], consumed[i], req) {
			// Tentatively pick. Mark used (idempotent for
			// already-used sources), book the slot, append to plan
			// only on the source's first use.
			if !wasUsed {
				used[i] = true
				pain.spend(sources[i])
				*plan = append(*plan, sources[i].plannedEntry())
			}
			consumed[i][slotIdx] = true
			booked[i][slotIdx] = slotColorFor(sources[i].Slots[slotIdx], req)
			if solveColored(sources, used, consumed, booked, plan, reqs, reqIdx+1, budget, deferred, pain, cheapWidened) {
				return true
			}
			consumed[i][slotIdx] = false
			booked[i][slotIdx] = ""
			if !wasUsed {
				used[i] = false
				pain.refund(sources[i])
				*plan = (*plan)[:len(*plan)-1]
			}
			if *budget <= 0 {
				return false
			}
		}
	}
	// #1600: no slot of a printed colour is left for a widened
	// requirement, so it is paid as generic — the last branch tried,
	// after every placement on a matching slot.
	if req.AnyMana {
		*deferred++
		if solveColored(sources, used, consumed, booked, plan, reqs, reqIdx+1, budget, deferred, pain, cheapWidened) {
			return true
		}
		*deferred--
	}
	// #4177, CR 107.4e: a two-mana hybrid no colour slot can pay is two
	// generic — the pool solver's foldUnpaidTwobrid.
	if req.isTwobrid() && !req.AnyMana {
		*deferred += req.NumericAlt
		if solveColored(sources, used, consumed, booked, plan, reqs, reqIdx+1, budget, deferred, pain, cheapWidened) {
			return true
		}
		*deferred -= req.NumericAlt
	}
	return false
}

// matchingFreeSlots returns the indices of the slots of `s` that no
// requirement has booked yet (consumed[k] false) and that can make
// mana the requirement PRINTS (slotPays: a colour in its Options, or
// for an {S} any mana of a snow source, #5986), in slot order, with a
// slot whose Options and snow bit repeat an earlier listed slot's left
// out: two identical free slots are the same choice.
//
// A widened requirement (AnyMana, #1589 / #1600) is asked the same
// question: what it admits beyond its printed colours is paid as
// generic (solveColored's deferral), never by booking a slot here.
//
// #2461: this replaced pickMatchingSlot, which took a COUNT of
// consumed slots and searched from it. That was right for uniform
// sources (Sol Ring, Ancient Tomb) and wrong for every source whose
// slots differ — a bounce land's {G}{U}, an Izzet Boilerworks's
// {U}{R}, a Signet's two colours when a reduction makes it free —
// where it booked one slot twice or skipped a free one.
func matchingFreeSlots(s tapSource, consumed []bool, req ColorRequirement) []int {
	var out []int
	for k, slot := range s.Slots {
		if consumed[k] || !slotPays(slot, s.slotKinds(k), req) {
			continue
		}
		dup := false
		for _, prev := range out {
			if sameOptions(s.Slots[prev].Options, slot.Options) && s.slotKinds(prev) == s.slotKinds(k) {
				dup = true
				break
			}
		}
		if !dup {
			out = append(out, k)
		}
	}
	return out
}

// slotPays reports whether one produced slot can make mana the
// requirement prints (ColorRequirement.PaidBy): a colour in its
// Options, or for an {S} any mana at all when the slot's mana comes
// from a snow source (`snow`, CR 107.4h, #5986).
func slotPays(slot ProducedManaEntry, kinds ManaSourceKinds, req ColorRequirement) bool {
	for _, opt := range slot.Options {
		if req.PaidBy(opt, kinds) {
			return true
		}
	}
	return false
}

// slotKinds is the source kinds that pay an {S} or an {L} (CR 107.4h,
// S82 #6479) that slot k of the candidate's mana carries: its own slots'
// when the source is snow or legendary, and none for a trigger slot (see
// tapSource.Snow).
func (s tapSource) slotKinds(k int) ManaSourceKinds {
	if k >= s.ownSlots() {
		return 0
	}
	var out ManaSourceKinds
	if s.Snow {
		out |= ManaSourceSnow
	}
	if s.Legendary {
		out |= ManaSourceLegendary
	}
	if s.Rainbow {
		out |= ManaSourceRainbow
	}
	return out
}

// sameOptions reports whether two slots offer the same colours in the
// same order.
func sameOptions(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// freeSlotCount is how many of a source's slots no coloured
// requirement has booked: what it has left for generic.
func freeSlotCount(consumed []bool) int {
	n := 0
	for _, c := range consumed {
		if !c {
			n++
		}
	}
	return n
}

// recruitGeneric tallies spare slots across already-used sources
// and recruits additional unused sources until total spare meets
// `need`. Generic-friendly preference: colorless-producing slots
// first (preserves colored mana for the next cast), then
// any-color slots, then plain colored. Returns true on success,
// false when even the full source pool can't cover the need.
func recruitGeneric(
	sources []tapSource,
	used []bool,
	consumed [][]bool,
	plan *tapPlan,
	need int,
	pain *spendBudget,
	anySibling bool,
	spread *colorSpread,
	needs []handNeed,
) bool {
	if need <= 0 {
		return true
	}
	// Spare slots from already-used sources first — they're
	// already paid for.
	spare := 0
	for i := range sources {
		if !used[i] {
			continue
		}
		spare += freeSlotCount(consumed[i])
	}
	if spare >= need {
		return true
	}
	deficit := need - spare
	// Recruit additional sources, preferring colorless producers.
	// #7126: with the hand read, the order is re-stamped before each pick
	// (below) from keys sorted once per call.
	var candidateOrder []int
	var order *genericRecruitOrder
	// tap63 (#8560): which candidates are the only source of a colour
	// the plan leaves, read before the order is made and again before
	// each pick below.
	stampLoneColours(sources, used, *plan)
	// The order without the hand read is made before each pick below.
	if needs != nil && recruitSortOnce {
		order = newGenericRecruitOrder(sources)
	}
	var swappedIn []int // the picks #3604's fit swapped in (dropCoveredRecruits)
	eligible := func(i int) bool {
		// #779: same exclusion the coloured pass makes — a colour
		// candidate whose permanent is already tapped by this plan is
		// not a second source. #2392: and the plan's pain budget.
		return !used[i] && !plan.hasCard(sources[i].CardID) && pain.covers(sources[i])
	}
	for deficit > 0 {
		// tap63 (#8560): a pick can leave another source the only one of
		// its colour (two Mountains beside a Swamp and two Forests for
		// {2}: after one Mountain, the other is the last {R}).
		if len(*plan) > 0 {
			stampLoneColours(sources, used, *plan)
		}
		// #6704: what the hand still needs, against what is left untapped
		// after the sources this plan already spends.
		if order != nil {
			order.stamp(sources, used, *plan, needs, deficit)
			candidateOrder = order.order(sources, used)
		} else {
			if needs != nil {
				stampScarceDemand(sources, used, *plan, needs, deficit)
			}
			candidateOrder = orderUnusedByGenericPreference(sources, used)
		}
		pick := -1
		for _, i := range candidateOrder {
			if eligible(i) {
				pick = i
				break
			}
		}
		if pick < 0 {
			return false
		}
		// #3604: a source whose output the cost uses in full beats one
		// that would overshoot, among sources the order cannot tell
		// apart except by size and colour count (sameGenericGroup). Sol
		// Ring for a lone {1} floats a {C} nobody asked for; the Island
		// beside it pays exactly. The first candidate that fits replaces
		// the first candidate overall, so with no overshoot the pick is
		// the one the order already named.
		fitted := false
		if len(sources[pick].Slots) > deficit {
			for _, i := range candidateOrder {
				if i == pick || !eligible(i) || len(sources[i].Slots) > deficit {
					continue
				}
				if sameGenericGroup(sources[pick], sources[i]) {
					pick, fitted = i, true
					break
				}
			}
			if !fitted {
				pick = exactHeldRider(sources, candidateOrder, eligible, pick, deficit)
			}
		}
		// #3853: a converge / sunburst spell would rather the next source
		// added a colour the plan does not make yet. Only among sources
		// the order cannot tell apart (sameGenericGroup), so it can never
		// reach for a tier the order kept back; and the overshoot fit
		// above has already had its say, so this only swaps a pick for
		// one that fits as well.
		pick = spread.refine(sources, candidateOrder, eligible, pick, deficit)
		pick = fullerSibling(sources, candidateOrder, eligible, pick, deficit, anySibling)
		pain.spend(sources[pick])
		used[pick] = true
		entry := sources[pick].plannedEntry()
		entry.Prefer = spread.colorFor(sources[pick])
		*plan = append(*plan, entry)
		if fitted {
			swappedIn = append(swappedIn, pick)
		}
		deficit -= len(sources[pick].Slots)
	}
	dropCoveredRecruits(sources, used, plan, swappedIn, -deficit, pain)
	return true
}

// dropCoveredRecruits leaves out again a source #3604's overshoot fit
// swapped in when a later recruit covers its mana (tap19, #7361). The fit
// swaps a pick that overshoots for one that fits, so for {3} it took
// Model of Unity's one in Scorched Ruins' four's place, and then took
// Scorched Ruins anyway for the two still owed: Model of Unity's mana
// floated beside the Ruins' spare. `fitted` holds only the picks the fit
// changed, in pick order; a pick the order named itself stays, so the
// plan is the one the order (and the held-card climbs after it) chose.
// `over` is how much the recruit made beyond the need. The latest fitted
// pick goes first, and only while what is left still covers the need.
//
// A source the spell reads (Wanted, ReadsColor), one whose rider fires
// (RiderRank < 0) or one the converge spread booked a colour on stays.
// Ordering only: the plan taps a subset of what it tapped before and
// pays the same cost.
func dropCoveredRecruits(sources []tapSource, used []bool, plan *tapPlan, fitted []int, over int, pain *spendBudget) {
	for r := len(fitted) - 1; r >= 0 && over > 0; r-- {
		i := fitted[r]
		s := sources[i]
		n := len(s.Slots)
		if n > over || s.Wanted || s.ReadsColor || s.RiderRank < 0 {
			continue
		}
		at := -1
		for p := range *plan {
			if (*plan)[p].CardID == s.CardID && (*plan)[p].Ref == s.Ref {
				at = p
				break
			}
		}
		if at < 0 || (*plan)[at].Prefer != "" {
			continue
		}
		*plan = append((*plan)[:at], (*plan)[at+1:]...)
		used[i] = false
		pain.refund(s)
		over -= n
	}
}

// swapBookedForFullerSiblings moves the coloured pass's bookings off a
// permanent's candidate and onto a sibling of the same permanent, in the
// same generic group, that makes every booked colour in more slots
// (#6833). A permanent taps once, so once the coloured pass has booked
// one candidate the generic recruit cannot reach its others (#779):
// Fanatic of Rhonas booked as {G} for a {G} strands the {G}{G}{G}{G}
// that would have paid the {1} beside it, and a land's lone {R/G}
// strands the [R,R] that trigger mana pins (ADR 0074 amendment, item 4).
// The swapped-in sibling's extra slots are free for the recruit.
//
// A booking of one of the candidate's own slots moves only to an own
// slot of the sibling, so an {S} or {L} paid by the source's kinds
// (slotKinds) is never moved onto trigger mana. `plan` is rewritten in
// place. Reports whether anything moved: the caller recruits again only
// then.
func swapBookedForFullerSiblings(sources []tapSource, used []bool, consumed [][]bool, booked [][]string, plan tapPlan, pain *spendBudget) bool {
	moved := false
	for i := range sources {
		if !used[i] {
			continue
		}
		best, bestSlots, bestMap := -1, len(sources[i].Slots), []int(nil)
		for j := range sources {
			if j == i || used[j] || sources[j].CardID != sources[i].CardID || len(sources[j].Slots) <= bestSlots ||
				!sameSiblingGroup(sources[i], sources[j]) {
				continue
			}
			if m, ok := mapBookings(sources[i], consumed[i], booked[i], sources[j]); ok {
				best, bestSlots, bestMap = j, len(sources[j].Slots), m
			}
		}
		if best < 0 {
			continue
		}
		pain.refund(sources[i])
		if !pain.covers(sources[best]) {
			pain.spend(sources[i])
			continue
		}
		pain.spend(sources[best])
		for k, to := range bestMap {
			if to < 0 {
				continue
			}
			consumed[best][to], booked[best][to] = true, booked[i][k]
			consumed[i][k], booked[i][k] = false, ""
		}
		used[i], used[best] = false, true
		for p := range plan {
			if plan[p].CardID == sources[i].CardID && plan[p].Ref == sources[i].Ref {
				plan[p] = sources[best].plannedEntry()
				break
			}
		}
		moved = true
	}
	return moved
}

// sameSiblingGroup is sameGenericGroup for two candidates of one
// permanent, without the hand's colour demand (tapaudit8, #7037). The
// recruit re-stamps HandDemand on the candidates the plan has not spent
// (stampScarceDemand), so a booked candidate keeps the gather's stamp
// while its siblings carry the recruit's, and the two disagree about the
// one permanent: a land enchanted with Weirding Wood booked for its own
// {G} beside a green card in hand could not move onto its {G}{G}, and
// {1}{G} it pays alone read as unpayable. Tapping either candidate spends
// the same permanent and every colour it makes (#6777), so the demand is
// the same for both.
func sameSiblingGroup(a, b tapSource) bool {
	b.HandDemand = a.HandDemand
	return sameGenericGroup(a, b)
}

// mapBookings places each booked slot of `from` on a distinct slot of
// `to` that makes the colour it was booked for: out[k] is the slot of
// `to` for slot k of `from`, -1 for a slot nothing booked. An own slot
// goes to an own slot (see swapBookedForFullerSiblings). Small
// backtracking: a candidate has a handful of slots.
func mapBookings(from tapSource, consumed []bool, booked []string, to tapSource) ([]int, bool) {
	out := make([]int, len(from.Slots))
	taken := make([]bool, len(to.Slots))
	var place func(k int) bool
	place = func(k int) bool {
		if k == len(from.Slots) {
			return true
		}
		out[k] = -1
		if !consumed[k] {
			return place(k + 1)
		}
		c := booked[k]
		if c == "" {
			return false
		}
		own := k < from.ownSlots()
		for t := range to.Slots {
			if taken[t] || (own && t >= to.ownSlots()) || !slices.Contains(to.Slots[t].Options, c) {
				continue
			}
			taken[t], out[k] = true, t
			if place(k + 1) {
				return true
			}
			taken[t], out[k] = false, -1
		}
		return false
	}
	return out, place(0)
}

// fullerSibling is the candidate of the picked permanent that pays the
// most of the `deficit` (#6778). A permanent taps once, so its other
// candidates are out of the plan once one is in it, and a smaller one
// strands the rest: under Urborg a Simic Growth Chamber is both {G}{U}
// and {B}, and recruiting its {B} for a {2} left a Forest's single mana
// short, so a {2}{G} it could pay was refused. The overshoot fit above
// made the same mistake with Fanatic of Rhonas's {G} beside its
// {G}{G}{G}{G}. Only a sibling in the same group (sameGenericGroup) is
// taken, so it never reaches for a dearer ability of the permanent, and a
// sibling that pays no more of the deficit leaves the pick alone.
// `anySibling` is the recruit's second pass, asked only when the first
// found no plan: any eligible sibling, so a dearer one too (eligible
// still holds it to the pain budget).
func fullerSibling(sources []tapSource, order []int, eligible func(int) bool, pick, deficit int, anySibling bool) int {
	best, cover := pick, min(len(sources[pick].Slots), deficit)
	for _, i := range order {
		if i == best || sources[i].CardID != sources[pick].CardID || !eligible(i) || (!anySibling && !sameGenericGroup(sources[pick], sources[i])) {
			continue
		}
		if c := min(len(sources[i].Slots), deficit); c > cover {
			best, cover = i, c
		}
	}
	return best
}

// sameGenericGroup reports whether two candidates differ in nothing the
// generic recruit ranks above the colour-count tier and the slot count:
// the wish, the last-resort tiers, the cost tiers, frozen, and the
// colours the hand still wants (#3604). Inside one group the recruit may
// swap a source for a better-fitting one; across groups the order stands,
// so no fit preference can reach for a Treasure to save a Sol Ring's
// spare mana.
func sameGenericGroup(a, b tapSource) bool {
	return a.Wanted == b.Wanted &&
		a.FreeOncePerTurn == b.FreeOncePerTurn &&
		a.LeavesHand == b.LeavesHand &&
		a.lastResort() == b.lastResort() &&
		a.SacrificesCreature == b.SacrificesCreature &&
		a.SacrificesLand == b.SacrificesLand &&
		a.costTier() == b.costTier() &&
		a.Energy == b.Energy &&
		a.Pain == b.Pain &&
		a.Frozen == b.Frozen &&
		a.RiderRank == b.RiderRank &&
		a.ReadsColor == b.ReadsColor &&
		a.HandDemand == b.HandDemand &&
		a.Keep == b.Keep &&
		a.SpendsCounter == b.SpendsCounter &&
		a.Doomed == b.Doomed
}

// exactHeldRider is #7366 (the owner's decision of 2026-12-23): one more
// mana left beats a spend rider kept for a later spell. Where `pick`
// would float a mana and nothing in its group fits, the first source
// that pays the deficit exactly and differs from `pick` only in being
// held back for its rider (RiderRank > 0: Path of Ancestry's scry, on a
// spell that shares no type with the commander) pays instead. A pick
// whose own rider fires (RiderRank < 0) stays.
func exactHeldRider(sources []tapSource, order []int, eligible func(int) bool, pick, deficit int) int {
	if sources[pick].RiderRank != 0 {
		return pick
	}
	for _, i := range order {
		if i == pick || !eligible(i) || len(sources[i].Slots) != deficit || sources[i].RiderRank <= 0 {
			continue
		}
		s := sources[i]
		s.RiderRank = 0
		if sameGenericGroup(sources[pick], s) {
			return i
		}
	}
	return pick
}

// handNeed is one card in the controller's hand or command zone, as the
// generic recruit's colour hold reads it (#3604, #6704, #6777): how many
// symbols of each colour (WUBRG) its cost now has (#7677), a hybrid symbol
// counting for each colour it prints, and the mana the board's untapped
// sources must still make for it to be cast this turn: the whole of that
// cost (X as zero), less a land the controller can still play from hand
// this turn.
type handNeed struct {
	card uuid.UUID
	pips [5]int
	mv   int
	// sigLocked marks a signature spell its caster can't cast now: no
	// Oathbreaker of theirs that unlocks it is on the battlefield (tap72,
	// #8677). sigOathbreaker is the one that would (uuid.Nil: any of
	// theirs). The wish drops it unless the payment is for that
	// Oathbreaker (withoutShutSignatures).
	sigLocked      bool
	sigOathbreaker uuid.UUID
}

// handNeedsFor is the cards whose colours the generic recruit may hold
// sources back for: every card in the controller's hand or command zone
// with a printed mana cost, whose cost now asks for a colour (#7677,
// heldCostLocked). Nil when no card asks for one.
// A card that can't be cast before the player's permanents untap wants
// nothing of this payment (#7678, heldCastableLocked).
//
// The spell being cast is still in the hand when the planner runs, and
// the wish leaves it out (withoutPaid, #6704). Counted, its own colours always looked needed, so its generic
// was paid by whatever did not make them: a Strip Mine or an Elf ahead of
// the Swamp beside it, for a black spell that was already being paid
// for. The coloured pass has already booked its coloured sources.
func handNeedsFor(g *Game, controller uuid.UUID) []handNeed {
	p := g.playerByIDLocked(controller)
	if p == nil {
		return nil
	}
	// #6777: a land still to be played this turn is one more source.
	slack := 0
	// tap67 (#8599): a teammate's land drop too (CR 805.4c).
	if g.IsActiveTeamPlayerLocked(controller) && p.Hand != nil {
		lands := 0
		for _, c := range p.Hand.Cards {
			if c.IsLand() {
				lands++
			}
		}
		slack = min(lands, g.LandDropsRemainingLocked(controller))
	}
	var out []handNeed
	count := func(z *Zone) {
		if z == nil {
			return
		}
		for _, c := range z.Cards {
			if c.ManaCost == "" {
				continue
			}
			if !g.heldCastableLocked(controller, &c, z.Kind) {
				continue // #7678: held for a later turn
			}
			parsed, ok := g.heldCostLocked(controller, &c, z.Kind)
			if !ok {
				continue
			}
			n := handNeed{card: c.InstanceID}
			if c.SignatureSpell() {
				n.sigOathbreaker = g.signatureSpellOathbreakerLocked(&c)
				n.sigLocked = !g.controlsOathbreakerLocked(controller, n.sigOathbreaker)
			}
			colored := false
			for _, r := range parsed.Required {
				for _, opt := range r.Options {
					if len(opt) == 1 {
						if k := strings.Index("WUBRG", opt); k >= 0 {
							n.pips[k]++
							colored = true
						}
					}
				}
			}
			if !colored {
				continue
			}
			n.mv = parsed.Generic + parsed.requiredCount() - slack
			out = append(out, n)
		}
	}
	count(p.Hand)
	count(p.Command)
	return out
}

// demandOf is the most symbols of each colour any one of `needs` prints,
// counting only the cards whose mana value is at most `affordable` (every
// card when it is negative). Nil when none prints a colour.
func demandOf(needs []handNeed, affordable int) map[string]int {
	var demand map[string]int
	for _, n := range needs {
		if affordable >= 0 && n.mv > affordable {
			continue
		}
		for k, c := range n.pips {
			if col := "WUBRG"[k : k+1]; c > demand[col] {
				if demand == nil {
					demand = map[string]int{}
				}
				demand[col] = c
			}
		}
	}
	return demand
}

// stampHandDemand sets each candidate's HandDemand from the controller's
// hand (#3604): any colour a card in it prints.
func stampHandDemand(g *Game, controller uuid.UUID, wish *autoTapWish, sources []tapSource) {
	if len(sources) == 0 {
		return
	}
	demand := demandOf(wish.handNeeds(g, controller), -1)
	if demand == nil {
		return
	}
	for i := range sources {
		var seen [5]bool
		n := 0
		for _, slot := range sources[i].Slots {
			for _, opt := range slot.Options {
				if demand[opt] == 0 {
					continue
				}
				k := strings.Index("WUBRG", opt)
				if k >= 0 && !seen[k] {
					seen[k] = true
					n++
				}
			}
		}
		sources[i].HandDemand = n
	}
}

// stampScarceDemand re-sets HandDemand on each candidate the plan has not
// spent (#6704): the colours it makes that the hand would run short of.
// A colour is short when the permanents still untapped that can make it
// are no more than the most of it one card in hand needs, so tapping one
// more for generic leaves that card unpayable. With five Swamps and a
// Village Rites in hand a Swamp pays the generic before a Strip Mine;
// with two, the Strip Mine pays and the second Swamp stays for the Rites.
//
// #6777: a card counts only when the mana left after this payment could
// still pay for it at all: its mana value is no more than the mana the
// untapped sources make, less the `deficit` the recruit has still to
// pay. Every source untaps in its controller's next untap step, so
// holding a Swamp back for a five-drop that two lands cannot cast keeps
// nothing for anyone, and taps the Strip Mine beside it for nothing.
//
// The generic recruit asks it before each pick, so it counts what the
// coloured pass and the picks before have taken. The candidates of one
// permanent are one source, and a candidate makes every colour its
// permanent's other candidates make (#6777): tapping a painland for its
// {C} spends the {U} it could have made too. The costed planner (#2455)
// keeps the gather's coarser stamp: any colour the hand prints.
//
// #7920 (tap35): a colour a permanent makes only by paying life (a painland's,
// a Talisman's or Grand Coliseum's coloured half) is not a free spare.
// A permanent that makes a colour for nothing is short when the
// untapped permanents that make it for nothing are no more than the
// card needs, so a Mountain beside Grand Coliseum is kept for a held
// Lightning Bolt and the Coliseum's {C} pays the generic. A colour a
// permanent makes only with life counts against the old bar, every
// untapped permanent that makes it: the Coliseum is still kept when no
// other source of the Bolt's {R} is left.
func stampScarceDemand(sources []tapSource, used []bool, plan tapPlan, needs []handNeed, deficit int) {
	var left, leftFree [5]int
	colors := make(map[uuid.UUID][5]bool, len(sources))
	free := make(map[uuid.UUID][5]bool, len(sources))
	slots := make(map[uuid.UUID]int, len(sources))
	for i := range sources {
		had, gratis := colors[sources[i].CardID], free[sources[i].CardID]
		for _, k := range sourceColorIdx(sources[i]) {
			had[k] = true
			gratis[k] = gratis[k] || makesColourFree(sources[i])
		}
		colors[sources[i].CardID], free[sources[i].CardID] = had, gratis
		if used[i] || plan.hasCard(sources[i].CardID) {
			continue
		}
		slots[sources[i].CardID] = max(slots[sources[i].CardID], sources[i].ownSlots())
	}
	mana := -deficit
	for id, n := range slots {
		mana += n
		for k, ok := range colors[id] {
			if ok {
				left[k]++
			}
			if free[id][k] {
				leftFree[k]++
			}
		}
	}
	demand := demandOf(needs, max(mana, 0))
	for i := range sources {
		if used[i] {
			continue
		}
		n := 0
		for k, ok := range colors[sources[i].CardID] {
			if !ok {
				continue
			}
			if colourShort(demand["WUBRG"[k:k+1]], free[sources[i].CardID][k], left[k], leftFree[k]) {
				n++
			}
		}
		sources[i].HandDemand = n
	}
}

// makesColourFree reports a candidate whose mana costs nothing but its
// tap or its activation: no life, energy or sacrifice (#7920).
func makesColourFree(s tapSource) bool {
	return s.costTier() == 0 && !s.lastResort()
}

// colourShort is stampScarceDemand's test for one colour of one permanent:
// a hand card needs `need` of it, and the permanent makes it for
// nothing (`free`) or only with life. `left` and `leftFree` count the
// untapped permanents that make it at all, and for nothing.
func colourShort(need int, free bool, left, leftFree int) bool {
	if need <= 0 {
		return false
	}
	if free {
		return leftFree <= need
	}
	return left <= need
}

// sourceColorIdx is the distinct colours (WUBRG indices) a candidate's
// slots can make.
// stampLoneColours sets each unused candidate's Lone (tap63, #8560):
// how many of the colours its permanent makes no other permanent left
// untapped by `plan` and `used` makes. A permanent the plan already taps
// neither counts nor is counted.
func stampLoneColours(sources []tapSource, used []bool, plan tapPlan) {
	gone := make(map[uuid.UUID]bool, len(plan))
	for _, e := range plan {
		gone[e.CardID] = true
	}
	for i := range sources {
		if used[i] {
			gone[sources[i].CardID] = true
		}
	}
	colours := make(map[uuid.UUID][5]bool, len(sources))
	for i := range sources {
		if gone[sources[i].CardID] {
			continue
		}
		had := colours[sources[i].CardID]
		for _, k := range sourceColorIdx(sources[i]) {
			had[k] = true
		}
		colours[sources[i].CardID] = had
	}
	var makers [5]int
	for _, had := range colours {
		for k, ok := range had {
			if ok {
				makers[k]++
			}
		}
	}
	for i := range sources {
		had, ok := colours[sources[i].CardID]
		n := 0
		for k := range had {
			if ok && had[k] && makers[k] == 1 {
				n++
			}
		}
		sources[i].Lone = n
	}
}

func sourceColorIdx(s tapSource) []int {
	var out []int
	var seen [5]bool
	for _, slot := range s.Slots {
		for _, opt := range slot.Options {
			if len(opt) != 1 {
				continue
			}
			if k := strings.Index("WUBRG", opt); k >= 0 && !seen[k] {
				seen[k] = true
				out = append(out, k)
			}
		}
	}
	return out
}

// orderUnusedByGenericPreference returns indices into `sources`
// for the unused entries in the order the generic recruiter
// should try them. Colorless-only sources (Sol Ring) come first
// — they preserve colored mana for future casts. Then single-colour
// sources (a basic), then multi-colour ones by fewest colours — a
// dual before a tri-land before Birds (#2278): what stays untapped
// should make as many colours as it can. Within a tier, slot
// count descending so a single recruitment plan covers more
// generic faster. A frozen source comes after every ordinary source
// regardless of its generic tier, preserving a permanent that will
// miss its next normal untap unless no other source can pay.
//
// #1215: and a source the cost EATS comes after even a frozen one.
// The generic half of a cost is exactly where the wrong answer is
// cheapest to reach — a Treasure is a five-colour source, so the
// any-colour tier would otherwise recruit it ahead of the basic land
// sitting untapped beside it — and it is also where it costs the
// most, because the Treasure is gone and the land untaps.
//
// #1228: and a source that LEAVES THE HAND comes after even that.
//
// #1242: and inside the sacrifice tier, a creature body comes after a
// Treasure or a Gold. (#7562 then swaps an Eldrazi Spawn or Scion in for
// the Treasure on the finished plan: spawnForTreasureLocked.)
//
// ADR 0093: a creature's GRANTED mana ability (Cryptolith Rite) sits in
// the sacrifice tier too — see tapSource.GrantedCreature.
//
// #1621: and a costless once-each-turn ability (Vivi Ornitier) comes
// after everything, the hand included — see tapSource.FreeOncePerTurn.
func orderUnusedByGenericPreference(sources []tapSource, used []bool) []int {
	out := make([]genericRank, 0, len(sources))
	tiers := permanentGenericTiers(sources)
	for i, s := range sources {
		if used[i] {
			continue
		}
		out = append(out, genericRankOf(i, s, tiers[s.CardID]))
	}
	sort.SliceStable(out, func(a, b int) bool {
		return cmpGenericRank(out[a], out[b]) < 0
	})
	idxs := make([]int, len(out))
	for i, r := range out {
		idxs[i] = r.idx
	}
	return idxs
}

// genericRank is one candidate's keys in the generic recruit's order
// (orderUnusedByGenericPreference).
type genericRank struct {
	idx        int
	wanted     bool
	free       bool
	leavesHand bool
	sacrifices bool
	creature   bool
	land       bool // tap51: a sacrificed land, after a Treasure
	frozen     bool
	pain       int
	energy     int
	costTier   int
	rider      int8 // #3853: -1 fires, +1 held back
	reads      bool // #3853: makes a colour the spell reads
	restricted bool // #3874: restricted mana this cast may spend
	counter    bool // tap61 #8484: the row removes a counter from its source
	demand     int  // #3604: distinct colours the hand still wants
	keep       int8 // #6690: a utility source or a mana creature
	lone       int  // tap63 #8560: colours no other unused permanent makes
	doomed     bool // #6856: the cast sacrifices its permanent
	tapless    bool // tap17 #7326: a {T} row whose permanent keeps a tapless row
	tier       int  // 0 = colorless-only, else how many colours (#2278)
	slotCnt    int

	// tap23: a mana creature's body, smaller first.
	fight int16
}

func genericRankOf(i int, s tapSource, tier int) genericRank {
	return genericRank{
		idx:        i,
		wanted:     s.Wanted,
		free:       s.FreeOncePerTurn,
		leavesHand: s.LeavesHand,
		sacrifices: s.lastResort(),
		creature:   s.SacrificesCreature,
		land:       s.SacrificesLand,
		frozen:     s.Frozen,
		pain:       s.Pain,
		energy:     s.Energy,
		costTier:   s.costTier(),
		rider:      s.RiderRank,
		reads:      s.ReadsColor,
		restricted: s.Restricted,
		counter:    s.SpendsCounter,
		demand:     s.HandDemand,
		keep:       s.Keep,
		lone:       s.Lone,
		doomed:     s.Doomed,
		tapless:    s.KeepsTapless,
		fight:      s.Fight,
		tier:       tier,
		slotCnt:    len(s.Slots),
	}
}

// firstIf orders the candidate for which a key holds before the one for
// which it does not: -1, 0 or +1 as cmp.Compare.
func firstIf(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return -1
	}
	return 1
}

// cmpGenericRank is the generic recruit's order: the keys above the
// hand's demand (cmpGenericAbove), the demand, then the keys below it
// (cmpGenericBelow). The first key to differ decides.
func cmpGenericRank(a, b genericRank) int {
	if c := cmpGenericAbove(a, b); c != 0 {
		return c
	}
	// #3604: a source of a colour the rest of the hand still needs
	// comes after one of a colour it does not, above the colour-count
	// tier. Omnath paying Skullclamp's {1} with a Forest while a
	// second green spell waits is the case; a Mountain pays instead.
	if c := cmp.Compare(a.demand, b.demand); c != 0 {
		return c
	}
	return cmpGenericBelow(a, b)
}

// cmpGenericAbove is the generic order's keys above the hand's demand.
// None of them changes while one recruit runs, which is what lets
// genericRecruitOrder sort them once (#7126).
func cmpGenericAbove(a, b genericRank) int {
	// #1212: this is where the wish actually bites. A Treasure is
	// an any-colour source (tier 1) and a Sol Ring is colourless
	// (tier 0), so without the hint a Hired Hexblade's generic
	// pip is always paid by the Sol Ring and the card never
	// draws. Above the tier, because the tier is exactly the
	// preference being overridden.
	//
	// #1215 moved it to the TOP, above the sacrifice tier and the
	// frozen one. The wish and the tier meet on exactly one kind
	// of source — a Treasure is both the commonest wished source
	// and a self-sacrificing one — so a wish ranked below the
	// tier is a wish that never fires for the family it was
	// written for. And a wish that is allowed to beat "this
	// permanent will be DESTROYED" must beat "this permanent
	// misses one untap" too, which is strictly the cheaper of the
	// two. One sentence for the whole order: the card being cast
	// gets the source it asks for, and where it asks for nothing
	// the planner spends the cheapest thing on the board.
	if c := firstIf(a.wanted, b.wanted); c != 0 {
		return c
	}
	// #1621: the costless once-each-turn tier, last of all. A Vivi
	// at power 3 is three any-colour slots and would otherwise be
	// recruited for a generic pip ahead of the basic land beside it
	// — and the generic half is exactly where its one activation is
	// cheapest to waste.
	if c := firstIf(!a.free, !b.free); c != 0 {
		return c
	}
	// #1228: the generic half is where the hand tier matters most,
	// for the reason the sacrifice tier does — a Spirit Guide is a
	// single-colour source and would otherwise be recruited ahead
	// of nothing at all, but a plan that reached for it to pay one
	// generic pip a second Mountain could have paid would be
	// spending a card out of hand behind the player's back. Above
	// Sacrifices for the reason it is above it in the other
	// comparator: the first key to differ decides, so "below the
	// sacrifice tier" is spelled "tested before it".
	if c := firstIf(!a.leavesHand, !b.leavesHand); c != 0 {
		return c
	}
	if c := firstIf(!a.sacrifices, !b.sacrifices); c != 0 {
		return c
	}
	// #1242: the creature sub-tier, in the same place as in the
	// coloured comparator. An Eldrazi Spawn is colourless (tier 0)
	// and a Gold is any-colour (tier 1), so without this key the
	// generic tier would spend the body first.
	if c := firstIf(!a.creature, !b.creature); c != 0 {
		return c
	}
	// tap51 (#8266): the land sub-tier, as in the coloured comparator.
	if c := firstIf(!a.land, !b.land); c != 0 {
		return c
	}
	// #2392: the pain tier, in the same place as in the coloured
	// comparator — a painland's {C} half is an ordinary candidate
	// and pays the generic pip; its coloured half never does while
	// anything painless is left.
	// ADR 0129 §5: the energy tier before the pain tier, as in the
	// coloured comparator.
	if c := cmp.Compare(a.costTier, b.costTier); c != 0 {
		return c
	}
	if c := cmp.Compare(a.energy, b.energy); c != 0 {
		return c
	}
	if c := cmp.Compare(a.pain, b.pain); c != 0 {
		return c
	}
	// #6856: the permanent the cast sacrifices, as in the coloured
	// comparator: above the frozen tier, the hand's demand and Keep.
	if c := firstIf(a.doomed, b.doomed); c != 0 {
		return c
	}
	if c := firstIf(!a.frozen, !b.frozen); c != 0 {
		return c
	}
	// #3853: the spell's own riders and readings, above the hand's
	// demand because they are about THIS cast and the demand is about
	// a guess at the next one. A source whose rider fires comes first,
	// one that holds a rider this spell would waste comes last; and a
	// source that makes a colour the spell reads comes before one that
	// does not, ahead of the colour-count tier it is overriding (a
	// converge spell's generic pip wants the Island, not the Sol Ring).
	if c := cmp.Compare(a.rider, b.rider); c != 0 {
		return c
	}
	if c := firstIf(a.reads, b.reads); c != 0 {
		return c
	}
	// #3874: restricted mana this cast may spend goes before mana
	// any cast could, above the hand's demand: the Ziggurat's {G}
	// can pay for no noncreature spell in that hand.
	if c := firstIf(a.restricted, b.restricted); c != 0 {
		return c
	}
	// tap61 (#8484): a counter row after a tap-only one, as in the
	// coloured comparator. Above the hand's demand: a generic pip paid off
	// a charge counter spends what no later turn gets back.
	return firstIf(!a.counter, !b.counter)
}

// cmpGenericBelow is the generic order's keys below the hand's demand.
// Like cmpGenericAbove, none changes while one recruit runs.
func cmpGenericBelow(a, b genericRank) int {
	// #6690: a plain source before a utility one, and that before a
	// mana creature. Above the colour-count tier, which would spend a
	// colourless Strip Mine or Mind Stone ahead of the basic beside it.
	if c := cmp.Compare(a.keep, b.keep); c != 0 {
		return c
	}
	// tap63 (#8560): then a source whose colours another unused
	// permanent also makes, before the only source of a colour. With
	// nothing held, a {1} beside a Forest and two Plains is a Plains, and
	// the {G} stays open. Above the colour-count tier, so a dual whose two
	// colours the basics beside it make pays before the lone Forest.
	if c := cmp.Compare(a.lone, b.lone); c != 0 {
		return c
	}
	if c := cmp.Compare(a.tier, b.tier); c != 0 {
		return c
	}
	// tap17 (#7326): Skull of Ramos's {T} before a Forest of the same
	// tier: the Skull's sacrifice row is still a source after the tap,
	// and the planner books one row of a permanent per payment.
	if c := firstIf(a.tapless, b.tapless); c != 0 {
		return c
	}
	if c := cmp.Compare(b.slotCnt, a.slotCnt); c != 0 {
		return c
	}
	// tap23: the smaller mana creature first, as in the coloured pass.
	return cmp.Compare(a.fight, b.fight)
}

// tierForGeneric scores a source's "generic-spending preference"
// — lower = recruit-first. It is the number of colours the source can
// make: 0 for a colourless-only producer (Sol Ring, Wastes), 1 for a
// single-colour one (a basic), 2 for a dual, 3 for a tri-land, 5 for
// Birds of Paradise.
//
// #2278: the order used to run single-colour LAST, behind every
// multi-colour source, on the reading "preserve the basics". That
// spent a Glacial Fortress on a generic {2} and left the Plains beside
// it untapped, which strands blue: the Plains could only ever have
// paid {W}. Spending the source that makes the fewest colours keeps
// the most colours available for the next spell, which is what this
// ordering was always for. Colourless first is unchanged, for the same
// reason.
//
// Only the generic recruit reads this. The coloured pass has its own
// restriction-first order (restrictivenessScore), and the tiers above
// it — the wish, the hand, the sacrifice and pain tiers, frozen — are
// keys tested before this one, so a Treasure (five colours, and
// sacrificed) is still the last thing a generic pip reaches for
// (#1215).
func tierForGeneric(s tapSource) int {
	var colors [6]bool
	n := 0
	for _, slot := range s.Slots {
		for _, opt := range slot.Options {
			i := strings.Index("WUBRGC", opt)
			if i < 0 || i == 5 || colors[i] {
				continue
			}
			colors[i] = true
			n++
		}
	}
	return n
}

// permanentGenericTiers is tierForGeneric read per permanent (#6777):
// the colours any of its candidates makes. A permanent taps once, so
// recruiting one of its candidates spends every colour the others could
// have made: under Urborg a Hallowed Fountain's {B} candidate makes one
// colour, but tapping it for that {B} also spends its {W} and {U}, and
// it ranks with the duals. A painland's {C} ranks with its coloured
// half for the same reason.
func permanentGenericTiers(sources []tapSource) map[uuid.UUID]int {
	colors := make(map[uuid.UUID][5]bool, len(sources))
	off := make(map[uuid.UUID]uint8, len(sources))
	for i := range sources {
		had := colors[sources[i].CardID]
		for _, slot := range sources[i].Slots {
			for _, opt := range slot.Options {
				if k := strings.Index("WUBRG", opt); k >= 0 && len(opt) == 1 {
					had[k] = true
				}
			}
		}
		colors[sources[i].CardID] = had
		off[sources[i].CardID] = sources[i].OffIdentity
	}
	out := make(map[uuid.UUID]int, len(colors))
	for id, had := range colors {
		out[id] = genericColourCount(had, off[id])
	}
	return out
}

// intersectColors returns the elements of `a` that also appear in
// `b`, in `a`'s order. Used by manaPickOptions: Arcane Signet's
// commander-identity narrowing (the produced "{W|U|B|R|G}"
// intersected with {W,U,G} for a Bant deck) and the identity-first
// ordering every other multi-option slot gets.
func intersectColors(a, b []string) []string {
	if len(a) == 0 || len(b) == 0 {
		return nil
	}
	bSet := make(map[string]struct{}, len(b))
	for _, x := range b {
		bSet[x] = struct{}{}
	}
	out := make([]string, 0, len(a))
	for _, x := range a {
		if _, ok := bSet[x]; ok {
			out = append(out, x)
		}
	}
	return out
}

// hasMultiOptionSlot reports whether any slot is a pipe — a colour the
// controller picks. Used to decide whether reading the commander's
// colour identity can change anything at all: the read walks every
// zone, and a Forest's "{G}" has no use for it.
func hasMultiOptionSlot(slots []ProducedManaEntry) bool {
	for _, slot := range slots {
		if len(slot.Options) > 1 {
			return true
		}
	}
	return false
}

// colorOffered reports whether `color` is one of the options a slot
// offers. The executor's staleness check for a planned one-colour
// pick (#779): a plan built before a Nyx Lotus's devotion moved may
// name a colour the source no longer offers.
func colorOffered(options []string, color string) bool {
	if color == "" {
		return false
	}
	for _, o := range options {
		if o == color {
			return true
		}
	}
	return false
}
