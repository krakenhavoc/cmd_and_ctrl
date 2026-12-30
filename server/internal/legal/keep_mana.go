package legal

import (
	"maps"
	"reflect"
	"slices"
	"sort"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// keep_mana.go is the enumerator's half of Options.KeepManaSources
// (#6677, #6678): which of the seat's mana sources a cast's move asks
// the auto-tapper to leave alone.
//
// The policy prices; this file decides what is affordable. Each source
// the policy prices above 0 is tried in price order, highest first, and
// kept in the lock only if the cast is still affordable with it
// excluded — asked through canPayExcluding, the one affordability probe
// every cast move is already offered by, with CastSpell's own
// exclusions for the payment. A lock therefore never turns an offered
// cast into one the engine refuses (#544), and never makes one
// unaffordable: the worst it does is lock nothing.
//
// Nor does a lock make the payment dearer. The auto-tapper reaches for a
// Treasure, an energy source, a Spirit Guide in hand or a once-each-turn
// ability only when nothing else pays, so a lock that leaves nothing else
// would buy an untapped land with a Treasure (paymentDear). A lock is
// kept only when the payment spends no more of those than it did without
// it. Life is not counted: a painland's coloured half for a held answer
// is a point of life a player pays, and refusing it kept Pongify's Island
// tapped for Uro with Yavimaya Coast beside it.
//
// Greedy rather than a search over subsets. The prices already say what
// matters most, and a lock the cast cannot afford is dropped while a
// cheaper one after it may still fit, which is the order a player
// reserves mana in: the counterspell's Islands first, then the blocker.
//
// Sources priced EXACTLY the same are one group, locked together or not
// at all. A reserve is the set of sources that pays a held card, and
// half of it pays nothing: keeping one Forest of Naturalize's two only
// moved the payment onto the Elvish Mystic beside them.

// maxKeepGroups bounds how many priced groups one cast tries, so a wide
// manabase costs a few planner calls per move and not one per land.
const maxKeepGroups = 8

// keepLocks is the lock list for one cast of `spell` paying `cost` at X
// `x` in `spend`, with `base` the exclusions the payment itself makes.
// Nil without the hook, when the policy prices nothing, or when nothing
// it prices can be spared.
func (e *enumerator) keepLocks(spell uuid.UUID, cost game.ParsedCost, x int, spend game.ManaSpendContext, base map[uuid.UUID]bool) []uuid.UUID {
	keep := e.opts.KeepManaSources
	if keep == nil {
		return nil
	}
	// #8398: once per payment, not once per move. The emitter asks this
	// for every announcement of a cast, and on a wide board a targeted or
	// modal spell is one announcement per target set and mode, each of
	// which asked the same locks again: up to nine planner runs with the
	// held-card climb apiece. Seed 1029's four-seat game spent three
	// quarters of its five minutes here. Nothing the answer reads changes between the
	// moves of one pass (the board is read-locked, the policy's price
	// sees only the spell and its mana), so the first answer is the
	// answer for every move that pays the same cost, at the same X, in
	// the same spend context, with the same exclusions.
	if !e.noKeepMemo {
		for _, m := range e.keepMemo[spell] {
			if m.x == x && reflect.DeepEqual(m.cost, cost) && reflect.DeepEqual(m.spend, spend) && reflect.DeepEqual(m.base, base) {
				return slices.Clone(m.locks)
			}
		}
	}
	// #8427: a sacrifice-a-land cast (Harrow) is one move per land it
	// may sacrifice, and each move's exclusions name a different land, so
	// the memo above never matched: a ramp deck's 25 lands were 25 lock
	// lists in every priority window. Two interchangeable lands give the
	// planner the same problem up to swapping their IDs, so an answer
	// for one is the answer for the other with the two swapped.
	if !e.noKeepMemo && !e.noKeepSwap {
		if locks, ok := e.keepLocksBySwap(spell, cost, x, spend, base, keep); ok {
			e.keepSwapped++
			e.keepMemo[spell] = append(e.keepMemo[spell], keepLockMemo{cost: cost, x: x, spend: spend, base: maps.Clone(base), locks: locks})
			return slices.Clone(locks)
		}
	}
	// #9830: casualty (Silverquill's "each instant and sorcery spell you
	// cast has casualty 1") is one move per creature it may sacrifice, and
	// each move's exclusions name a different creature. A creature with no
	// mana ability is nothing the payment can use, so every such move pays
	// the same way and shares one lock list.
	if !e.noKeepMemo && !e.noKeepInert {
		if locks, ok := e.keepLocksByInert(spell, cost, x, spend, base, keep); ok {
			e.keepInert++
			e.keepMemo[spell] = append(e.keepMemo[spell], keepLockMemo{cost: cost, x: x, spend: spend, base: maps.Clone(base), locks: locks})
			return slices.Clone(locks)
		}
	}
	locks := e.keepLocksUncached(spell, cost, x, spend, base, keep)
	e.keepAsked++
	if !e.noKeepMemo {
		if e.keepMemo == nil {
			e.keepMemo = map[uuid.UUID][]keepLockMemo{}
		}
		e.keepMemo[spell] = append(e.keepMemo[spell], keepLockMemo{cost: cost, x: x, spend: spend, base: maps.Clone(base), locks: locks})
	}
	return slices.Clone(locks)
}

// keepLockMemo is one keepLocks answer of a pass, with what it was
// asked about.
type keepLockMemo struct {
	cost  game.ParsedCost
	x     int
	spend game.ManaSpendContext
	base  map[uuid.UUID]bool
	locks []uuid.UUID
}

// keepLocksBySwap derives a lock list from one the pass already worked
// out for the same payment whose exclusions differ from `base` only in
// one land swapped for an interchangeable one (#8427): the same name,
// oracle and state, read off the cards themselves, with nothing
// attached to either and the same price from the policy. The derived
// list is that answer with the two lands swapped, and it is offered
// only if the cast is still affordable with it excluded, so a derived
// lock never turns an offered cast into one the engine refuses (#544).
// What it gives up is which of two interchangeable lands a lock names.
func (e *enumerator) keepLocksBySwap(spell uuid.UUID, cost game.ParsedCost, x int, spend game.ManaSpendContext, base map[uuid.UUID]bool, keep ManaKeepOrder) ([]uuid.UUID, bool) {
	cast := ManaKeepCast{Spell: spell, Mana: castManaCost(cost, x)}
	for _, m := range e.keepMemo[spell] {
		if m.x != x || len(m.base) != len(base) || !reflect.DeepEqual(m.cost, cost) || !reflect.DeepEqual(m.spend, spend) {
			continue
		}
		was, now, ok := swappedExclusion(m.base, base)
		if !ok || !e.interchangeableLands(was, now) {
			continue
		}
		if keep(cast, TargetCandidate{ID: was}) != keep(cast, TargetCandidate{ID: now}) {
			continue
		}
		locks := make([]uuid.UUID, len(m.locks))
		for i, id := range m.locks {
			switch id {
			case now:
				locks[i] = was
			case was:
				locks[i] = now
			default:
				locks[i] = id
			}
		}
		if len(locks) > 0 {
			excluded := maps.Clone(base)
			for _, id := range locks {
				excluded[id] = true
			}
			if !e.canPayExcluding(cost, x, spend, excluded) {
				continue
			}
		}
		return locks, true
	}
	return nil, false
}

// keepLocksByInert reuses a lock list the pass already worked out for the
// same payment whose exclusions differ from `base` only in permanents the
// payment can't use (#9830): the seat's own, with no mana ability, no
// price from the policy, and no convoke or improvise tap on them, at a
// table where none of the seat's mana abilities taps or sacrifices
// another permanent (paymentInert). Excluding such a permanent, or naming
// it for a sacrifice, gives the auto-tapper the same problem, so the
// answer is the same. It is still offered only if the cast is affordable
// with it excluded, so a reused lock never turns an offered cast into one
// the engine refuses (#544).
func (e *enumerator) keepLocksByInert(spell uuid.UUID, cost game.ParsedCost, x int, spend game.ManaSpendContext, base map[uuid.UUID]bool, keep ManaKeepOrder) ([]uuid.UUID, bool) {
	cast := ManaKeepCast{Spell: spell, Mana: castManaCost(cost, x)}
	inert := map[uuid.UUID]bool{}
	isInert := func(id uuid.UUID) bool {
		v, ok := inert[id]
		if !ok {
			v = e.paymentInert(id, cast, keep)
			inert[id] = v
		}
		return v
	}
	for _, m := range e.keepMemo[spell] {
		if m.x != x || !reflect.DeepEqual(m.cost, cost) || !reflect.DeepEqual(m.spend, spend) {
			continue
		}
		if !exclusionsDifferOnlyIn(m.base, base, isInert) {
			continue
		}
		named := false
		for _, id := range m.locks {
			if _, in := base[id]; in {
				named = true
				break
			}
		}
		if named {
			continue
		}
		if len(m.locks) > 0 {
			excluded := maps.Clone(base)
			for _, id := range m.locks {
				excluded[id] = true
			}
			if !e.canPayExcluding(cost, x, spend, excluded) {
				continue
			}
		}
		return slices.Clone(m.locks), true
	}
	return nil, false
}

// exclusionsDifferOnlyIn reports whether every ID the two exclusion maps
// disagree on (named in one only, or with a different meaning) passes
// `ok`.
func exclusionsDifferOnlyIn(a, b map[uuid.UUID]bool, ok func(uuid.UUID) bool) bool {
	for id, v := range a {
		if w, in := b[id]; (!in || w != v) && !ok(id) {
			return false
		}
	}
	for id := range b {
		if _, in := a[id]; !in && !ok(id) {
			return false
		}
	}
	return true
}

// paymentInert reports whether a permanent is nothing the auto-tapper can
// use for this seat's payment (#9830): the seat's own, on the
// battlefield, with no mana ability, no price from the policy, not tapped
// for convoke or improvise, and no mana ability of the seat's that taps
// or sacrifices another permanent (Springleaf Drum, Ashnod's Altar)
// anywhere on the table.
func (e *enumerator) paymentInert(id uuid.UUID, cast ManaKeepCast, keep ManaKeepOrder) bool {
	if e.seatHasOthersMana() || slices.Contains(e.castTaps, id) {
		return false
	}
	for i := range e.g.Battlefield.Cards {
		c := &e.g.Battlefield.Cards[i]
		if c.InstanceID != id {
			continue
		}
		return c.Controller == e.seat && len(game.ManaAbilitiesForCard(*c)) == 0 &&
			keep(cast, TargetCandidate{ID: id}) == 0
	}
	return false
}

// seatHasOthersMana reports, once per pass, whether a mana ability of a
// permanent the seat controls taps or sacrifices another permanent as
// part of its cost.
func (e *enumerator) seatHasOthersMana() bool {
	if e.othersMana == 0 {
		e.othersMana = 2
		for i := range e.g.Battlefield.Cards {
			c := &e.g.Battlefield.Cards[i]
			if c.Controller != e.seat {
				continue
			}
			for _, ab := range game.ManaAbilitiesForCard(*c) {
				if ab.TapOthers != nil || ab.SacrificeOther != nil {
					e.othersMana = 1
				}
			}
		}
	}
	return e.othersMana == 1
}

// swappedExclusion is the one ID `from` names that `to` does not (was)
// and the one `to` names that `from` does not (now), with the same
// meaning in both; false unless the two maps differ in exactly that.
func swappedExclusion(from, to map[uuid.UUID]bool) (was, now uuid.UUID, ok bool) {
	for id, v := range from {
		w, in := to[id]
		if in && w == v {
			continue
		}
		if in || was != uuid.Nil {
			return uuid.Nil, uuid.Nil, false
		}
		was = id
	}
	for id, v := range to {
		if _, in := from[id]; in {
			continue
		}
		if now != uuid.Nil || from[was] != v {
			return uuid.Nil, uuid.Nil, false
		}
		now = id
	}
	return was, now, was != uuid.Nil && now != uuid.Nil
}

// interchangeableLands reports whether two of the seat's lands on the
// battlefield are the same permanent but for their identity: every
// field of the card equal once its instance ID, printing, timestamps,
// table position and who has seen it are set aside, and nothing
// attached to either.
func (e *enumerator) interchangeableLands(a, b uuid.UUID) bool {
	var ca, cb *game.Card
	for i := range e.g.Battlefield.Cards {
		c := &e.g.Battlefield.Cards[i]
		switch c.InstanceID {
		case a:
			ca = c
		case b:
			cb = c
		}
	}
	if ca == nil || cb == nil || ca.Controller != e.seat || !ca.IsLand() || ca.Name == "" || ca.FaceDown {
		return false
	}
	if len(e.g.AttachmentsOf(a)) > 0 || len(e.g.AttachmentsOf(b)) > 0 {
		return false
	}
	return reflect.DeepEqual(landIdentityAside(*ca), landIdentityAside(*cb))
}

// landIdentityAside is a card with the fields that tell two copies of
// one land apart, and change nothing a payment reads, cleared.
func landIdentityAside(c game.Card) game.Card {
	c.InstanceID = uuid.Nil
	c.ScryfallID = ""
	c.Printed = nil
	c.PrintingOverride = nil
	c.KnownBy = nil
	c.BattleX, c.BattleY = 0, 0
	c.EnteredBattlefieldAt = 0
	c.EntryOrdinal = 0
	c.ObjectEpoch = 0
	return c
}

// keepLocksUncached is keepLocks' work, with `keep` the policy's price.
func (e *enumerator) keepLocksUncached(spell uuid.UUID, cost game.ParsedCost, x int, spend game.ManaSpendContext, base map[uuid.UUID]bool, keep ManaKeepOrder) []uuid.UUID {
	type priced struct {
		id    uuid.UUID
		price float64
	}
	var cands []priced
	cast := ManaKeepCast{Spell: spell, Mana: castManaCost(cost, x)}
	for i := range e.g.Battlefield.Cards {
		c := &e.g.Battlefield.Cards[i]
		if c.Controller != e.seat || c.Tapped || c.InstanceID == spell {
			continue
		}
		// A permanent the payment already names keeps its meaning there
		// (excluded, or sacrifice-named, ADR 0135 §4).
		if _, named := base[c.InstanceID]; named {
			continue
		}
		if p := keep(cast, TargetCandidate{ID: c.InstanceID}); p > 0 {
			cands = append(cands, priced{c.InstanceID, p})
		}
	}
	if len(cands) == 0 {
		return nil
	}
	sort.SliceStable(cands, func(i, j int) bool { return cands[i].price > cands[j].price })
	excluded := make(map[uuid.UUID]bool, len(base)+len(cands))
	for id, v := range base {
		excluded[id] = v
	}
	// #7005: every probe below is this one cast, at this X under this
	// spend context, and only the exclusions change between them, so they
	// share one gather of the cast's sources (game.NewCastManaSourceMemo).
	// The affordability probes read it too, through e.sources, which is
	// put back when the cast is priced; its neutral gathers still come
	// from the pass's memo.
	if !e.noCastMemo {
		if e.sources == nil {
			e.sources = game.NewManaSourceMemo(e.g)
		}
		pass := e.sources
		e.sources = game.NewCastManaSourceMemo(e.g, pass)
		defer func() { e.sources = pass }()
	}
	dear, ok := e.paymentDear(cost, x, spend, excluded)
	if !ok {
		return nil
	}
	var locks []uuid.UUID
	for start, groups := 0, 0; start < len(cands) && groups < maxKeepGroups; groups++ {
		end := start + 1
		for end < len(cands) && cands[end].price == cands[start].price {
			end++
		}
		for _, c := range cands[start:end] {
			excluded[c.id] = true
		}
		if d, ok := e.paymentDear(cost, x, spend, excluded); ok && d <= dear && e.canPayExcluding(cost, x, spend, excluded) {
			for _, c := range cands[start:end] {
				locks = append(locks, c.id)
			}
		} else {
			for _, c := range cands[start:end] {
				delete(excluded, c.id)
			}
		}
		start = end
	}
	return locks
}

// paymentDear is how many of the sources the auto-tapper would spend on
// this payment cost more than a tap and a point of life: a sacrifice,
// energy, a card out of hand or the turn's one use of a once-each-turn
// ability.
// False when there is no plan. The cost is widened as canPayExcluding
// widens it, through the planner the engine pays with
// (game.AutoTapPlanToppingUpForEffect), and a pool that pays on its own
// spends nothing.
func (e *enumerator) paymentDear(cost game.ParsedCost, x int, spend game.ManaSpendContext, excluded map[uuid.UUID]bool) (int, bool) {
	spend = spend.WithX(x)
	printed := cost
	cost = e.g.CostAsPaidByExcludingForEffect(e.seat, spend, cost, x, excluded)
	if e.p.ManaPool.CanPayFor(cost, x, spend) {
		return 0, true
	}
	memo := e.sources
	if e.noCastMemo {
		memo = nil
	}
	// #9916: with no dear source anywhere the seat could pay from, every
	// plan counts 0, so all that is left to ask is whether there is one.
	// The probe says so without weighing the plan against the held cards,
	// and its answer is the full planner's (autoTapTopUpMemoLocked).
	if e.cheapManaOnly() {
		return 0, e.g.AutoTapTopUpForEffectExcludingMemo(memo, e.seat, cost, x, spend, excluded)
	}
	// #9915: the auto-tapper reaches for a dear source only when no plain
	// source pays (this file's header). It builds a Signet's chain after a
	// Treasure, so a Signet counts as not plain here. When the payment has
	// a plan from plain sources alone, with every other source set aside,
	// the plan it makes spends nothing dear (the held-card climb after it
	// may not make it dearer, noDearerThan), and the probe says so without
	// the climb. A lone Treasure had sent every lock group of every cast to
	// the full plan: 1–5 s of enumeration a window on simic-ramp's,
	// dimir-ninjas' and Eldrazi Incursion's boards. When the probe says no,
	// the full plan below answers. TestKeepLocksDearAsideChangesNoMove
	// compares the two, and so did 100 lockstep games, window for window.
	if aside, ok := e.dearAside(excluded); ok {
		c := e.g.CostAsPaidByExcludingForEffect(e.seat, spend, printed, x, aside)
		if e.p.ManaPool.CanPayFor(c, x, spend) || e.g.AutoTapTopUpForEffectExcludingMemo(memo, e.seat, c, x, spend, aside) {
			e.dearAsideTaken++
			return 0, true
		}
	}
	plan, ok := e.g.AutoTapPlanToppingUpForEffectMemo(memo, e.seat, cost, x, spend, excluded)
	if !ok {
		return 0, false
	}
	n := 0
	for _, p := range plan {
		if p.Sacrifices || p.Exiles || p.OncePerTurn || p.Energy > 0 || p.Zone != game.ZoneBattlefield {
			n++
		}
	}
	return n, true
}

// dearAside is `excluded` with every source the seat could pay from that
// isn't plain set aside as well (game.UnplainManaSourcesForEffect, read
// once per pass: the board is read-locked for the whole pass). False when
// the seat has none, when the shortcut is off, or when the payment
// already names one of them for something other than setting it aside (a
// sacrifice, ADR 0135 §4), whose meaning a blanket exclusion would
// change.
func (e *enumerator) dearAside(excluded map[uuid.UUID]bool) (map[uuid.UUID]bool, bool) {
	if e.noDearAside {
		return nil, false
	}
	if !e.dearAsked {
		e.dearAsked = true
		e.dearSources = e.g.UnplainManaSourcesForEffect(e.seat)
	}
	if len(e.dearSources) == 0 {
		return nil, false
	}
	aside := make(map[uuid.UUID]bool, len(excluded)+len(e.dearSources))
	for id, v := range excluded {
		aside[id] = v
	}
	for _, id := range e.dearSources {
		if v, named := excluded[id]; named && !v {
			return nil, false
		}
		aside[id] = true
	}
	return aside, true
}

// cheapManaOnly reports, once per pass, that no plan for the seat can
// spend a source paymentDear counts (#9916). The board is read-locked for
// the whole pass, so the first answer holds for every payment in it.
func (e *enumerator) cheapManaOnly() bool {
	if e.noCheapMana {
		return false
	}
	if e.cheapMana == 0 {
		e.cheapMana = 2
		if e.g.ManaSourcesAllCheapForEffect(e.seat) {
			e.cheapMana = 1
		}
	}
	return e.cheapMana == 1
}
