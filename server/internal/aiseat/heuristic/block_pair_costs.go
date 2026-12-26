package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// block_pair_costs.go is Config.BlockPairTradeCosts and
// Config.BlockPairDeathCosts (#8435).
//
// pairBlockValue (block_pair.go, #6701) prices a one-creature block as
// the first half of a double block: the kill, less the creatures the
// attacker's damage takes among the two. The partner's own block, one
// window later, is scored by decideBlock in full, and that also charges
// BlockTradeCosts' card trade (a creature card lost at a comfortable
// total) and BlockDeathTriggers' opposing death triggers. So a pair could be begun at a few hundredths
// and then refused: at 34 life Adeline's Human Warrior token blocked
// Fertilid (6/6) as "double block to kill, with Adeline" (+0.05),
// Adeline's half scored −1.00 under the 1.20 card trade, and the bot
// declared no more. The token died for 6 life it did not need (seed
// 1640004, round 5). Erebor Flamesmith began a pair on Syr Konrad at 12
// life (+9.85) beside Falkenrath Noble, where each death drains 2, and
// its partners refused (seed 1641004, round 8).
//
// pairTradeCost is the card trade (cardTradeCost) the partner's block is
// charged when it completes the pair: the pair's against what blocks once
// first is in. It is charged only when first dies blocking alone, the one
// case in which a partner that refuses leaves first chumping. A first that
// lives alone keeps a block worth its own price whatever the partner does,
// so its pair is priced as before, and the two halves of a pair still tie
// for Config.BlockPairLeadsBest (Weftstalker Ardent and Witty Roastmaster
// on Y'shtola, judged-411bb216-705-s0). A pair whose one death is first
// pays nothing more either: Nelly Borca and Boros Reckoner still kill
// Alandra (judged-43361acf-1019-s1). Zero with the switch off.
func (p *Policy) pairTradeCost(st *state, atk *protocol.CardView, have []*protocol.CardView, first *protocol.CardView, pair []*protocol.CardView, desperate bool) float64 {
	if !p.cfg.BlockPairTradeCosts {
		return 0
	}
	before := append(append(make([]*protocol.CardView, 0, len(have)+1), have...), first)
	if !containsCard(p.blockLosses(st, st.beforeGrowth(atk, before), before), first) {
		return 0
	}
	return p.cardTradeCost(st, atk, pair, before, desperate)
}

// pairDeathAdjust is Config.BlockPairDeathCosts: what the pair's price
// changes by once the opposing death triggers its deaths add are counted
// as decideBlock counts them for a block (block_death_triggers.go). The
// life the pair keeps off the bot is netted of those triggers' loss; a
// pair that nets none is charged the loss itself. saved is the price
// pairBlockValue gave the life the pair keeps off. Zero when the deaths
// add no loss.
func (p *Policy) pairDeathAdjust(st *state, atk *protocol.CardView, have, pair []*protocol.CardView, deaths *deathTriggers, deathLoss, life, through int, pressed, shielded bool, saved func(int) float64) float64 {
	dc := deaths.added(atk, pair, deathLoss)
	if dc <= 0 {
		return 0
	}
	grown := st.beforeGrowth(atk, pair)
	s := connects(grown, have) - connects(grown, pair)
	credited := 0.0
	if s > 0 {
		credited = saved(s)
	}
	if n := netOfDeaths(s, dc, life-through <= 0); n > 0 && !shielded {
		return saved(n) - credited
	}
	if pressed {
		return -p.desperateSaved(st, life, through+dc, dc) - credited
	}
	return -float64(dc)*st.w.MarginalLife(life) - credited
}
