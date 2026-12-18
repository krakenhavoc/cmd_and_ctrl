package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// picked_removal.go — #6921: removal that picks its victim without
// targeting, priced at the pick the bot would make.
//
// Council's Judgment ("each player votes for a nonland permanent you
// don't control; exile each permanent with the most votes") names no
// target, so the removal price, which is computed per target, never
// reached it. It sat at the 0.60 cast floor in all 21 windows it was
// offered on #3615 round 13's tables, below a 2/2 and an Equipment, while
// a Kalonian Hydra doubled its way to a kill.
//
// The card now declares the pick (Purpose.PickedRemoval: the class, how
// it removes, who picks, and "you don't control"). With
// Config.PricePickedRemoval a cast is worth, beside its other prices, the
// removal price (cardTargetValue, the price a targeted Swords to
// Plowshares gets, threat and all) of the best permanent it could pick,
// and the bot's own ballot goes to that permanent: an object vote is
// scored by the same removal price (vote.go), so the cast and the vote
// agree, as #6767 has a removal card priced at the pick it would make.
//
// A creature whose own attack doubles its +1/+1 counters (Kalonian
// Hydra) is removed at the size its next attack makes it, with
// Config.RemovalSeesAttackGrowth, so the vote and every other removal
// pick go to the Hydra before it is 8/8, not after it is 16/16.
//
// The other voters are not predicted. The heuristic's bots vote for
// their own most valuable pick and against their own permanents, and
// every permanent tied for the most votes is exiled, so the bot's pick
// is exiled unless two other voters agree on another one.

// pickedRemovalValue is what the cast of `card` removes through its
// declared untargeted pick: the removal price of the best permanent it
// may pick, and that permanent. Zero, nil when the Config or the card
// declares none, or nothing is worth picking.
func (p *Policy) pickedRemovalValue(st *state, card *protocol.CardView) (float64, *protocol.CardView) {
	if !p.cfg.PricePickedRemoval || card == nil || card.Purpose == nil || card.Purpose.PickedRemoval == nil {
		return 0, nil
	}
	r := card.Purpose.PickedRemoval
	best, bestV := (*protocol.CardView)(nil), 0.0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if (r.NotYours || r.By == "vote") && c.Controller == st.me {
			continue
		}
		if !sweepMatches(c, r.Matches) {
			continue
		}
		if v := st.cardTargetValue(p.cfg, c.InstanceID); v > bestV {
			best, bestV = c, v
		}
	}
	return bestV, best
}

// attackGrown is creature c as its own next attack leaves it: with its
// +1/+1 counters doubled when one of its triggered rows fires on its
// attack and doubles them (Kalonian Hydra, #6921). c itself otherwise,
// and for a creature that cannot attack.
func attackGrown(c *protocol.CardView) *protocol.CardView {
	n := c.Counters["+1/+1"]
	if n <= 0 || hasKeyword(c, "defender") {
		return c
	}
	for _, r := range c.AbilityRows {
		if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.Fires == "self_attacks" && r.Purpose.DoublesTeamCounters {
			up := *c
			up.Power += n
			up.Toughness += n
			return &up
		}
	}
	return c
}
