package heuristic

import (
	"math/bits"
	"slices"
	"sort"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// keep_mana.go prices the bot's untapped mana sources by what leaving
// each one untapped is worth while a cast is paid (#6677, #6678). The
// enumerator turns the prices into the cast's `locked_sources`, highest
// first, each only while the cast stays affordable without it
// (legal.Options.KeepManaSources), so the engine's auto-tapper pays from
// the rest. Nothing here changes what the bot casts, only which sources
// pay for it.
//
// What is worth keeping, in the order it is locked:
//
//  1. The sources a held instant or flash card needs (#6677): its
//     coloured symbols, the scarcest colour first and from the source
//     that makes the fewest colours, then its generic mana from the
//     least flexible sources left. Each held card is reserved from the
//     sources the cards before it did not take, cheapest card first, so
//     two cheap answers are kept over one expensive one. A card the
//     untapped sources cannot pay in full reserves nothing, and one
//     card's reserve shares one price, so the enumerator locks all of it
//     or none: half a reserve pays nothing. The spell being cast is never
//     reserved for itself, and a card with an alternative cost that
//     charges no mana (Flawless Maneuver) needs no mana kept.
//  2. In the bot's own main phase, the next spell in hand the same way,
//     below every held instant, so the spell that needs the scarce
//     colour is not starved by the one cast before it.
//  3. A creature that makes mana (#6678): tapped for a spell in the
//     bot's turn it cannot block until the bot untaps, nor attack. A
//     creature with a restricted row (Delighted Halfling) is left to the
//     engine, which spends restricted mana first where it may.
//  4. A land or rock with an activated ability that is not a mana
//     ability (#6678): Kessig Wolf Run, Strip Mine, Rogue's Passage,
//     Mind Stone. Tapped for mana it cannot use that ability this turn
//     cycle.
//
// A Treasure and every other source a cost eats are already the
// auto-tapper's last resort, and a filter (a Signet) needs mana of its
// own to make any, so neither is priced. With Config.KeepCountsFilters a
// reserve may take a Signet beside the source that feeds it
// (keep_mana_filter.go, #9941).

// ManaKeeper is implemented by Policy. See aiseat.ManaKeeper.
var _ aiseat.ManaKeeper = (*Policy)(nil)

// The prices, by rank. Only their order and their equalities matter to
// the enumerator, which locks equal prices as one group: each held card's
// reserve is one price a step below the card before it, and every other
// source a price of its own (keepOwnStep apart), so two mana creatures
// are locked one at a time.
const (
	// keepRefundPrice is one group above every reserve: a spell that
	// untaps lands is paid with lands where they can pay it (#6767).
	keepRefundPrice   = 5.0
	keepHeldPrice     = 4.0
	keepNextPrice     = 2.0
	keepHeldStep      = 0.05
	keepManaCreature  = 1.0
	keepUtilitySource = 0.8
	keepOwnStep       = 0.001
)

// ManaKeep implements aiseat.ManaKeeper. Nil with Config.KeepManaSources
// off, which locks nothing.
func (p *Policy) ManaKeep(in aiseat.Input) legal.ManaKeepOrder {
	if !p.cfg.KeepManaSources {
		return nil
	}
	p.mu.Lock()
	st := p.newState(in)
	p.mu.Unlock()
	k := st.newManaKeep(manaModel{filterLands: p.cfg.PlanFilterLands, triggerMana: p.cfg.PlanTriggerMana})
	if k == nil {
		return nil
	}
	k.noSpill = p.cfg.KeepReserveNoSpill
	k.genericFits = p.cfg.KeepGenericFitsNeed
	k.keepsHeld = p.cfg.ReserveKeepsHeldCard
	// #8513 (keep_mana_worth.go): of two held of one cost, the worthier first.
	p.orderHeldByWorth(st, k)
	k.creatureFirst = p.cfg.ReserveTakesCreature
	if p.cfg.KeepCountsFilters {
		k.countFilters() // #9941: a Signet fed beside it
	}
	p.keepForcedAttackMana(st, k)
	if p.cfg.PlanLandRefunds {
		k.landsPay, k.nonland = st.landRefundSpells(), st.nonlandManaSources()
	}
	if p.cfg.RockKeepsRampTarget {
		// #8120: a rock's payment keeps the card it ramps into.
		k.rocks, k.ramps = st.rockRampTargets(manaModel{filterLands: p.cfg.PlanFilterLands, triggerMana: p.cfg.PlanTriggerMana, tappedRocks: p.cfg.PlanSkipsTappedRockMana})
	}
	return func(cast legal.ManaKeepCast, c legal.TargetCandidate) float64 {
		return k.price(cast.Spell.String(), cast.Mana, c.ID.String())
	}
}

// keepSource is one untapped mana source the bot controls.
type keepSource struct {
	id    string
	units []manaUnit
	// colours is how many colours (and {C}) any of its units can make:
	// the flexibility a reserve spends last.
	colours int
	// base is what it is worth kept for its own sake: a creature's, a
	// utility source's, or 0.
	base float64
	// creature marks a mana creature priced for its body (base set):
	// with Config.ReserveTakesCreature a reserve takes it first
	// (keep_mana_creature.go, #9602).
	creature bool
	// feed is a filter's input, the mana another source pays it
	// (Config.KeepCountsFilters, keep_mana_filter.go); 0 for the rest.
	feed int
}

// keepHeld is one card in hand whose mana is worth keeping.
type keepHeld struct {
	id      string
	cost    manaCost
	instant bool
	// alts are its alternative mana costs, cheapest first, a reserve
	// takes when the cast cannot spare cost (Config.KeepHeldAltCost,
	// keep_mana_alt.go, #10278).
	alts []manaCost
}

// manaKeep is one window's prices, with each spell's reserve computed
// on first ask.
type manaKeep struct {
	sources  []keepSource
	held     []keepHeld
	reserves map[string]map[string]float64
	// landsPay are the spells in hand that untap lands, and nonland the
	// mana sources that are not lands, kept out of their payment
	// (keepRefundPrice, plan_land_refunds.go).
	landsPay, nonland map[string]bool
	// rocks are the mana rocks in hand with the mana each makes, and
	// ramps the cards they may ramp into, costliest first
	// (Config.RockKeepsRampTarget, keep_mana_rock.go).
	rocks map[string][]manaUnit
	ramps []keepRamp
	// planned are the turn plan's members after the cast being paid, in
	// the order they are paid (Config.PlanCastKeepsNext, plan_keep.go).
	planned []keepHeld
	// creatureFirst is Config.ReserveTakesCreature (keep_mana_creature.go,
	// #9602): a reserve takes a mana creature before a land.
	creatureFirst bool
	// filters are the filters newManaKeep set aside, which
	// Config.KeepCountsFilters adds to the sources (keep_mana_filter.go).
	filters []keepSource
	// genericFits is Config.KeepGenericFitsNeed (keep_mana_fit.go): a
	// generic pick prefers, between two as flexible, a source that makes
	// no more than the mana still needed.
	genericFits bool
	// noSpill is Config.KeepReserveNoSpill: payWith gives back a generic
	// pick the reserve does not need (#9907).
	noSpill bool
	// keepsHeld is Config.ReserveKeepsHeldCard, and casting the spell
	// being paid (keep_mana_held_spare.go, #9978).
	keepsHeld bool
	casting   string
}

// newManaKeep reads the bot's untapped sources and the cards in hand
// worth keeping mana for. Nil when there is no source to price.
func (st *state) newManaKeep(mm manaModel) *manaKeep {
	k := &manaKeep{reserves: map[string]map[string]float64{}}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || c.Tapped || (isCreature(c) && c.ActivationSick()) {
			continue
		}
		src, ok := manaSourceOf(c, mm)
		if !ok || len(src.units) == 0 {
			continue
		}
		if src.input > 0 {
			// #9941: a filter waits for Config.KeepCountsFilters.
			if f, ok := filterSource(c.InstanceID, src); ok {
				k.filters = append(k.filters, f)
			}
			continue
		}
		var any manaUnit
		for _, u := range src.units {
			any |= u & manaAny
		}
		ks := keepSource{id: c.InstanceID, units: src.units, colours: bits.OnesCount32(uint32(any))}
		own := keepOwnStep * float64(len(k.sources))
		switch {
		case isCreature(c):
			if !hasRestrictedManaRow(c) {
				ks.base = keepManaCreature - own
				ks.creature = true
			}
		case hasNonManaAbility(c):
			ks.base = keepUtilitySource - own
		}
		k.sources = append(k.sources, ks)
	}
	if len(k.sources) == 0 {
		return nil
	}
	ownMain := st.myTurn && st.sorcerySpeed
	if st.seat != nil {
		for i := range st.seat.Hand.Cards {
			c := &st.seat.Hand.Cards[i]
			if c.ManaCost == "" || isLand(c) {
				continue
			}
			instant := isType(c, "instant") || hasKeyword(c, "flash")
			if (!instant && !ownMain) || hasManalessAlternative(c) {
				continue
			}
			cost := st.heldManaCost(c)
			if cost.total() == 0 {
				continue
			}
			k.held = append(k.held, keepHeld{id: c.InstanceID, cost: cost, instant: instant, alts: st.heldAltCosts(c, cost)})
		}
	}
	// Instants before the rest, and cheapest first within each.
	sort.SliceStable(k.held, func(i, j int) bool {
		if k.held[i].instant != k.held[j].instant {
			return k.held[i].instant
		}
		return k.held[i].cost.total() < k.held[j].cost.total()
	})
	return k
}

