package heuristic

import (
	"fmt"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// rock_before_x.go is #9984's Config.RockBeforeX: an X spell waits for a
// mana rock that makes more mana than it costs, as landBeforeX (#6902)
// has it wait for the land drop.
//
// The enumerator offers a cast with X at the most X the bot's mana pays,
// so the cast spends every source and a rock in hand waits a turn. On
// seed 15401006 (turn 8, dsc-death-toll) the bot cast Old Stickfingers
// for X=2 with Sol Ring on offer: Sol Ring first costs one and makes two,
// so Stickfingers would have been cast for X=3. Sol Ring was never
// offered again that turn and was discarded at cleanup.
//
// With the switch on, in the bot's own main phase with an empty stack,
// when the decision casts a spell with X of 1 or more, the best rock on
// offer is cast instead when it:
//
//   - is a nonland, noncreature permanent that pays only mana and taps
//     (a creature is summoning sick, CR 302.6) and doesn't say it enters
//     tapped;
//   - makes, once on the battlefield, more mana than it costs: enough
//     more to raise X by one or more ({X}{X} needs two);
//   - is paid for from the mana there is now, and the rock and the X
//     spell at the X on offer are paid for together from that mana and
//     the rock's, so a colourless rock never strands the spell's coloured
//     pips;
//   - is priced above the pass threshold.
//
// The X spell is decided again in the next window, with the rock's mana
// counted. The cast stays first when the bigger X is worth less
// (LandBeforeXPricesX's test, biggerXIsWorseBy).
func (p *Policy) rockBeforeX(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.RockBeforeX || !st.sorcerySpeed || d.Index < 0 || d.Index >= len(moves) ||
		moves[d.Index].Kind != legal.KindCast || len(st.generalVals) != len(moves) {
		return d, false
	}
	xm := moves[d.Index]
	xcp := decode[castParams](xm.Params)
	xcard := st.castCard(xcp)
	if xcp.XValue <= 0 || xcard == nil {
		return d, false
	}
	xCost, ok := st.planCastCost(xm, xcard, xcp)
	if !ok {
		return d, false
	}
	xs := max(strings.Count(strings.ToUpper(xcard.ManaCost), "{X}"), 1)
	mm := p.manaModel(st)
	now := st.manaAvailable(mm)
	best, bestGain, bestVal := -1, 0, p.cfg.PassThreshold
	for i := range moves {
		m := moves[i]
		if i == d.Index || m.Kind != legal.KindCast || st.generalVals[i] <= p.cfg.PassThreshold {
			continue
		}
		cp := decode[castParams](m.Params)
		c := st.castCard(cp)
		if c == nil || c.InstanceID == xcard.InstanceID || isLand(c) || isCreature(c) || !isPermanentSpell(c) ||
			entersTappedPermanent(c) || p.castMana(c, cp) <= 0 || !p.costsOnlyManaAndTaps(st, m) {
			continue
		}
		cost, ok := st.planCastCost(m, c, cp)
		if !ok {
			continue
		}
		if _, ok := payMana(now, cost, nil); !ok {
			continue
		}
		made := unitsAdded(now, st.withUntappedLand(c).manaAvailable(mm))
		gain := len(made) - cost.total()
		if gain < xs {
			continue
		}
		// Both costs at once, so the rock's generic isn't paid with a
		// colour the X spell needs. The rock's own mana may pay part of the
		// rock's generic in this sum; payMana(now, cost) above is the check
		// that the rock is paid without it.
		both := manaCost{
			generic: cost.generic + xCost.generic,
			colored: append(append([]manaUnit(nil), cost.colored...), xCost.colored...),
			admits:  xCost.admits,
		}
		if _, ok := payMana(append(append([]manaUnit(nil), now...), made...), both, nil); !ok {
			continue
		}
		if gain < bestGain || (gain == bestGain && st.generalVals[i] <= bestVal) {
			continue
		}
		best, bestGain, bestVal = i, gain, st.generalVals[i]
	}
	if best < 0 || (p.cfg.LandBeforeXPricesX && p.biggerXIsWorseBy(st, xm, bestGain)) {
		return d, false
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("mana rock before the X spell, %d more mana for X (%s) (+%.2f)", bestGain, d.Reason, bestVal)}, true
}

// unitsAdded is the units in after that are not in before, each unit
// matched once: the mana a permanent added to the battlefield makes.
func unitsAdded(before, after []manaUnit) []manaUnit {
	seen := make(map[manaUnit]int, len(before))
	for _, u := range before {
		seen[u]++
	}
	var added []manaUnit
	for _, u := range after {
		if seen[u] > 0 {
			seen[u]--
			continue
		}
		added = append(added, u)
	}
	return added
}
