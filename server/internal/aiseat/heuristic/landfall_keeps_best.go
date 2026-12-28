package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// landfall_keeps_best.go is Config.LandfallPayoffKeepsBestCast (#9041,
// bot244): a landfall payoff does not go before the land drop
// when casting it first leaves the best-priced cast on offer unpayable
// this turn, where the land first would have paid for it.
//
// LandfallPayoffBySpend (#6765) lets the payoff go first whenever the
// turn still spends as much mana after it, but the spend search counts
// mana value, not which cards it buys. In bot244's seed 24400000
// (simic-ramp, jund-landfall, otc-desert-bloom and m3c-tricky-terrain,
// game b7b86c61) turn 3, Lord Windgrace's seat had five sources and a
// Mountain in hand, with Lord Windgrace (+7.50) castable from the command
// zone and Druid Class (+2.21) in hand. Druid Class first spent six with
// Deadly Rollick, the same six as Windgrace with the land first, so
// Druid Class went down for the Mountain's one life, four mana were
// left, and the commander stayed home that turn.
//
// payoffCrowdsOut reports whether the best-priced cast on offer, priced
// above the payoff i, is payable from the turn's mana with the land played
// first (the land's mana if it enters untapped, and the board's landfall
// mana) but not from what is left after the payoff is cast first (with
// the payoff's own landfall mana). Mana is read in land_spend.go's model.
func (p *Policy) payoffCrowdsOut(st *state, moves []legal.Move, i int, land *protocol.CardView, untapped bool) bool {
	if !p.cfg.LandfallPayoffKeepsBestCast || st.seat == nil {
		return false
	}
	top := -1
	for j := range moves {
		if j == i || moves[j].Kind != legal.KindCast || st.generalVals[j] <= st.generalVals[i] {
			continue
		}
		if top < 0 || st.generalVals[j] > st.generalVals[top] {
			top = j
		}
	}
	if top < 0 {
		return false
	}
	topCost, ok := p.landfallMoveCost(st, moves[top])
	if !ok {
		return false
	}
	payCost, ok := p.landfallMoveCost(st, moves[i])
	if !ok {
		return false
	}
	payoff := st.castSource(decode[castParams](moves[i].Params).InstanceID)
	if payoff == nil {
		return false
	}
	mm := p.landSpendModel(st)
	after := st.manaAvailable(mm)
	if untapped {
		after = st.withUntappedLand(land).manaAvailable(mm)
	}
	after = withAnyMana(after, st.boardLandfallMana(p.cfg))
	if _, ok := payMana(append([]manaUnit(nil), after...), topCost, nil); !ok {
		// The land first does not pay for it either.
		return false
	}
	rest, ok := payMana(append([]manaUnit(nil), after...), payCost, nil)
	if !ok {
		return false
	}
	rest = withAnyMana(rest, ownLandfallMana(payoff)*st.landfallTriggers(p.cfg))
	_, ok = payMana(rest, topCost, nil)
	return !ok
}

// landfallMoveCost is a cast move's mana cost as the turn plan reads it,
// commander tax included.
func (p *Policy) landfallMoveCost(st *state, m legal.Move) (manaCost, bool) {
	cp := decode[castParams](m.Params)
	c := st.castSource(cp.InstanceID)
	if c == nil {
		return manaCost{}, false
	}
	return st.planCastCost(m, c, cp)
}