// price is what keeping source `src` untapped is worth for a cast of
// `spell` charging `mana`: its own worth or its place in a reserve,
// whichever is more.
func (k *manaKeep) price(spell, mana, src string) float64 {
	if k.landsPay[spell] && k.nonland[src] {
		return keepRefundPrice
	}
	key := spell + mana
	r, ok := k.reserves[key]
	if !ok {
		r = k.reserve(spell, parseManaCost(mana, 0))
		k.reserves[key] = r
	}
	v := r[src]
	for i := range k.sources {
		if k.sources[i].id == src && k.sources[i].base > v {
			v = k.sources[i].base
		}
	}
	return v
}

// reserve is the price of each source held back for the cards in hand
// other than `spell`, in the order the file comment gives. A card is
// reserved for only when the sources left after its reserve still pay
// `cast`, the spell's own mana: a reserve the cast cannot spare is one
// the enumerator would refuse whole, and would take every price its
// sources had of their own with it.
func (k *manaKeep) reserve(spell string, cast manaCost) map[string]float64 {
	out := map[string]float64{}
	taken := map[int]bool{}
	k.casting = spell
	step := 0.0
	var castColours manaUnit
	for _, sym := range cast.colored {
		castColours |= sym & manaAny
	}
	// #8821 (plan_keep.go): the members of the turn plan after `spell`.
	planned := k.reservePlanned(cast, castColours, taken, out)
	// #8120 (keep_mana_rock.go): a rock keeps what it ramps into first.
	var ramped map[string]bool
	if len(planned) == 0 {
		ramped = k.reserveRampTargets(spell, cast, castColours, taken, out)
	}
	for _, h := range k.held {
		if h.id == spell || ramped[h.id] || planned[h.id] {
			continue
		}
		pick, ok := k.sparePickAlt(h, cast, castColours, taken)
		if !ok {
			continue
		}
		v := keepNextPrice - step
		if h.instant {
			v = keepHeldPrice - step
		}
		for _, p := range pick {
			taken[p.idx] = true
			out[k.sources[p.idx].id] = v
		}
		step += keepHeldStep
	}
	return out
}

