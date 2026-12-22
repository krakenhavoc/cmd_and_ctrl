package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// precon_rows.go is Config.PricePreconRows (#7081): two effects the precon
// sweeps found at a flat price.
//
//   - An Aura's "exile enchanted creature" (Purpose.ExilesHost: Redemption
//     Arc) names no target, so nothing said what it removes. It is worth
//     the creature the Aura is on.
//   - "You may put a land card from your hand onto the battlefield"
//     (Purpose.LandsFromHand: Growth Spiral) is a land only to a hand that
//     has one left after this turn's land drop.

// hostExileValue prices row, an activated row of the Aura src that exiles
// the creature it is on. A creature goaded by the bot is left alone while
// two opponents live, because it attacks one of them each combat (CR
// 701.15b); with one opponent left it can only attack the bot.
func (p *Policy) hostExileValue(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView) (float64, string, bool) {
	if !p.cfg.PricePreconRows || row == nil || row.Purpose == nil || !row.Purpose.ExilesHost || src.AttachedTo == nil {
		return 0, "", false
	}
	host := st.bf[src.AttachedTo.ID]
	if host == nil {
		return 0, "exile enchanted creature: it is not there", true
	}
	if host.Controller == st.me && !st.passesAway(host) {
		return 0, "exile enchanted creature: it is the bot's own", true
	}
	if goadedBy(host, st.me) && len(st.opps) > 1 {
		return 0, "exile enchanted creature: goaded, it attacks another opponent", true
	}
	return st.cardTargetValue(p.cfg, host.InstanceID), "exile enchanted creature: " + host.Name, true
}

// goadedBy reports whether seat's goad is on c.
func goadedBy(c *protocol.CardView, seat string) bool {
	if c.GoadedBy == seat {
		return true
	}
	for _, g := range c.Goaders {
		if g == seat {
			return true
		}
	}
	return false
}

// handLands lowers the lands ps puts from the hand to the ones the hand
// has to spare: its lands other than self, less one for each land drop the
// bot has left this turn.
func (st *state) handLands(cfg Config, ps *purposeSet, self *protocol.CardView) {
	if !cfg.PricePreconRows || ps.landsFromHand == 0 {
		return
	}
	spare := 0
	hand := st.seatHand()
	for i := range hand {
		if isLand(&hand[i]) && (self == nil || hand[i].InstanceID != self.InstanceID) {
			spare++
		}
	}
	if st.myTurn && st.seat != nil {
		spare -= max(0, st.seat.LandDropsPerTurn-st.seat.LandsPlayedThisTurn)
	}
	over := max(0, ps.landsFromHand-max(0, spare))
	ps.lands -= over
	ps.landsFromHand -= over
	ps.landsUntapped = max(0, ps.landsUntapped-min(over, ps.landsFromHandUntapped))
}
