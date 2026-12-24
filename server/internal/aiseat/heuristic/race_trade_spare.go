package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// race_trade_spare.go is Config.RaceDefenderTradesSpares (#7544): the
// race's and the attrition search's model of the defender trades a cheaper
// spare blocker for an ordinary attacker of the bot's too. The owner decided
// on 2026-12-24 that it should.
//
// Config.RaceDefenderTrades (race_trade.go) counts that trade only against
// the bot's commander. So a stolen board's Captivating Crew (3/2) attacked
// into six untapped blockers, a 2/2 token among them, on an attrition line
// that read "0 of mine for 0 of theirs and 12 sure now".
//
// The trade is decideBlock's, asked from the defender's side (spareTrade):
// what the kill is worth, plus the life the block saves at the defender's
// total, less what the blocker costs and what a creature card costs traded
// at a comfortable total. The blocker must also cost less than the kill is
// worth. decideBlock has no such limit: at a low total it trades a Bear for
// a Bear for the life. The race leaves that trade out, because the pinned
// lines of #2400 rest on it.
//
// The defender may decline, so the race has to beat its other answers too
// (otherAnswers): with no such trade, and with no gang. An attrition
// exchange has to be acceptable without the trade as well
// (acceptableUntraded). So the switch refuses races and exchanges and
// allows none that were refused without it.

// spareTrade is the blocker, by index, the defender trades for the
// ordinary attacker a, or -1: the unused one that kills a alone, costs less
// than a is worth, and scores highest above zero as decideBlock scores it.
// through is all the damage still connecting, and left is a's share of it.
// A menace attacker is never blocked by one creature (CR 702.111b), and
// decideBlock blocks a band only to survive.
func (p *Policy) spareTrade(st *state, def *SeatEval, a *protocol.CardView, blockers []*protocol.CardView, used []bool, through, left int) int {
	if hasKeyword(a, "menace") || a.AttackBand != 0 {
		return -1
	}
	desperate := def.Life-through <= st.lifeBar(p.cfg.BlockChumpLife)
	kill := p.tradeKillValue(st, a)
	best, bestVal := -1, 0.0
	for bi, b := range blockers {
		if used[bi] || !couldBlock(st, def.ID, a, b) {
			continue
		}
		alone := []*protocol.CardView{b}
		if !gangKills(a, alone) {
			continue
		}
		loss, card := 0.0, 0.0
		if len(st.losses(a, alone)) > 0 {
			loss = p.blockerLoss(st, b)
			if hasKeyword(a, "deathtouch") {
				loss *= 1.25 // blockLossValue's
			}
			if !desperate {
				card = p.tradedCardCost(st, def, b)
			}
		}
		if loss >= kill {
			continue
		}
		v := kill - loss - card
		if saved := left - connects(a, alone); desperate {
			v += p.desperateSaved(st, def.Life, through, saved)
		} else {
			v += float64(saved) * st.w.MarginalLife(def.Life)
		}
		if v > bestVal {
			best, bestVal = bi, v
		}
	}
	return best
}

// otherAnswers has e count the answers the defender also has when d, the
// one the model chose, trades a spare blocker or is a gang: d without the
// spare trades, and d without the gang. As with plainAnswer, the race's
// numbers are the worst of them for the bot.
func (p *Policy) otherAnswers(st *state, def *SeatEval, swing, blockers []*protocol.CardView, d defence, e *raceEval) {
	fold := func(other state) {
		o := p.blockToSurvive(&other, def, swing, blockers)
		if !o.turned {
			return // plainAnswer's
		}
		ans := p.answerOf(st, def, swing, o)
		next, crack := st.raceAfter(def, swing, ans)
		if o.through+next < e.now+e.next {
			e.now, e.next, e.ans = o.through, next, ans
		}
		e.crack = max(e.crack, crack)
		e.plain = min(e.plain, o.through)
	}
	if d.sparesTraded {
		other := *st
		other.noSpareTrades = true
		fold(other)
	}
	if d.ganged {
		other := *st
		other.noGang = true
		fold(other)
	}
}

// acceptableUntraded reports whether the exchange e of an attrition line is
// acceptable when the defender declines its spare trades too. A creature
// the defender would lose only by trading is no progress it cannot avoid.
func (p *Policy) acceptableUntraded(st *state, def *SeatEval, swing, blockers []*protocol.CardView, e raceEval, recast bool) bool {
	if !e.d.sparesTraded {
		return true
	}
	other := *st
	other.noSpareTrades = true
	kept := p.raceNumbers(&other, def, swing, blockers)
	return other.exchangeOf(def, kept, p.outcomeOf(&other, def, kept, recast)).acceptable(&other)
}
