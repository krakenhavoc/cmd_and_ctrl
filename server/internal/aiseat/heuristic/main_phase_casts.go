package heuristic

import (
	"fmt"
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// main_phase_casts.go is #7616: casts the bot's own main phase passed on
// although waiting gained nothing. Each hold rule stands on a premise, and
// each switch here is a case where that premise is false:
//
//   - Config.BodyBeforeFlash: a flash creature is held because its mana
//     has no other use this turn. A creature without flash, worth about as
//     much, is that use: it blocks through the opponents' turns, and the
//     flash card can still be held on a later turn.
//   - Config.HoldOnLastingMana: held mana is still there in the end step
//     before the bot's turn (CR 502.3). Mana in the pool is not (CR 500.5).
//   - Config.RemovalPastCounter: held removal loses nothing by waiting. It
//     does when the pick's controller has a counter ability on the
//     battlefield that it can't pay for now and can after it untaps.
//   - Config.FreeCastFirst: a cast under PassThreshold waits for the
//     leftover window because it might spend mana something else wants. A
//     cast that costs no mana spends none.
//   - Config.DelveIsLeftover (windows.go): a cast that costs more than mana
//     keeps the normal bar in the leftover window. Delve's exiles are
//     already in the price (fuelValue).

// mainPhaseCast replaces the decision d, a cast or a pass that a hold rule
// turns into a pass, with a cast that hold has no reason to stop. It runs
// before holdUp, which still weighs the cast against a held answer.
func (p *Policy) mainPhaseCast(st *state, moves []legal.Move, d aiseat.Decision, plan []aiseat.PlanMember) (aiseat.Decision, bool) {
	if !st.sorcerySpeed || len(st.generalVals) != len(moves) || d.Index < 0 || d.Index >= len(moves) {
		return d, false
	}
	if d2, ok := p.removalPastCounter(st, moves, d); ok {
		return d2, true
	}
	return p.bodyBeforeFlash(st, moves, d, plan)
}

// bodyBeforeFlash is Config.BodyBeforeFlash: when flashToEndStep would
// hold the decision d, the line's only cast, the creature cast to make in
// its place, at most PassThreshold cheaper.
func (p *Policy) bodyBeforeFlash(st *state, moves []legal.Move, d aiseat.Decision, plan []aiseat.PlanMember) (aiseat.Decision, bool) {
	if !p.cfg.BodyBeforeFlash {
		return d, false
	}
	if _, held := p.flashToEndStep(st, moves, d, plan); !held {
		return d, false
	}
	vals := st.generalVals
	best := -1
	for i, m := range moves {
		if vals[i] <= p.cfg.PassThreshold || vals[i] < vals[d.Index]-p.cfg.PassThreshold ||
			best >= 0 && vals[i] <= vals[best] || !planEligible(m) || p.instantSpeed(st, m) || p.holdsNinja(st, m) {
			continue
		}
		cp := decode[castParams](m.Params)
		if c := castFaceOf(st.castSource(cp.InstanceID), cp.Face); c != nil && isCreature(c) {
			best = i
		}
	}
	if best < 0 {
		return d, false
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("a creature now (+%.2f), the flash card later: %s (%s)",
		vals[best], moves[d.Index].Label, d.Reason)}, true
}

// removalPastCounter is Config.RemovalPastCounter: when d passes only
// because removal is held for an opponent's turn, the cast of that removal
// at its best pick, if the pick's controller has a counter ability it
// can't use now.
func (p *Policy) removalPastCounter(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.RemovalPastCounter || moves[d.Index].Kind != legal.KindPass || !heldPass(moves, d) {
		return d, false
	}
	vals := st.generalVals
	best := -1
	for i, m := range moves {
		if vals[i] > p.cfg.PassThreshold && (best < 0 || vals[i] > vals[best]) && p.holdsRemoval(st, m) {
			best = i
		}
	}
	if best < 0 || p.keepsAnswer(st, moves[best]) || p.keepsCounter(st, moves[best]) {
		return d, false
	}
	ts := decode[castParams](moves[best].Params).Targets
	if len(ts) != 1 {
		return d, false
	}
	pick := st.bf[ts[0].ID]
	if pick == nil {
		return d, false
	}
	counter := st.idleCounter(pick.Controller)
	if counter == nil {
		return d, false
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("removal while %s can't be paid for (+%.2f)", counter.Name, vals[best])}, true
}

// idleCounter is a permanent of seat's with an ability that counters a
// spell, when seat can use none of its counter abilities now: the mana is
// not open, or the ability taps a tapped permanent.
func (st *state) idleCounter(seat string) *protocol.CardView {
	var idle *protocol.CardView
	open := st.openManaOf(seat)
	for i := range st.view.Seats {
		if s := &st.view.Seats[i]; s.ID == seat {
			open += protocol.ManaPoolTotal(s.ManaPool)
		}
	}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != seat {
			continue
		}
		for j := range c.ActivatedAbilities {
			row := &c.ActivatedAbilities[j]
			if row.TargetMode != "stack_item" && row.TargetMode != "stack_spell" ||
				!strings.Contains(strings.ToLower(row.Label), "counter target") {
				continue
			}
			cost := row.ManaCost
			if row.ChargedManaCost != nil {
				cost = *row.ChargedManaCost
			}
			if open >= manaValue(cost, 0) && !(row.TapCost && c.Tapped) {
				return nil
			}
			idle = c
		}
	}
	return idle
}

