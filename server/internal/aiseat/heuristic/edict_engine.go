package heuristic

import (
	"sort"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// edict_engine.go is Config.PriceEdictEngines (#6696): a counter at an
// opponent's permanent spell that makes the bot sacrifice a creature
// each time one of its caster's creatures dies (Grave Pact, Dictate of
// Erebos) is priced by the creatures it will take from the bot, not by
// the enchantment's body.
//
// In round 9's judged games the bot held a free Force of Negation (Mana
// Drain pitched) while an opponent cast Grave Pact beside Dictate of
// Erebos and Teysa Karlov, with a board of twenty tokens to feed them
// (`judged-048b60bb-2057-s2`). The counter priced Grave Pact as a
// utility enchantment (1.2), under the pitch's reserve of two cards.
//
// The price is the edicts the engine makes over a turn or two:
//
//   - each of its triggered rows that declares a death payoff and an
//     untargeted removal (isEdict) is one edict for each death;
//   - the deaths are the caster's creatures, up to edictDeathCap: the
//     ones that die in a turn or two of combat and sacrifice;
//   - each death triggers once more for every DeathExtraTriggers its
//     caster's permanents declare (Teysa Karlov);
//   - the bot gives up its cheapest creatures first, as it would choose.
//
// It reads the spell's ability_rows, which the stack carries since
// #6696. Off in BaselineConfig and the arena's `heuristic-noedictengines`.

// edictDeathCap is how many of the caster's creatures an edict engine's
// price counts as dying: the ones a turn or two of combat and
// sacrifices take.
const edictDeathCap = 3

// edictEngineCost is what an opponent's permanent spell c, cast by
// caster, costs the bot in creatures through its edict-per-death rows.
// Zero when c has none, the caster has no creature to die or the bot
// has no creature to lose. The bot's own is own_edict_engine.go.
func (st *state) edictEngineCost(c *protocol.CardView, caster string) float64 {
	if c == nil || c.Unimplemented || caster == st.me {
		return 0
	}
	rows := len(edictRows(c))
	if rows == 0 {
		return 0
	}
	fodder, extra := 0, 0
	var mine []float64
	for _, b := range st.bfCards() {
		if b.Unimplemented {
			continue
		}
		if b.Controller == caster {
			extra += deathExtraTriggers(b)
			if isCreature(b) {
				fodder++
			}
		}
		if b.Controller == st.me && isCreature(b) {
			mine = append(mine, st.permanentValue(b))
		}
	}
	sort.Float64s(mine)
	return cheapestFrom(mine, 0, rows*min(fodder, edictDeathCap)*(1+extra))
}

// edictRows is the purposes of c's edict-per-death rows: triggered, a death
// payoff and an untargeted removal (isEdict). None for an unimplemented card.
func edictRows(c *protocol.CardView) []*protocol.PurposeView {
	if c == nil || c.Unimplemented {
		return nil
	}
	var out []*protocol.PurposeView
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if pp := r.Purpose; r.Kind == "triggered" && pp != nil && pp.DeathPayoff && isEdict(pp) {
			out = append(out, pp)
		}
	}
	return out
}

// cheapestFrom is what n edicts take from a seat whose creatures are worth
// vals, cheapest first, once from edicts have taken theirs.
func cheapestFrom(vals []float64, from, n int) float64 {
	var v float64
	for i := from; i < from+n && i < len(vals); i++ {
		v += vals[i]
	}
	return v
}
