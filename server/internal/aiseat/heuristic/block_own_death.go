package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// block_own_death.go is #7636: a blocker whose own death pays it back.
//
// Config.BlockOwnDeathTokens. blockerLoss took one card (Weights.Hand) off
// a blocker with a dies row, whatever the row makes, though the attack
// side already reads the tokens an attacker dies into (deathPayback,
// #7140). In judged-02de36a7-1645-s1 the bot, with Teysa Karlov out, did
// not block a deathtouch Typhoid Rats with a clamped Wurmcoil Engine: the
// Wurmcoil was charged 11.8 for a death that leaves four 3/3 Wurms. With
// the switch on the row pays the larger of the card and the creature
// tokens it declares (selfDiesTokens), each at TokenLossShare, the share
// the bot is charged when it loses one. A clamp on the blocker
// (clampDeathValue) also draws once more per death_extra_triggers, as the
// dies row itself already did.
//
// Config.BlockCashesCards. Before a next attack that kills, spare tokens
// chump at the desperate price and a card stays home (BlockNextAttack). In
// judged-ef9d7636-1151-s3 the bot took all 15 from three attackers, 28 to
// 13, though the same three swing for 15 again, and kept Common Crook, a
// 2/2 whose death makes a Treasure. A creature card with a dies row counts
// as spare too when, after what its death pays, losing it costs no more
// than losing a token of the same body would. A big body whose row pays
// one card is not, and stays home.

// Config.BlockOwnDeathTokensFull (#7850). TokenLossShare is what losing
// a token costs: it is no card, and the decks that make tokens make
// more. It is not what a token the bot gets is worth on the board, and
// the attack side never took it off an attacker's tokens (deathPayback
// counts them in full). At the share, judged-3b87c178-1365-s2's Wurmcoil
// Engine would not trade with Sun Titan at 29 life: its two 3/3 Wurms
// paid 5.2 of an 11.3 body. With the switch on, the rule is one for both
// sides of a block: the creature tokens a death leaves its controller
// are counted at their full worth. The share still prices a token the
// bot loses, so the Wurms themselves are cheap to block with later.

// ownDeathYield is what one firing of the dies row of the bot's blocker c
// pays: a card, or the creature tokens it makes when they are worth more.
func (p *Policy) ownDeathYield(st *state, c *protocol.CardView) float64 {
	if !p.cfg.BlockOwnDeathTokens {
		return st.w.Hand
	}
	share := p.cfg.TokenLossShare
	if p.cfg.BlockOwnDeathTokensFull {
		share = 1
	}
	return max(st.w.Hand, st.selfDiesTokens(c)*share)
}

// allCashed reports whether every creature in cs is either a spare token
// or a noncommander card whose own death leaves its loss no dearer than a
// token's.
func (p *Policy) allCashed(st *state, cs []*protocol.CardView) bool {
	if !p.cfg.BlockCashesCards || !p.cfg.BlockTradesByCard {
		return false
	}
	for _, c := range cs {
		if c.IsCommander {
			return false
		}
		if !c.IsToken && (!diesRow(c) || p.blockerLoss(st, c) > p.cfg.TokenLossShare*st.w.CombatValue(st.baseCard(c))) {
			return false
		}
	}
	return len(cs) > 0
}
