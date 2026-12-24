package heuristic

import (
	"sort"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// race_trade.go is #7544: what a block that trades does to the race and
// the attrition search.
//
// blockToSurvive (race.go), their model of the defender, blocked where
// the blocker lives, chumped to survive, and joined a block to kill. It
// never traded: Tower Winder (1/1 reach, deathtouch) was left spare in
// front of Olivia, Opulent Outlaw (5/5 flying, the bot's commander), and
// the attrition line read "0 of mine for 0 of theirs and 5 sure now".
// decideBlock makes that block.
//
// Config.RaceDefenderTrades: once the model has made its other blocks,
// a commander of the bot's still unblocked is blocked by the cheapest
// spare blocker that kills it alone and is worth less than its body
// (tradeUp). Any other attacker is Config.RaceDefenderTradesSpares's
// (race_trade_spare.go).
//
// Config.AttritionPricesCommander: seeing the trade was not enough. An
// exchange was judged by counting creatures, and a commander cast again
// (#2474) was not counted, so "Olivia for Tower Winder" was "0 of mine (1
// cast again) for 1 of theirs". An exchange in which the bot's commander
// dies to blockers worth less, together, than it is, is refused
// (commanderForLess), and a search left with nothing looks again with the
// commander home. Commander for commander is not refused: both are cast
// again, which is #2474's trade.

// attackerWorth is what the defender gains by killing attacker a, the
// way attackValue counts it: the larger of its body and its board value,
// and for a commander the tax its next cast pays (CR 903.8), one
// Weights.CommanderTax for this death and one for each cast already
// made, as sacrificeLoss prices the bot's own.
func (st *state) attackerWorth(a *protocol.CardView) float64 {
	v := max(st.w.CombatValue(a), st.permanentValue(a))
	if a.IsCommander {
		v += st.w.CommanderTax * float64(1+st.commanderCastsOf(a))
	}
	return v
}

// tradeBlockCost is what def loses when b dies blocking, as decideBlock
// counts it: a token's reduced body (defenderBlockerLoss), a card's body
// or board value, the larger, and what decideBlock charges a creature card
// traded at a comfortable life total in a game of three or more
// (cardTradeCost, #6797).
func (p *Policy) tradeBlockCost(st *state, def *SeatEval, b *protocol.CardView) float64 {
	v := p.defenderBlockerLoss(st, b)
	if !b.IsToken {
		v = max(v, st.permanentValue(b))
	}
	return v + p.tradedCardCost(st, def, b)
}

// tradedCardCost is what decideBlock charges def's creature card b traded
// at a comfortable life total in a game of three or more (cardTradeCost,
// #6797).
func (p *Policy) tradedCardCost(st *state, def *SeatEval, b *protocol.CardView) float64 {
	if !p.cfg.BlockTradeCosts || b.IsToken || diesRow(b) || def.Life <= st.lifeBar(p.cfg.BlockCardTradeLife) {
		return 0
	}
	for _, o := range st.opps {
		if o.ID != def.ID && o.Life > 0 {
			return p.cfg.BlockCardTradeCost
		}
	}
	return 0
}

// byWorth is the attackers' indexes, the one the defender most wants
// dead first; stable, as byPower is.
func (st *state) byWorth(attackers []*protocol.CardView) []int {
	worth := make([]float64, len(attackers))
	order := make([]int, len(attackers))
	for i, a := range attackers {
		worth[i], order[i] = st.attackerWorth(a), i
	}
	sort.SliceStable(order, func(i, j int) bool { return worth[order[i]] > worth[order[j]] })
	return order
}

// tradeUp is the block a trade makes on attacker a: the cheapest unused
// blocker that kills it alone and costs def less than a is worth, or -1.
// A menace attacker is never blocked by one creature (CR 702.111b).
func (p *Policy) tradeUp(st *state, def *SeatEval, a *protocol.CardView, blockers []*protocol.CardView, used []bool) int {
	if hasKeyword(a, "menace") {
		return -1
	}
	best, bestCost := -1, max(st.w.CombatValue(a), st.permanentValue(a))
	for bi, b := range blockers {
		if used[bi] || !couldBlock(st, def.ID, a, b) || !gangKills(a, []*protocol.CardView{b}) {
			continue
		}
		cost := 0.0
		if len(st.losses(a, []*protocol.CardView{b})) > 0 {
			cost = p.tradeBlockCost(st, def, b)
		}
		if cost < bestCost {
			best, bestCost = bi, cost
		}
	}
	return best
}

// plainAnswer has e's pair and crack-back count the defender's answer
// without the blocks that spend a creature for a better one, when that
// leaves it more life after next turn. A trade that is good value takes a
// blocker out of NEXT, so a race that held only against it held only if
// the defender traded.
func (p *Policy) plainAnswer(st *state, def *SeatEval, swing, blockers []*protocol.CardView, e *raceEval) {
	plain := *st
	plain.noTrades = true
	d := p.blockToSurvive(&plain, def, swing, blockers)
	e.plain = d.through
	ans := p.answerOf(st, def, swing, d)
	e.plainD, e.plainDead = d, ans.mineDead
	next, crack := st.raceAfter(def, swing, ans)
	if d.through+next < e.now+e.next {
		e.now, e.next, e.ans = d.through, next, ans
	}
	e.crack = max(e.crack, crack)
}

// commanderForLess is the commander of the bot's that outcome o of an
// exchange loses to blockers worth less than it, or "". The blockers
// are the ones the played answer puts in front of it, joined by the
// spare ones it counts on when those alone don't kill it; what they are
// worth is what the commander's own damage kills among them. A commander
// among those is a commander for a commander (#2474) and is never less.
// A guessed answer names no blocker and is not judged here.
func (p *Policy) commanderForLess(st *state, def *SeatEval, e raceEval, o outcome) string {
	if !p.cfg.AttritionPricesCommander {
		return ""
	}
	free := p.playsFreeAnswer(def, e)
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if !o.mineDead[c.InstanceID] || !c.IsCommander || c.Owner != st.me {
			continue
		}
		gang := e.d.blockedBy[c.InstanceID]
		if free {
			gang = e.freeAns.gangs[c.InstanceID]
		} else if !gangKills(c, gang) {
			gang = append([]*protocol.CardView(nil), gang...)
			for _, b := range e.d.spare {
				if couldBlock(st, def.ID, c, b) {
					gang = append(gang, b)
				}
			}
		}
		if len(gang) == 0 {
			continue
		}
		got, mirror := 0.0, false
		for _, b := range orderedKills(c, gang) {
			mirror = mirror || b.IsCommander
			got += p.defenderBlockerLoss(st, b)
		}
		if !mirror && got < st.attackerWorth(c) {
			return c.InstanceID
		}
	}
	return ""
}

// withoutID is cs less the card id.
func withoutID(cs []*protocol.CardView, id string) []*protocol.CardView {
	out := make([]*protocol.CardView, 0, len(cs))
	for _, c := range cs {
		if c.InstanceID != id {
			out = append(out, c)
		}
	}
	return out
}