// sparePickFirst is the sources a reserve for `cost` takes from those not
// yet taken, when the ones left after it still pay `cast`. sparePick
// (keep_mana_held_spare.go) may then trade it for one that leaves a held
// card payable. Its picks prefer
// a creature or a utility source between two as flexible; when that
// starves the cast, once more preferring the plain one (Strip Mine
// before Sol Ring for Beast Within's {2} left Three Visits a single
// land).
func (k *manaKeep) sparePickFirst(cost, cast manaCost, castColours manaUnit, taken map[int]bool) ([]keepPick, bool) {
	// #9602: first a pick that takes the mana creatures (keep_mana_creature.go).
	if pick, ok := k.creaturePick(cost, cast, castColours, taken); ok {
		return pick, true
	}
	for _, valuable := range []bool{true, false} {
		pick, ok := k.payWith(cost, taken, castColours, valuable)
		if !ok {
			return nil, false
		}
		after := make(map[int]bool, len(taken)+len(pick))
		for i := range taken {
			after[i] = true
		}
		for _, p := range pick {
			after[p.idx] = true
		}
		if _, ok = k.payWith(cast, after, 0, true); ok {
			return pick, true
		}
	}
	return nil, false
}

// keepPick is one source a reserve takes.
type keepPick struct {
	idx int
}

// payWith picks the sources, from those not yet taken, that pay cost:
// each coloured symbol from the least flexible source that makes it, the
// scarcest symbol first, then the generic from the least flexible sources
// left, a source's extra mana counting toward it. Between two as
// flexible, one that makes none of `spare` (the colours the cast being
// paid needs) is taken first, then (with `valuable`) a creature or a
// utility source before a plain one, or (without) the plain one first.
// False when they cannot.
func (k *manaKeep) payWith(cost manaCost, taken map[int]bool, spare manaUnit, valuable bool) ([]keepPick, bool) {
	return k.payWithOrder(cost, taken, spare, valuable, false)
}

