package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// source_counter.go prices the +1/+1 counters an activated row of the
// bot's own puts on its own source, to stay (#5083): Hangarback
// Walker's "{1}, {T}: Put a +1/+1 counter on this creature."
//
// The row declared only what it answers (pump), so it was priced at the
// flat ActivateBase (0.50), less the blocker its tap costs (0.30): 0.20
// on the bot's own turn, under PassThreshold (0.25). It was taken only
// in the end step before the bot's untap, where the tap costs nothing.
// Its purpose now declares the counter (`source_counters: 1`), and
// with Config.PriceSourceCounters on (off by default, see below), each
// counter is worth what the
// evaluation counts a point of power and a point of toughness
// (Weights.Power + Weights.Toughness, 1.45), the price a landfall or
// discard payoff's counter on its source already has. It takes the
// place of ActivateBase, as a declared draw does. The counter Hangarback
// also turns into a Thopter when it dies is left out, so the price is a
// floor.
//
// The tap is priced where it always was (moves.go, tapCreatureCost): a
// blocker, and before combat on the bot's own turn the attack it gives
// up, so a Walker with an attack worth more than the counter attacks.
// On an opponent's turn before blockers are declared the counter is not
// priced and the row keeps the flat price: tapping a creature then
// takes a blocker out of the coming combat, which the flat blocker
// price does not see.
//
// A counter only grows a creature: a source that is not one of the
// bot's creatures on the battlefield is not priced either.
//
// The switch ships OFF. In #5083's arena (thopter-battle, two seats with
// the price against two without, 48 games) the seats with it won 17 of
// 96 seat-games against 31. With it on, the Walker grew before combat on
// the bot's own turn (177 of 185 activations), so it stayed tapped
// through every opponent's turn, where the flat price grows it in the
// end step before the bot's untap for nothing. The blocker price
// (0.30) undercounts a round of blocks against a counter the bot gets
// one window later anyway. `heuristic-sourcecounters` seats it for the
// next measurement.

// sourceCounterValue prices the +1/+1 counters row declares it puts on
// src, false when this Config or the window does not price them.
func (p *Policy) sourceCounterValue(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView, x int) (float64, bool) {
	// #6665 (adapt.go): an adapt row's counters, read off its label.
	if v, ok := p.adaptValue(st, src, row); ok {
		return v, true
	}
	n := 0
	if row != nil && row.Purpose != nil {
		n = row.Purpose.SourceCounters
	}
	// #7010: "Monstrosity X." puts the announced X (CR 701.37a), which
	// no printed amount can declare: Hydra Broodmaster's {X}{X}{G}.
	if n == 0 && p.cfg.PriceMonstrosityX && monstrosityXRow(row) {
		n = x
		if src != nil && src.Monstrous {
			n = 1 // priced idle below, whatever X
		}
	}
	if !p.pricesSourceCounters(row) || src == nil || n <= 0 {
		return 0, false
	}
	if st.bf[src.InstanceID] == nil || src.Controller != st.me || !isCreature(src) || row.SacrificeSelf {
		return 0, false
	}
	// #8679: the row does nothing on a monstrous creature (CR
	// 701.37b) whatever the window, so it is idle before the window
	// check below, which would leave it its flat price.
	if p.cfg.MonstrousIdleEveryWindow && src.Monstrous && monstrosityRow(row) {
		return idleAdapt, true
	}
	if !st.myTurn && blockersStillToCome[st.step] {
		return 0, false
	}
	// #7010: a monstrosity row puts its counters once (CR 701.37a): a
	// creature already monstrous gets none.
	if src.Monstrous && monstrosityRow(row) {
		return idleAdapt, true
	}
	return (st.w.Power + st.w.Toughness) * float64(n), true
}

// monstrosityXRow reports whether row is a "Monstrosity X." row
// (effects.MonstrosityX's label), whose counters are the announced X.
func monstrosityXRow(row *protocol.ActivatedAbilityView) bool {
	return row != nil && strings.HasSuffix(row.Label, "Monstrosity X.")
}

// monstrosityRow reports whether row is a "Monstrosity N." row
// (effects.Monstrosity's label).
func monstrosityRow(row *protocol.ActivatedAbilityView) bool {
	return row != nil && strings.Contains(row.Label, "Monstrosity ")
}

// blockersStillToCome is the set of steps of an opponent's turn in which
// a creature the bot taps is one fewer blocker for that turn's combat.
var blockersStillToCome = map[string]bool{
	"untap":             true,
	"upkeep":            true,
	"draw":              true,
	"precombat_main":    true,
	"begin_combat":      true,
	"declare_attackers": true,
}

// pricesSourceCounters reports whether this Config prices row's counters
// on its source: every such row under PriceSourceCounters, and under
// PriceUntappedSourceCounters (#6809) a row whose cost does not tap its
// source. The arena case against the switch above is a Walker that grew
// before combat and stayed tapped through every opponent's turn; a row
// that does not tap (Bristling Hydra's "Pay {E}{E}{E}: Put a +1/+1
// counter on this creature") gives up no blocker, so the counter it
// puts is the whole of the trade, and such a row is not charged the
// flat tappedBlocker a non-tap row of a creature otherwise pays
// (moves.go). Its energy, mana or other cost is charged as before.
//
// Under PriceSorcerySourceCounters (#6665) a row that may be activated
// only as a sorcery is priced too, tap or not: outlast (Abzan Falconer's
// "{W}, {T}: Put a +1/+1 counter on this creature. Outlast only as a
// sorcery"). The case against the switch is a row that could wait for
// the end step before the bot's untap and tap for free there; a
// sorcery-speed row has no such window, so the flat price only ever
// left it unused (0 of 6 seat-games offered in #6665's sweep). Its tap
// is still charged by tapCreatureCost: before combat the attack it
// gives up, after combat the blocker.
func (p *Policy) pricesSourceCounters(row *protocol.ActivatedAbilityView) bool {
	if row == nil {
		return false
	}
	return p.cfg.PriceSourceCounters || (p.cfg.PriceUntappedSourceCounters && !row.TapCost) ||
		(p.cfg.PriceSorcerySourceCounters && row.SorcerySpeed)
}
