package heuristic

import (
	"math"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_gang_removal.go is Config.BlockGangRemovalRisk (#10154): a gang
// block whose kill needs every member is not a sure kill while the
// attacker's controller can remove one of them after blocks.
//
// trickRisk (block_trade.go, #6797, #9257) charges a blocker that a pump
// on the attacker would kill. Nothing charged the other way a gang fails.
// In seed 3292008 T6 simic-ramp double-blocked Sheoldred, the Apocalypse
// (4/5 deathtouch) with two 4/4 Beasts, "double block to kill" (+1.07,
// then +5.06), into esper-control's 7 cards and 6 open lands: Void Rend
// took one Beast, Sheoldred lived and deathtouch killed the other. Two
// turns later Hero's Downfall did the same to a Noble and Soultrader
// gang on Y'shtola.
//
// With the switch on, a block that completes such a gang is charged a
// share of the worst removal of one member: the attacker's kill it
// loses, plus what the members left lose to the attacker's damage beyond
// what the gang lost without that member. The removed member's own loss
// is not the block's, since its caster could trade the removal for it at
// any time, and a removal spent on a member worth less than a card (a
// token) is a trade the block buys the bot (Weights.Hand less the
// member). It reads only public information: the controller's
// hand count and open mana, and the cards of that hand the bot has seen
// (ADR 0247 §3). The share is the chance that at least one card that
// could be cast now is an instant-speed removal spell,
// 1 − (1 − BlockGangRemovalPerCard)^n, where n is the hand less the cards
// the bot has seen that can't be cast at instant speed with the open
// mana; a hand it knows whole with nothing castable carries no risk. The
// charge waits for a full hand, BlockGangRemovalMinHand such cards, and
// two open mana: both misses were a control seat holding 7 and 8 cards
// with 6 and 4 lands open, while the blind judges took gangs into hands
// of 2 to 5 (judged-128f826f-1545-s0, judged-b8c63973-1578-s2 and three
// more). A gang with a member to spare, and a desperate block, are not
// charged. Off (the baseline and
// `heuristic-without:BlockGangRemovalRisk`) the gang is priced as a sure
// kill, as before.

// gangRemovalMana is the open mana an instant removal needs at the least
// (Void Rend, Hero's Downfall and Go for the Throat all cost two or more).
const gangRemovalMana = 2

// gangRemovalRisk is what removing one member of gang after blocks would
// cost the bot, times gangRemovalShare, when gang kills atk only with
// every member.
func (p *Policy) gangRemovalRisk(st *state, atk *protocol.CardView, gang []*protocol.CardView, desperate bool) float64 {
	if !p.cfg.BlockGangRemovalRisk || desperate || atk == nil || len(gang) < 2 || !gangKills(atk, gang) {
		return 0
	}
	hand := 0
	for _, o := range st.opps {
		if o.ID == atk.Controller {
			hand = o.Hand
		}
	}
	if hand == 0 || st.openManaOf(atk.Controller) < gangRemovalMana {
		return 0
	}
	share := p.gangRemovalShare(st, atk.Controller, hand)
	if share <= 0 {
		return 0
	}
	lostGang, dying := p.blockLossValue(st, atk, gang), p.blockLosses(st, atk, gang)
	kill := p.tradeKillValue(st, atk)
	worst := 0.0
	for i, m := range gang {
		rest := make([]*protocol.CardView, 0, len(gang)-1)
		rest = append(append(rest, gang[:i]...), gang[i+1:]...)
		if gangKills(atk, rest) {
			return 0 // a member to spare: no one removal breaks the kill
		}
		// The removal of m itself is a trade its caster could make at any
		// time, so m's loss is not the block's: what the block adds is
		// the kill it loses and what the rest then take beyond what the
		// gang lost without m. A removal spent on a member worth less
		// than a card (a token) is a trade the block buys the bot.
		without := lostGang
		if containsCard(dying, m) {
			without -= p.blockerLoss(st, m)
		}
		cost := kill + p.blockLossValue(st, atk, rest) - without - max(st.w.Hand-p.blockerLoss(st, m), 0)
		worst = max(worst, cost)
	}
	return share * worst
}

// gangRemovalShare is the chance that seat, holding hand cards, has an
// instant-speed removal it can cast now: each card that might be one is
// at BlockGangRemovalPerCard. A card the bot has seen counts only when it
// can be cast at instant speed with seat's open mana.
func (p *Policy) gangRemovalShare(st *state, seat string, hand int) float64 {
	n := hand
	if pv := st.oneDrawSeat(seat); pv != nil {
		for i := range pv.Hand.Cards {
			c := &pv.Hand.Cards[i]
			if c.KnownByYou && c.Name != "" && (!instantSpeed(c) || !st.knownCostPayable(seat, c.ManaCost)) {
				n--
			}
		}
	}
	if n < p.cfg.BlockGangRemovalMinHand || p.cfg.BlockGangRemovalPerCard <= 0 {
		return 0
	}
	return 1 - math.Pow(1-p.cfg.BlockGangRemovalPerCard, float64(n))
}
