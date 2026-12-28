package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_wary_card.go is Config.BaitHoldsWholeCard (#8720): a card
// counterWary's bait loop holds is held in every cast of it.
//
// The bait loop judges each cast move on its own. A modal spell offers a
// cast per mode and target, so its high-priced variants can be key
// spells that #8142's wait test holds while a low-priced variant of the
// same card falls under counterKeyValue and is cast as the bait. In
// bot222's seed 222214, turn 6, simic-ramp held Ancient Greenwarden
// (+7.40) at a 48% risk and cast Titania's Command at a 3-card graveyard
// (+3.96) as its bait, 2.52 below the same card's best variant (+6.48)
// against the same counter risk.
//
// With the switch on, a card any of whose casts the loop would skip as a
// key spell that would wait is skipped in all its casts, and #8459's
// queue (counter_wary_queue.go) counts each waiting card once, as its
// best-priced cast, so the cast it makes now is that one. Off (the
// baseline and the arena's `heuristic-without:BaitHoldsWholeCard`) each
// cast is judged alone.

// baitHeldCards is the instance ids of the cards counterWary's bait loop
// holds for decision d, a key spell card costing cost at the table's
// risk: those with a cheaper cast that is a key spell the wait test would
// hold. Nil with the switch, or BaitPassesWaitTest, off.
func (p *Policy) baitHeldCards(st *state, moves []legal.Move, d int, card *protocol.CardView, cost int, risk float64) map[string]bool {
	if !p.cfg.BaitHoldsWholeCard || !p.cfg.BaitPassesWaitTest {
		return nil
	}
	vals := st.generalVals
	var held map[string]bool
	for j := range moves {
		if j == d || moves[j].Kind != legal.KindCast || !planEligible(moves[j]) || vals[j] <= p.cfg.PassThreshold {
			continue
		}
		jk, jcp, jcost, key := st.counterKeySpell(moves[j], vals[j])
		if !key || jk.InstanceID == card.InstanceID || held[jk.InstanceID] || jcost >= cost {
			continue
		}
		if p.keyWouldWait(st, jk, p.baitRisk(st, jk, risk), vals[j], jcp.FromZone == "command") {
			if held == nil {
				held = map[string]bool{}
			}
			held[jk.InstanceID] = true
		}
	}
	return held
}