// floating reports whether the bot has mana in its pool.
func (st *state) floating() bool {
	return st.seat != nil && protocol.ManaPoolTotal(st.seat.ManaPool) > 0
}

// lastingMana is manaAvailable without the mana pool, which empties as the
// step ends (CR 500.5): what a card held for a later step can be paid with.
func (p *Policy) lastingMana(st *state) []manaUnit {
	mm := p.manaModel(st)
	if !st.floating() {
		return st.manaAvailable(mm)
	}
	seat := *st.seat
	seat.ManaPool = nil
	pool := st.seat
	st.seat = &seat
	units := st.manaAvailable(mm)
	st.seat = pool
	return units
}

// holdLosesMana reports whether a card of this cost can't be held
// (Config.HoldOnLastingMana): it needs the mana in the pool.
func (p *Policy) holdLosesMana(st *state, cost manaCost) bool {
	return p.cfg.HoldOnLastingMana && st.floating() && !canPay(p.lastingMana(st), cost)
}

// castLosesMana is holdLosesMana for cast m.
func (p *Policy) castLosesMana(st *state, m legal.Move) bool {
	if !p.cfg.HoldOnLastingMana || !st.floating() {
		return false
	}
	cp := decode[castParams](m.Params)
	card := castFaceOf(st.castSource(cp.InstanceID), cp.Face)
	if card == nil {
		return false
	}
	cost, ok := st.planCastCost(m, card, cp)
	return ok && p.holdLosesMana(st, cost)
}

// landWhileFloating reports whether a hold's pass d would empty the bot's
// pool with the land drop unused: the land is played first, and the next
// window decides with its mana beside the pool's.
func (p *Policy) landWhileFloating(st *state, moves []legal.Move, d aiseat.Decision) bool {
	return p.cfg.HoldOnLastingMana && st.floating() && heldPass(moves, d)
}

// freeCastFirst is Config.FreeCastFirst: a permanent spell that costs no
// mana, priced above LeftoverThreshold, goes before an activation or a
// pass. A cast keeps its place, since it may be the payoff the free spell
// should follow, and so does an activation that sweeps the board.
func (p *Policy) freeCastFirst(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	vals := st.generalVals
	if !p.cfg.FreeCastFirst || !p.cfg.LeftoverWindows || !st.sorcerySpeed || len(vals) != len(moves) ||
		d.Index < 0 || d.Index >= len(moves) {
		return d, false
	}
	switch m := moves[d.Index]; m.Kind {
	case legal.KindPass:
	case legal.KindActivate:
		ap := decode[activateParams](m.Params)
		if src := st.bf[ap.SourceCardID]; src != nil {
			if row := activatedRow(src, ap.AbilityIndex); row != nil && row.Purpose != nil && row.Purpose.Sweep != nil {
				return d, false
			}
		}
	default:
		return d, false
	}
	best := -1
	for i, m := range moves {
		if vals[i] > p.cfg.LeftoverThreshold && (best < 0 || vals[i] > vals[best]) && p.isFreePermanent(st, m) {
			best = i
		}
	}
	if best < 0 {
		return d, false
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("costs no mana (+%.2f), then: %s", vals[best], d.Reason)}, true
}

// isFreePermanent reports whether m casts a permanent spell at sorcery
// speed for no mana and no other cost. A printed {X} is not free: it is
// worth casting for more later.
func (p *Policy) isFreePermanent(st *state, m legal.Move) bool {
	if !planEligible(m) || p.instantSpeed(st, m) || p.leftoverSpendsAnswer(st, m) || p.holdsNinja(st, m) {
		return false
	}
	cp := decode[castParams](m.Params)
	card := castFaceOf(st.castSource(cp.InstanceID), cp.Face)
	if card == nil || !isPermanentSpell(card) || slices.Contains(manaSymbols(card.ManaCost), "X") {
		return false
	}
	cost, ok := st.planCastCost(m, card, cp)
	return ok && cost.total() == 0
}
