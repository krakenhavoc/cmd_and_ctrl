package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// pump_block_kill.go is Config.PumpKillsAfterBlocks (#8583): after
// blocks, a pump on the bot's blocker that makes it kill the attacker it
// blocks is priced as that kill.
//
// combatGrantSave (#6637) prices a pump on a blocker only as the save it
// is, when the blocker would die. A blocker that lives anyway had no
// price for the kill a pump adds, so a 2/4 blocking a 3/3 with Giant
// Growth and {G} open passed (bot199's audit, #8565): the 5/7 kills the
// 3/3, one card for their creature. #8565's BlockPumpKills left such a
// block out of the block price for that reason.
//
// With the switch on, in the declare-blockers step with nothing on the
// stack, a benefit on the bot's creature that blocks an opponent's
// attacker the blockers would not kill, under which they kill it and the
// pumped creature is not among the attacker's losses, is worth the kill
// (tradeKillValue less the attacker's death triggers' cost), and the
// blocker's own value too when it would have died without it. And
// BlockPumpKills prices a lone blocker that lives anyway, with such a
// pump in hand, as killing the attacker less the card.

// pumpBlockKill is what pump on the bot's blocker c is worth as the kill
// of the attacker c blocks. ok is false when it makes no kill.
func (p *Policy) pumpBlockKill(st *state, c *protocol.CardView, pump *protocol.PumpView) (float64, bool) {
	if !p.cfg.PumpKillsAfterBlocks || c == nil || pump == nil || c.Controller != st.me || c.BlockingTarget == "" ||
		len(st.view.StackItems) > 0 || st.step != "declare_blockers" {
		return 0, false
	}
	atk := st.bf[c.BlockingTarget]
	if atk == nil || atk.Controller == st.me {
		return 0, false
	}
	gang := blockersOn(st, atk.InstanceID)
	if len(gang) == 0 || gangKills(atk, gang) {
		return 0, false
	}
	pumped := *c
	pumped.Power += pump.Power
	pumped.Toughness += pump.Toughness
	pumped.Abilities = append(slices.Clone(c.Abilities), pump.Keywords...)
	with := make([]*protocol.CardView, 0, len(gang))
	for _, b := range gang {
		if b.InstanceID == c.InstanceID {
			b = &pumped
		}
		with = append(with, b)
	}
	if !containsCard(with, &pumped) || !gangKills(atk, with) || containsCard(st.losses(atk, with), &pumped) {
		return 0, false
	}
	v := p.tradeKillValue(st, atk) - p.attackerDeathCost(st, atk, true)
	if _, _, dies := combatDeath(st, c); dies {
		v += st.permanentValue(c)
	}
	return v, v > 0
}
