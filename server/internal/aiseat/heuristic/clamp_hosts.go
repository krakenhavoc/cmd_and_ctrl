package heuristic

import (
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// clamp_hosts.go is two rules about where a clamp goes (#7146).
//
// Config.PriceClampHosts prices the first equip onto a creature the clamp
// does not kill. It was flat, ActivateBase plus OwnPermanentTarget,
// whatever the creature, because attach_host.go leaves a grant that lowers
// toughness alone. Every host tied, and TargetOrder's biggest body won: a
// summoning-sick commander over the attacker beside it
// (judged-7a8f723e-1465-s2), the commander over a 2/2 that would draw two
// when it dies (judged-387f4bf0-1478-s3), and a sick commander alone,
// which the clamp only made easier to kill (judged-bebcd802-2528-s2).
// A host is worth what the clamp does on it before the bot's next turn:
//
//   - this turn's attack with the extra power (pumpAttackGain): nothing
//     on a creature that cannot attack;
//   - the cards its death draws, discounted by the toughness it has left:
//     the smaller it is, the likelier it dies. A commander gets none, and is
//     charged the toughness it loses (Satya at 4/4 was in range of an
//     Elspeth). It would draw too, but the bot keeps it alive (CR 903.8
//     taxes the next cast), as clampDrawValue never kills one for the cards.
//
// The best host keeps the flat price and the others fall short of it by
// the difference, as attach_host.go ranks other Equipment. A host the
// clamp does nothing for now is not equipped: the same equip is there next
// turn. While another creature's equip draws now for a price over the bar,
// every surviving host stays under it. ClampKillsFirst says so too, but
// compares with the activation price before its target is added, so a
// killing equip at +0.70 lost to a flat +0.90 (judged-ac3bec77-613-s1).
//
// And such an equip is weighed against an instant's open mana (holdup.go) at
// this turn's attack alone, clampEquipKeeps: the same equip is on offer next
// turn. Two judges held the mana, for Flusterstorm (judged-afd3cf5e-843-s2)
// and for Infernal Grasp (judged-bebcd802-2528-s2).
//
// Config.ClampBodyBySize charges the X/1 a clamp kills for the body that
// is left, not for the mana its card cost. ClampReplacementLoss caps the
// body at a card and its mana value, but Cloud of Faeries' second mana
// bought an enters trigger that is spent, and a 1/1 is what one mana buys.
// The mana part is at most the creature's power, and at least 1
// (judged-7b5279b7-1257-s0, judged-8a0076f9-1085-s3). A mana creature past
// clampManaSources costs clampSpareMana more while the hand holds a card the
// bot can't cast yet: enough to clamp the plain token beside Birds of Paradise
// first (judged-ac3bec77-613-s1), too little to save an elf the bot has
// outgrown (judged-d4e01848-832-s1).
const clampSpareMana = 0.20

// clampAttackGain is this turn's attack with the clamp src on c, less
// without it.
func (p *Policy) clampAttackGain(st *state, src, c *protocol.CardView, drop int) float64 {
	power := 0
	for i := range src.AbilityRows {
		if g := attachPumpRe.FindStringSubmatch(strings.TrimSpace(src.AbilityRows[i].Label)); g != nil && src.AbilityRows[i].Kind == "static" {
			n, _ := strconv.Atoi(g[1])
			power += n
		}
	}
	now, _ := p.pumpAttackGain(st, c, &protocol.PumpView{Power: power, Toughness: -drop})
	return max(now, 0)
}

// clampHostGain is what the clamp src does before the bot's next turn on c,
// a creature of the bot's it does not kill.
func (p *Policy) clampHostGain(st *state, src, c *protocol.CardView, drop, draws int) float64 {
	gain := p.clampAttackGain(st, src, c, drop)
	if !c.IsCommander {
		left := c.Toughness - c.DamageMarked - drop
		gain += max(p.drawsValue(st, float64(draws), nil), 0) / float64(1+left)
	} else {
		gain -= st.w.Toughness * float64(drop)
	}
	return gain
}

// clampHostValue is Config.PriceClampHosts's price of the first equip of
// src onto one of the bot's creatures it does not kill. ok is false when
// the rule does not apply.
func (p *Policy) clampHostValue(st *state, src *protocol.CardView, cp activateParams, bar float64) (float64, bool) {
	if !p.cfg.PriceClampHosts || src == nil || src.Controller != st.me {
		return 0, false
	}
	row := rowAt(src, cp.AbilityIndex)
	if row == nil || !row.Equip {
		return 0, false
	}
	drop, draws, ok := clampRows(src)
	if !ok {
		return 0, false
	}
	if h := st.attach.hostOf(src); h != nil && h.Controller == st.me && isCreature(h) {
		return 0, false
	}
	target := equipTarget(st, cp)
	survives := func(c *protocol.CardView) bool { return c.Toughness-c.DamageMarked > drop }
	if target == nil || target.Controller != st.me || !isCreature(target) || !survives(target) {
		return 0, false
	}
	mine := p.clampHostGain(st, src, target, drop, draws)
	if mine <= 0 {
		return idleEquipMove, true
	}
	var ids []string
	if row.LegalTargets != nil {
		ids = row.LegalTargets.Cards
	}
	best := mine
	for _, c := range st.ownHosts(ids, src.InstanceID) {
		if survives(c) {
			best = max(best, p.clampHostGain(st, src, c, drop, draws))
		}
	}
	v := p.cfg.ActivateBase + p.cfg.OwnPermanentTarget - (best - mine)
	if kill, ok := p.bestClampKill(st, src, target, drop, draws, bar); ok {
		v = min(v, kill-clampSurvivorGap)
	}
	return v, true
}

// clampEquipKeeps is the part of the line's price that waiting a turn does
// not lose: for a clamp's equip onto a creature it does not kill, all but
// this turn's attack.
func (p *Policy) clampEquipKeeps(st *state, moves []legal.Move, vals []float64, line []int) float64 {
	if !p.cfg.PriceClampHosts {
		return 0
	}
	keeps := 0.0
	for _, i := range line {
		if moves[i].Kind != legal.KindActivate {
			continue
		}
		cp := decode[activateParams](moves[i].Params)
		src := st.bf[cp.SourceCardID]
		if _, ok := p.clampHostValue(st, src, cp, p.cfg.PassThreshold); !ok {
			continue
		}
		drop, _, _ := clampRows(src)
		keeps += max(vals[i]-p.clampAttackGain(st, src, equipTarget(st, cp), drop), 0)
	}
	return keeps
}
