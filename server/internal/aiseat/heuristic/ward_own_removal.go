package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ward_own_removal.go is Config.WardPaysForRemoval (#7830, data68): a
// ward's confirm on the pick of the bot's own removal is priced by what
// the removal does.
//
// The cast that reached the ward already read it as payable
// (wardUnpayableAfter: life above the ward's N, CastReadsWard). The
// confirm then priced the cost with nothing on the other side: accept
// was 1 + costValue and decline 0.5, and costValue is quadratic near
// death, so below about ten life the bot let its own spell be countered.
// In seed 680408 (round 7) lcc-explorers-of-the-deep, at 6 life, cast
// Commit at Valgavoth, Harrower of Souls ("Ward—Pay 2 life") and then
// declined the 2 life; in seed 680412 (round 11) m3c-graveyard-overdrive,
// at 8, did the same with Infernal Grasp. One decision paid for the
// spell and the next threw it away. Declining loses the card, its mana
// and the removal; accepting loses the cost.
//
// WardPaysToSurvive (ward_survive.go, #7168) is the narrower case where
// the removal also keeps the bot alive this combat; it is asked first.

// wardOwnRemovalValue is the price of a ward confirm's accept branch when
// the ward's source is an opponent's permanent that the bot's own spell
// or ability on the stack targets and declares `remove`: 1 + the cost's
// price + what removing that permanent is worth, against the decline's
// 0.5. ok is false when the rule does not apply, and when the cost would
// be the bot's last life (costValue refuses it).
func (p *Policy) wardOwnRemovalValue(st *state, ch *protocol.PendingChoiceView, cost legal.MoveCost) (float64, string, bool) {
	if !p.cfg.WardPaysForRemoval || ch == nil || !strings.HasPrefix(ch.Reason, "Ward") {
		return 0, "", false
	}
	src := st.bf[ch.Source]
	if src == nil || src.Controller == st.me || !st.myRemovalTargets(src.InstanceID) {
		return 0, "", false
	}
	c, refuse := p.costValue(st, nil, cost)
	if refuse {
		return 0, "", false
	}
	// The removal on the stack is the bot's own, the one the ward would
	// counter, so the pick is priced as though nothing dooms it yet.
	cfg := p.cfg
	cfg.PriceStackDoom = false
	gain := st.cardTargetValue(cfg, src.InstanceID)
	if gain <= 0 {
		return 0, "", false
	}
	return 1 + c + gain, "ward: pay it, the removal it guards is worth more", true
}
