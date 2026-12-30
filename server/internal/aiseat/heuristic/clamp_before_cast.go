package heuristic

import (
	"fmt"
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// clamp_before_cast.go is judged84's Config.ClampKillBeforeCast: an equip
// that kills its host for the Equipment's draws (Skullclamp, clamp_draws.go)
// goes before a cast the mana still pays for afterwards.
//
// judged-eb4424a4-1119-s3 (seed 8484207, round 7): two lands open, Aftermath
// Analyst {1}{G} in hand, Skullclamp, two 1/1 Insect tokens and Pitiless
// Plunderer on the battlefield. The Analyst (+1.82) outbid the clamp onto an
// Insect (+0.95), and the turn ended with the clamp unused. Equip first:
// the Insect dies, the bot draws two, the Plunderer makes a Treasure, and the
// land left with the Treasure still pays for the Analyst.
//
// The two prices are each move's alone, so the ranking read them as one or
// the other. When a killing equip priced above PassThreshold leaves the
// decision's single cast payable, counting the untapped Treasures the bot's
// own death payoffs make for the host's death (ability_rows[i].death_treasures),
// the equip goes first: the next window offers the cast again, with two more
// cards to choose from. A plan of several casts is left alone (its mana is
// spoken for), and so is a cast the equip's mana would strand.
//
// A death payoff row counts whatever died: the row does not say which
// deaths it reads, so Scion of Opulence's artifact-only Treasure is counted
// for a creature too, as sacrifice.go's deathPayoffRows counts it.

// clampKillBeforeCast returns the killing clamp equip to make before the
// decision's single cast d.
func (p *Policy) clampKillBeforeCast(st *state, moves []legal.Move, d aiseat.Decision, plan []aiseat.PlanMember) (aiseat.Decision, bool) {
	if !p.cfg.ClampKillBeforeCast || !p.cfg.PriceClampDraws || !st.sorcerySpeed || !st.myTurn || len(plan) > 1 ||
		d.Index < 0 || d.Index >= len(moves) || moves[d.Index].Kind != legal.KindCast || len(st.generalVals) != len(moves) {
		return d, false
	}
	castM := moves[d.Index]
	cp := decode[castParams](castM.Params)
	card := st.castSource(cp.InstanceID)
	if card == nil || isLand(card) {
		return d, false
	}
	castCost, ok := st.planCastCost(castM, card, cp)
	if !ok {
		return d, false
	}
	mm := p.manaModel(st)
	units := append(st.manaAvailable(mm), st.oneShotUnits()...)
	best := -1
	for i := range moves {
		m := moves[i]
		if m.Kind != legal.KindActivate || st.generalVals[i] <= p.cfg.PassThreshold || (best >= 0 && st.generalVals[i] <= st.generalVals[best]) {
			continue
		}
		ap := decode[activateParams](m.Params)
		src := st.bf[ap.SourceCardID]
		if _, kills := p.clampDrawValue(st, src, ap); !kills {
			continue
		}
		row := activatedRow(src, ap.AbilityIndex)
		if row == nil {
			continue
		}
		cost := row.ManaCost
		if row.ChargedManaCost != nil {
			cost = *row.ChargedManaCost
		}
		left, ok := payMana(slices.Clone(units), parseManaCost(cost, ap.XValue), nil)
		if !ok {
			continue
		}
		for range st.deathTreasuresFor(equipTarget(st, ap)) {
			left = append(left, treasureMana.units...)
		}
		if _, ok := payMana(left, castCost, nil); !ok {
			continue
		}
		best = i
	}
	if best < 0 {
		return d, false
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("%s before the cast, which it still pays for (+%.2f); %s", moves[best].Label, st.generalVals[best], d.Reason)}, true
}

// deathTreasuresFor is the untapped Treasures the bot's death payoff rows
// make when its creature host dies: every such row on a permanent the bot
// controls, but the host's own when the row reads only another creature's
// death.
func (st *state) deathTreasuresFor(host *protocol.CardView) int {
	if host == nil {
		return 0
	}
	n := 0
	for _, c := range st.bfCards() {
		if c.Controller != st.me || c.Unimplemented {
			continue
		}
		for i := range c.AbilityRows {
			r := &c.AbilityRows[i]
			if r.Kind != "triggered" || r.DeathTreasures <= 0 {
				continue
			}
			if c.InstanceID == host.InstanceID && (r.Purpose == nil || r.Purpose.DeathPayoffOthersOnly) {
				continue
			}
			n += r.DeathTreasures
		}
	}
	if n > 0 && st.artifactsEnterTapped() {
		return 0
	}
	return n
}
