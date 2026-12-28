package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// lasting_fuel.go is Config.FuelReadsLastingBody (#9463, data137): what the
// bot gives up is priced by what it will be next turn, and its commander by
// the recast too.
//
// Seed 13570302, turn 8: Finality had given every creature -4/-4 until end
// of turn, so the bot's commander Ulalek, a 2/5, was at -2/1 as Artisan of
// Kozilek's Annihilator 2 asked for two permanents. The enumerator offers
// the MaxExpansionPerSource first pairs of the bot's own order, cheapest
// first (CostFuelPrice), and that price read the shrunk body and no recast:
// Ulalek was the cheapest permanent the bot owned, so it was in every pair
// offered, and no choice among them could keep it.
//
// With the switch on:
//
//   - a shrink that ends with this turn (CardView.TemporaryPower and
//     TemporaryToughness) is taken back out of the price, in the
//     enumerator's order, an own_permanents pick and a cost's sacrifice. A
//     temporary growth keeps its price: it is worth having this turn.
//   - the bot's own commander is charged its recast (CommanderBonus and the
//     tax, as an outlet and an edict charge it) in the enumerator's order
//     and in a pick that sacrifices.
//
// Both are scaled by the chance the bot keeps the permanent (dyingAnyway),
// so a shrunk creature that is dying this turn anyway is still the first to
// give up.

// shrinkBack is what c regains when this turn's "until end of turn" shrinks
// end: zero with the switch off, for a permanent that is not a creature, and
// for one nothing shrinks.
func (st *state) shrinkBack(cfg Config, c *protocol.CardView) float64 {
	if !cfg.FuelReadsLastingBody || c == nil || !isCreature(c) || c.TemporaryPower >= 0 && c.TemporaryToughness >= 0 {
		return 0
	}
	whole := *c
	whole.Power = max(powerForComparison(c)-min(c.TemporaryPower, 0), 0)
	whole.NegativePower = 0
	whole.Toughness -= min(c.TemporaryToughness, 0)
	return max(st.permanentValue(&whole)-st.permanentValue(c), 0)
}

// recastCharge is what losing c costs beyond its body when c is the bot's
// own commander: the deck's best card, cast again for more.
func (st *state) recastCharge(cfg Config, c *protocol.CardView) float64 {
	if c == nil || !c.IsCommander || c.Owner != st.me || c.Controller != st.me {
		return 0
	}
	return cfg.CommanderBonus + st.w.CommanderTax*float64(1+st.commanderCasts(c.InstanceID))
}

// lastingFuel is what the order of a cost's payments adds to permanent id's
// board value, before doomedFuel scales it by the chance the bot keeps it.
func (p *Policy) lastingFuel(st *state, id string) float64 {
	c := st.bf[id]
	if !p.cfg.FuelReadsLastingBody || c == nil || c.Controller != st.me {
		return 0
	}
	return st.shrinkBack(p.cfg, c) + st.recastCharge(p.cfg, c)
}

// lastingGiveUp is what an own_permanents pick that names c adds to its
// board value. Only a sacrifice sends the commander to be cast again for
// more: one returned to hand is cast from there.
func (p *Policy) lastingGiveUp(st *state, ch *protocol.PendingChoiceView, c *protocol.CardView) float64 {
	if !p.cfg.FuelReadsLastingBody || c == nil || c.Controller != st.me {
		return 0
	}
	v := st.shrinkBack(p.cfg, c)
	if strings.Contains(strings.ToLower(ch.Reason), "sacrifice") {
		v += st.recastCharge(p.cfg, c)
	}
	if v == 0 || p.exiledAnyway(st, c) {
		return 0
	}
	if p.cfg.SacrificeDyingAnyway {
		v *= 1 - p.dyingAnyway(st, c)
	}
	return v
}
