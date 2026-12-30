package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// spare_mana.go prices a SPARE mana rock given up to pay a cost (#5085):
// a source whose mana the bot no longer needs to cast what it holds.
//
// A rock on the battlefield is priced by the mana it makes (ADR 0126 §2,
// Weights.ManaSource: 1.00 untapped), and a sacrifice costs a permanent's
// board value, so Mind Stone's "{1}, {T}, Sacrifice Mind Stone: Draw a
// card" was a card (Weights.Hand, 1.20) less the rock (1.00): 0.20,
// under PassThreshold (0.25) in every window. In #4991's thopter-battle
// arena it was offered about 6,000 times in 16 games and never taken.
// That price is right early, when the rock's mana is what stands between
// the bot and its hand, and wrong late: the seventh mana source of a bot
// holding nothing it cannot already cast is worth less than a card.
//
// With Config.PriceSpareManaSources on, a mana rock sacrificed to pay a
// cost is spare when the mana the bot's other sources make, leaving out
// every permanent the cost gives up, still covers both what its hand and
// commander want (manaWant, ramp's deficit) and Config.SpareManaKeep. A
// spare rock costs Config.SpareManaSourceCost (0.50), what is left of a
// source the bot has no cast for: the odd activation or commander tax it
// might still pay. So Mind Stone nets 0.70 and is cashed in once the bot
// has six sources and nothing in hand it cannot cast, and kept while a
// card in hand still wants its mana.
//
// A rock is a noncreature, nonland permanent with a repeatable mana
// ability (repeatableMana). A land is not one: a land is priced on its
// own terms and its sacrifice is landfall.go's business. A mana creature
// is not one either: its body is a blocker whatever its mana is worth.
// A commander is never spare.

// spareManaSource reports whether c, one of the permanents a cost gives
// up (`paid`, which may leave c out when c is the row's own source), is
// a spare mana rock.
func (p *Policy) spareManaSource(st *state, c *protocol.CardView, paid []string) bool {
	return p.manaRock(st, c) && p.manaIsSpare(st, c, paid)
}

// manaRock reports whether c is a mana rock of the bot's, as this file
// means it, with PriceSpareManaSources on.
func (p *Policy) manaRock(st *state, c *protocol.CardView) bool {
	return p.cfg.PriceSpareManaSources && c != nil && c.Controller == st.me && !c.IsCommander &&
		!isLand(c) && !isCreature(c) && repeatableMana(c) > 0
}

// manaIsSpare reports whether the mana the bot's other sources make,
// leaving out c and every permanent in paid, still covers what its hand
// and commander want and Config.SpareManaKeep: spareManaSource's test,
// for any source of the bot's (#7732 asks it of a mana creature).
func (p *Policy) manaIsSpare(st *state, c *protocol.CardView, paid []string) bool {
	others := st.otherMana(c, paid, p.cfg.SacrificeReadsGrantedMana)
	if p.cfg.SpareRockHandNeed && p.manaRockInHandFirst(st, c, others) {
		return false
	}
	return others >= p.spareManaBar(st) && !p.rockHoldsInstants(st, c, paid)
}

// otherMana is the mana a turn the bot's sources make, leaving out c and
// every permanent in paid. With grants (Config.SacrificeReadsGrantedMana,
// granted_mana.go) a row that c or a permanent in paid grants is left out
// too: it goes with its grantor.
func (st *state) otherMana(c *protocol.CardView, paid []string, grants bool) int {
	gone := func(id string) bool { return id == c.InstanceID || slices.Contains(paid, id) }
	others := 0
	for _, o := range st.bfCards() {
		if o.Controller != st.me || gone(o.InstanceID) {
			continue
		}
		if grants {
			others += repeatableManaWithout(o, gone)
			continue
		}
		others += repeatableMana(o)
	}
	return others
}

// spareManaBar is the mana a turn the bot's other sources must make for a
// source to be spare: what its hand and commander want, and at least
// Config.SpareManaKeep.
func (p *Policy) spareManaBar(st *state) int {
	// #8225: not a card the rock can't make castable for its colours
	// (spare_rock_on_color.go).
	want := st.dearestCastSkipping(nil, p.spareWantSkips(st))
	// #3615 judged26: a card in hand that costs more than RampWantCap
	// still wants the rock (spare_rock_want.go).
	if !p.cfg.SpareRockFullWant {
		want = min(want, p.cfg.RampWantCap)
	}
	// #7276: the hand's two dearest cards want the rock too
	// (spare_rock_hand.go).
	if p.cfg.SpareRockHandNeed {
		want = max(want, p.spareRockHandWant(st))
	}
	return max(want, p.cfg.SpareManaKeep)
}

// spareManaCost is what a mana rock given up to a cost costs: its whole
// value, or SpareManaSourceCost when it is spare and that is less. A rock
// the bot still wants costs more (wanted_rock.go).
func (p *Policy) spareManaCost(st *state, c *protocol.CardView, paid []string, full float64) float64 {
	if p.spareManaSource(st, c, paid) {
		return min(full, p.cfg.SpareManaSourceCost)
	}
	return p.wantedRockCost(st, c, paid, full)
}
