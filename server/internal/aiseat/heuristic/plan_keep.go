package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// plan_keep.go is Config.PlanCastKeepsNext (#8821): the first cast of a
// turn plan is paid from sources that leave the plan's next members
// payable.
//
// ManaKeep is priced before the window's moves exist, so it cannot read
// the plan. It reserves the held instants first and then the hand's next
// spell, whichever that is. In seed 12810301 the plan was "Kinjalli's
// Sunwing → Wayta, Trainer Prodigy" from three Forests, two Mountains and
// two Plains. The reserve kept Courageous Resolve's {2}{W}, which the plan
// did not hold, and Sunwing was paid with both Mountains, so Wayta's
// {R}{G}{W} was out of reach for the turn. #8120 (keep_mana_rock.go)
// closed the gap for a rock cast first, by guessing the card it ramps
// into.
//
// Nothing is guessed here. Once the plan is chosen, its later members, in
// the order it pays for them, are reserved ahead of everything else, the
// members it holds for the end step among them (ADR 0136 §5). The prices
// go back with the decision (aiseat.Decision.KeepPrices) and the runner has
// the enumerator make the same cast again with them. That happens only
// when the sources the chosen move already locks do not pay the later
// members, which is rare. When the sources cannot be split so that the
// cast and a later member are both paid, that member reserves nothing and
// the payment is as it was.

// planKeepPrices is Decision.KeepPrices for decision d of plan: nil unless
// d casts the plan's first member and its payment, as offered, may strand
// a later one.
func (p *Policy) planKeepPrices(in aiseat.Input, d aiseat.Decision, plan []aiseat.PlanMember) map[string]float64 {
	if !p.cfg.KeepManaSources || !p.cfg.PlanCastKeepsNext || len(plan) < 2 || plan[0].Held ||
		d.Index != plan[0].Index || d.Index < 0 || d.Index >= len(in.Moves) || in.Moves[d.Index].Kind != legal.KindCast {
		return nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	st := p.newState(in)
	mm := manaModel{filterLands: p.cfg.PlanFilterLands, triggerMana: p.cfg.PlanTriggerMana}
	first := decode[castParams](in.Moves[d.Index].Params)
	card := st.castCard(first)
	k := st.newManaKeep(mm)
	if k == nil || card == nil {
		return nil
	}
	if p.cfg.KeepCountsFilters {
		k.countFilters() // #9941 (keep_mana_filter.go)
	}
	k.creatureFirst = p.cfg.ReserveTakesCreature
	k.noSpill = p.cfg.KeepReserveNoSpill
	k.genericFits = p.cfg.KeepGenericFitsNeed
	k.keepsHeld = p.cfg.ReserveKeepsHeldCard
	if p.cfg.PlanLandRefunds && st.landRefundSpells()[first.InstanceID] {
		// Its payment is its own: lands, which it untaps (#6767).
		return nil
	}
	cast, ok := st.planCastCost(in.Moves[d.Index], card, first)
	if !ok {
		return nil
	}
	// What the first cast makes once it resolves pays the next member too.
	var made []manaUnit
	mm.tappedRocks = p.cfg.PlanSkipsTappedRockMana
	for _, src := range castAddsMana(card, castPurpose(card, first), mm) {
		if src.input == 0 {
			made = append(made, src.units...)
		}
	}
	for _, m := range plan[1:] {
		if m.Index < 0 || m.Index >= len(in.Moves) {
			return nil
		}
		cp := decode[castParams](in.Moves[m.Index].Params)
		c := st.castCard(cp)
		if c == nil {
			return nil
		}
		cost, ok := st.planCastCost(in.Moves[m.Index], c, cp)
		if !ok {
			return nil
		}
		if len(made) > 0 && len(k.planned) == 0 {
			cost = lessRockMana(cost, made)
		}
		k.planned = append(k.planned, keepHeld{id: cp.InstanceID, cost: cost})
	}
	locked := decode[struct {
		Sources []string `json:"locked_sources"`
	}](in.Moves[d.Index].Params).Sources
	if k.lockedPayPlanned(locked) {
		return nil
	}
	p.orderHeldByWorth(st, k)
	p.keepForcedAttackMana(st, k)
	if p.cfg.RockKeepsRampTarget {
		k.rocks, k.ramps = st.rockRampTargets(mm)
	}
	out := k.reserve(first.InstanceID, cast)
	if !slices.ContainsFunc(k.sources, func(s keepSource) bool { return out[s.id] >= keepRampPrice-keepHeldStep }) {
		return nil // no later member fits beside the cast
	}
	for _, s := range k.sources {
		out[s.id] = max(out[s.id], s.base)
	}
	return out
}

// lockedPayPlanned reports whether the sources in locked alone pay every
// planned member, one after another: then the auto-tapper cannot strand
// one, whatever it pays the cast with.
func (k *manaKeep) lockedPayPlanned(locked []string) bool {
	taken := map[int]bool{}
	for i, s := range k.sources {
		if !slices.Contains(locked, s.id) {
			taken[i] = true
		}
	}
	for _, m := range k.planned {
		pick, ok := k.payWith(m.cost, taken, 0, true)
		if !ok {
			return false
		}
		for _, p := range pick {
			taken[p.idx] = true
		}
	}
	return true
}

// reservePlanned is the reserve's first step for a plan's first cast: each
// later member in turn, whose cost the free sources pay while the cast
// stays payable from the rest. Prices run from keepRampPrice down, above
// every held instant's reserve. It returns the cards reserved.
func (k *manaKeep) reservePlanned(cast manaCost, castColours manaUnit, taken map[int]bool, out map[string]float64) map[string]bool {
	if len(k.planned) == 0 {
		return nil
	}
	reserved := map[string]bool{}
	v := keepRampPrice
	for _, m := range k.planned {
		pick, ok := k.sparePick(m.id, m.cost, cast, castColours, taken)
		if !ok {
			continue
		}
		for _, p := range pick {
			taken[p.idx] = true
			out[k.sources[p.idx].id] = v
		}
		reserved[m.id] = true
		v = max(v-keepHeldStep, keepHeldPrice+keepHeldStep)
	}
	return reserved
}
