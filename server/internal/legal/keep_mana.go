package legal

import (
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
	cost = e.g.CostAsPaidByExcludingForEffect(e.seat, spend, cost, x, excluded)
	if e.p.ManaPool.CanPayFor(cost, x, spend) {
		return 0, true
	}
	memo := e.sources
	if e.noCastMemo {
		memo = nil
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
