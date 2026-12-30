package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_trade.go is Config.BlockTradeCosts (#6797): what a block costs
// beyond the bodies, at a total that does not need it.
//
// decideBlock took any block scored above zero, and round 11's blind
// judges (#6723's combat pass) turned down six it took at 28 to 40 life
// for between +0.05 and +1.86: Patron of the Arts into Solemn
// Simulacrum, whose death draws a card; Lion Sash into a 1/1 Human
// token; Yawgmoth into a 3/3 prowess Mentor with blue mana open; Sram
// traded for Loyal Warhound when a Human was free to eat. With the
// switch on:
//
//   - an attacker that is a token is worth TokenLossShare of what
//     killing it is worth, as the bot's own token blocker costs that
//     share (#6611): it is no card, and the decks that make tokens make
//     more;
//   - an attacker with a row that triggers when it dies pays its
//     controller back as it goes: killing it is worth a card less per
//     firing (Weights.Hand, times one plus its controller's
//     death_extra_triggers), never below zero, as blockerLoss prices
//     the bot's own;
//   - a nontoken creature card the bot loses in a block costs
//     BlockCardTradeCost on top of its value when the bot is above
//     BlockCardTradeLife and two or more opponents are alive: a one for
//     one at a comfortable total leaves both players a card down
//     against the seats not in the fight. A creature whose death pays
//     (a dies row) is cashed rather than traded and is exempt;
//   - a blocker that lives through the block by one point of toughness
//     or less, against an attacking player with mana open and a card in
//     hand, risks BlockTrickShare of itself to a pump or a prowess
//     trigger.
//
// A desperate block (BlockChumpLife) pays none of the last two: a
// block that keeps the bot alive is not a trade.

// tradeKillValue is blockKillValue with the token share and the
// attacker's own dies row, capped at what a free save of it costs its
// controller (Config.BlockKillSaves, block_saves.go).
func (p *Policy) tradeKillValue(st *state, atk *protocol.CardView) float64 {
	v := st.sweptNextTurn(atk, p.tradeKillBase(st, atk))
	if c, ok := p.killSaveCap(st, atk); ok {
		v = min(v, c)
	}
	return v
}

// tradeKillBase is tradeKillValue before the save cap.
func (p *Policy) tradeKillBase(st *state, atk *protocol.CardView) float64 {
	if p.cfg.BlockKillReturns && returnsByItself(atk) {
		return 0 // #7637 (block_returns.go)
	}
	if p.cfg.BlockKillReturnsDying && st.returnedAsItDies(atk) {
		return 0 // #8176 (block_returns.go)
	}
	v := p.blockKillValue(st, atk)
	if !p.cfg.BlockTradeCosts || atk == nil {
		return v
	}
	if diesRow(atk) {
		v = max(v-p.deathPayback(st, atk), 0)
	}
	if atk.IsToken && !atk.IsCommander {
		v *= p.cfg.TokenLossShare
	}
	return v
}

// deathExtraOf is how many extra times seat's death triggers fire
// (Teysa Karlov): the sum of its permanents' death_extra_triggers.
func (st *state) deathExtraOf(seat string) int {
	n := 0
	for _, c := range st.bfCards() {
		if c.Controller == seat && !c.Unimplemented {
			n += deathExtraTriggers(c)
		}
	}
	return n
}

// cardTradeCost is what the nontoken creature cards a block adds to the
// bot's losses cost beyond their value: BlockCardTradeCost each, when
// the bot is above BlockCardTradeLife with two or more live opponents
// and the block is not desperate.
func (p *Policy) cardTradeCost(st *state, atk *protocol.CardView, gang, have []*protocol.CardView, desperate bool, kept ...*protocol.CardView) float64 {
	if !p.cfg.BlockTradeCosts || desperate || st.myEval == nil || st.myEval.Life <= st.lifeBar(p.cfg.BlockCardTradeLife) {
		return 0
	}
	// #7142 (Config.BlockToxicPoison): nor on the poison track.
	if p.poisonUncomfortable(st) {
		return 0
	}
	live := 0
	for _, o := range st.opps {
		if o.Life > 0 {
			live++
		}
	}
	if live < 2 {
		return 0
	}
	lost, before := p.blockLosses(st, atk, gang), p.blockLosses(st, atk, have)
	// #7141 (Config.BlockLossPaysBack): a card that works from the
	// graveyard is cashed.
	var cashed []*protocol.CardView
	for _, c := range gang {
		if p.cashedInGraveyard(st, c) {
			cashed = append(cashed, c)
		}
	}
	// #7724 (Config.BlockEarthbendReturns): a card that comes back is
	// not traded.
	n := tradedCards(lost, slices.Concat(kept, cashed, p.returningOf(st, lost))) -
		tradedCards(before, slices.Concat(cashed, p.returningOf(st, before)))
	if n <= 0 {
		return 0
	}
	return float64(n) * p.cfg.BlockCardTradeCost
}

// tradedCards counts the nontoken creature cards among lost that have no
// dies row and are not in kept.
func tradedCards(lost, kept []*protocol.CardView) int {
	n := 0
	for _, c := range lost {
		if !c.IsToken && !diesRow(c) && !containsCard(kept, c) {
			n++
		}
	}
	return n
}

// trickRisk is what a pump on the attacker would cost the bot: for each
// blocker the block adds that lives through it by one point of
// toughness or less, BlockTrickShare of what losing it costs, when the
// attacker's controller has mana open and a card in hand.
func (p *Policy) trickRisk(st *state, atk *protocol.CardView, gang, adding []*protocol.CardView, desperate bool) float64 {
	if !p.cfg.BlockTradeCosts || desperate || atk == nil || p.cfg.BlockTrickShare <= 0 {
		return 0
	}
	hand := 0
	for _, o := range st.opps {
		if o.ID == atk.Controller {
			hand = o.Hand
		}
	}
	if hand == 0 || st.openManaOf(atk.Controller) == 0 {
		return 0
	}
	// #9257 (Config.BlockTrickReadsSeenHand): the cards of
	// that hand the bot has seen (block_seen_trick.go).
	window, share, ok := p.seenTrickWindow(st, atk.Controller)
	if ok && !p.seenPumpReady(st, atk.Controller) {
		// #9626 (Config.BlockTrickSeen, block_trick_seen.go): a hand with
		// no pump the bot has seen is read from the tricks the attacker's
		// controller has shown. A seen pump is knowledge, and keeps #9257's
		// window and share.
		share = p.blockTrickShare(st, atk, hand)
	}
	if !ok || share <= 0 {
		return 0
	}
	lost := p.blockLosses(st, atk, gang)
	dmg := p.grantDamage(atk) // #8564: both of a double striker's hits
	v := 0.0
	for _, b := range adding {
		if containsCard(lost, b) {
			continue
		}
		if k := lethalFrom(atk, b); k > 0 && dmg > 0 && k-dmg <= window {
			v += share * p.blockerLoss(st, b)
		}
	}
	return v
}

// containsCard reports whether cs holds c (by instance).
func containsCard(cs []*protocol.CardView, c *protocol.CardView) bool {
	for _, x := range cs {
		if x.InstanceID == c.InstanceID {
			return true
		}
	}
	return false
}
