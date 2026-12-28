package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// attack_outnumber_trade.go is Config.AttackOutnumberTrades (#7851): an
// attacker priced as unblocked because the declared attackers outnumber
// the defender's blockers is still blocked by a trade the defender
// takes.
//
// PriceOutnumberLoss (#4316) let a blocker choose THIS attacker only when
// it kills it and lives. A deathtoucher kills whatever it blocks, so when
// it dies too the block was a trade, and the attacker kept the free
// price. bot62's 6262504 turn 31: Goreclaw (the bot's commander, 8/5
// trample) followed five fliers at a seat with Syr Konrad and Wurmcoil
// Engine untapped, "outnumbers their blockers" (+3.40). Wurmcoil blocked
// it, and both died: the defender kept two 3/3 Wurms and 6 life, and the
// bot paid its commander's tax. In 6262509 turn 34 the wide-swing price
// sent the same Goreclaw at the same Wurmcoil, which it priced at its
// whole body though its death leaves two Wurms.
//
// With the switch on, a blocker that kills the attacker and dies exposes
// it when what the defender gains (the attacker's worth, the
// commander's tax and less what its death pays the bot, as the
// single-attacker price counts it) is more than the blocker's loss to
// its controller; and that loss, in the single-attacker and the
// wide-swing prices, is the blocker's body less what its own death pays
// its controller back (deathPayback, the price the bot's blocks already
// read off an attacker's dies row).

// tradeExposes reports whether blocker b, which kills atk, trades with
// it at a profit to b's controller.
func (p *Policy) tradeExposes(st *state, atk, b *protocol.CardView) bool {
	if !p.cfg.AttackOutnumberTrades {
		return false
	}
	killed := st.w.CombatValue(atk) + p.commanderDeath(st, atk)
	if p.cfg.AttackKeepsBlockers {
		killed = max(st.w.CombatValue(atk), st.permanentValue(atk)) + p.commanderDeath(st, atk)
	}
	killed -= p.attackerDeathValue(st, atk)
	return killed > p.tradedBlockerLoss(st, b, p.defenderBlockerLoss(st, b))
}

// tradedBlockerLoss is loss, what the defender loses when its blocker b
// dies, less what b's own dies row pays it back, never below zero. It is
// loss unchanged with the switch off.
func (p *Policy) tradedBlockerLoss(st *state, b *protocol.CardView, loss float64) float64 {
	if !p.cfg.AttackOutnumberTrades || b == nil || b.Controller == st.me {
		return loss
	}
	return max(loss-p.deathPayback(st, b), 0)
}