// payWithOrder is payWith, with `creatures` ranking a mana creature
// before every other source, above flexibility (#9602).
func (k *manaKeep) payWithOrder(cost manaCost, taken map[int]bool, spare manaUnit, valuable, creatures bool) ([]keepPick, bool) {
	better := func(i, j int) bool {
		a, b := k.sources[i], k.sources[j]
		if creatures && a.creature != b.creature {
			return a.creature
		}
		if a.colours != b.colours {
			return a.colours < b.colours
		}
		if sa, sb := a.makes(spare), b.makes(spare); sa != sb {
			return !sa
		}
		if valuable {
			return a.base > b.base
		}
		return a.base < b.base
	}
	used := map[int]bool{}
	free := func(i int) bool { return !taken[i] && !used[i] }
	payers := func(sym manaUnit) int {
		n := 0
		for i := range k.sources {
			if free(i) && k.sources[i].makes(sym) {
				n++
			}
		}
		return n
	}
	colored := append([]manaUnit(nil), cost.colored...)
	sort.SliceStable(colored, func(i, j int) bool { return payers(colored[i]) < payers(colored[j]) })
	var picks []keepPick
	// leftover is the mana of sources already picked that no symbol has
	// taken yet, unit by unit: a bounce land's {G}{U} that paid a {G}
	// has only its {U} to spare (#10068).
	var leftover []manaUnit
	for _, sym := range colored {
		// A source already picked with mana to spare pays it first.
		if j := unitPaying(leftover, sym); j >= 0 {
			leftover = slices.Delete(leftover, j, j+1)
			continue
		}
		best := -1
		for i := range k.sources {
			if !free(i) || !k.sources[i].makes(sym) || (k.sources[i].feed > 0 && !k.canFeed(i, leftover, free)) {
				continue
			}
			if best < 0 || better(i, best) {
				best = i
			}
		}
		if best < 0 {
			return nil, false
		}
		used[best] = true
		picks = append(picks, keepPick{idx: best})
		if k.sources[best].feed > 0 {
			// #9941 (keep_mana_filter.go): its feeder beside it.
			var fed []keepPick
			fed, leftover = k.feed(best, leftover, free, better)
			for _, f := range fed {
				used[f.idx] = true
			}
			picks = append(picks, fed...)
		}
		units := slices.Clone(k.sources[best].units)
		j := unitPaying(units, sym)
		leftover = append(leftover, slices.Delete(units, j, j+1)...)
	}
	need := cost.generic - len(leftover)
	generic := 0
	for need > 0 {
		generic++
		best := -1
		for i := range k.sources {
			if !free(i) || k.sources[i].feed > 0 {
				continue
			}
			if best < 0 || k.genericBetter(i, best, need, better) {
				best = i
			}
		}
		if best < 0 {
			return nil, false
		}
		used[best] = true
		picks = append(picks, keepPick{idx: best})
		need -= len(k.sources[best].units)
	}
	if k.noSpill && need < 0 {
		picks = k.giveBackSpill(picks, len(picks)-generic, -need)
	}
	return picks, true
}

// giveBackSpill is #9907's Config.KeepReserveNoSpill. The generic picks
// (picks[from:]) take the least flexible source first, whatever it makes,
// so a source that makes two mana taken last can pay one more than the
// cost needs: two Plains and Sol Ring for {3}. A pick whose mana that
// spill covers is given back, the latest first among those that fit, so
// the sources left after the reserve pay for as much as they can.
func (k *manaKeep) giveBackSpill(picks []keepPick, from, spill int) []keepPick {
	for i := len(picks) - 1; i >= from && spill > 0; i-- {
		if n := len(k.sources[picks[i].idx].units); n <= spill {
			spill -= n
			picks = append(picks[:i:i], picks[i+1:]...)
		}
	}
	return picks
}

// unitPaying is the index of the least flexible unit in units that pays
// sym, or -1 when none does.
func unitPaying(units []manaUnit, sym manaUnit) int {
	best := -1
	for i, u := range units {
		if u&sym&manaAny == 0 {
			continue
		}
		if best < 0 || bits.OnesCount32(uint32(u&manaAny)) < bits.OnesCount32(uint32(units[best]&manaAny)) {
			best = i
		}
	}
	return best
}

// makes reports whether any of the source's mana pays sym.
func (s keepSource) makes(sym manaUnit) bool {
	for _, u := range s.units {
		if u&sym&manaAny != 0 {
			return true
		}
	}
	return false
}

// hasRestrictedManaRow reports whether a mana ability of c makes mana
// that only some spells may spend.
func hasRestrictedManaRow(c *protocol.CardView) bool {
	for i := range c.ManaAbilities {
		if len(c.ManaAbilities[i].Restrictions) > 0 {
			return true
		}
	}
	return false
}

// hasManalessAlternative reports whether c offers an alternative cost
// that charges no mana (Flawless Maneuver and Fierce Guardianship with a
// commander out, Force of Negation's pitch): a card that is cast without
// its mana needs none kept for it.
func hasManalessAlternative(c *protocol.CardView) bool {
	for i := range c.AlternativeCosts {
		if c.AlternativeCosts[i].ManaCost == "" {
			return true
		}
	}
	return false
}

// hasNonManaAbility reports whether c has an activated ability that is
// not a mana ability: a use the source loses if it is tapped for mana.
func hasNonManaAbility(c *protocol.CardView) bool {
	return len(c.ActivatedAbilities) > 0
}
