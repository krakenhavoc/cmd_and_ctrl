package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// equip_before_equipment_cast.go is Config.EquipBeforeEquipmentCast
// (#8189): an Equipment already on the battlefield is equipped before a
// second Equipment is cast with the mana.
//
// A first equip is priced flat (ActivateBase plus OwnPermanentTarget,
// +0.90, attach_host.go keeps that price for the best host), and an
// Equipment's cast is priced as a permanent, +1.00 to +1.90. So the bot
// cast the new Equipment and left the one in play unattached: Sword of
// Fire and Ice sat beside Lyra Dawnbringer and Aurelia for seven turns
// while the bot cast Loxodon Warhammer, among others (seed 11400105, seat
// 1, turns 5–11), and Sword of Hearth and Home went down beside an
// unequipped Sword of Feast and Famine (seed 11400300, seat 0, turn 6).
// The new Equipment does nothing until its own equip is paid too, while
// the one in play needs only its equip to add its grant now.
//
// So when the decision casts an Equipment card from hand that is not a
// creature and does not attach itself (no triggered row of its own: an
// enters attach, living weapon, Hero's Blade's attach to a legendary
// creature), and the bot has an Equipment on none of its creatures whose
// grant attach_host.go reads, with an equip on offer priced above the
// pass bar that costs no more mana than the cast, the best such equip is
// made first. Equipping first never spends more than the cast would, so a
// hold the decision kept for an instant still holds, and when the mana
// pays for both the cast is on offer again in the next window. It matters
// when it does not: at seed 11400105's turn 8 the Warhammer's {3} left
// {3}, which the bot kept for Generous Gift, so the Sword's {2} equip was
// never made. It does not apply to a buff Aura, which attaches as it
// resolves, nor to an Equipment creature (Lion Sash), whose cast is a body
// too (#7635 casts creatures before plain equips).
//
// Three neighbours:
//
//   - #7635 (creature_before_equip.go) runs after it, so a creature the
//     mana pays for instead still goes before a plain pump's equip.
//   - #2777's cap on free activations (free_repeat.go) is in the price
//     read here, so an Equip {0} takes the cast's place once a turn, or
//     again after #8188 finds its host gone. It can't loop.
//   - #8821 (plan_keep.go) prices the payment of a plan's first cast. The
//     equip ends the plan, and an activation carries no locked sources, so
//     the auto-tapper pays the equip as it pays any other. The next window
//     plans the turn's other casts again, from no less mana than the cast
//     would have left, though its colours are the auto-tapper's choice.

// equipBeforeEquipmentCast replaces a decision that casts an idle
// Equipment with the first equip of one already in play.
func (p *Policy) equipBeforeEquipmentCast(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.EquipBeforeEquipmentCast || !st.sorcerySpeed || st.view == nil ||
		d.Index < 0 || d.Index >= len(moves) || len(st.generalVals) != len(moves) {
		return d, false
	}
	m := moves[d.Index]
	if m.Kind != legal.KindCast {
		return d, false
	}
	cp := decode[castParams](m.Params)
	c := st.castCard(cp)
	if c == nil || !fromHand(cp) || !idleEquipmentCard(c) {
		return d, false
	}
	spent := st.manaSpentBy(m)
	best, bestVal := -1, p.cfg.PassThreshold
	for i := range moves {
		if moves[i].Kind != legal.KindActivate || st.generalVals[i] <= bestVal {
			continue
		}
		cost := st.manaSpentBy(moves[i])
		if cost > spent {
			continue
		}
		if !p.readFirstEquip(st, moves[i]) {
			continue
		}
		best, bestVal = i, st.generalVals[i]
	}
	if best < 0 {
		return d, false
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("equip the Equipment in play before casting %s (+%.2f)", c.Name, bestVal)}, true
}

// idleEquipmentCard reports whether c is an Equipment card that is not a
// creature and has no triggered row of its own, so its cast attaches it
// to nothing. A row that waits for the equipped creature (host_trigger:
// a Sword's combat damage trigger) is not its own.
func idleEquipmentCard(c *protocol.CardView) bool {
	if !isEquipment(c) || hasTypeWord(c, "Creature") {
		return false
	}
	for i := range c.AbilityRows {
		if r := &c.AbilityRows[i]; r.Kind == "triggered" && r.HostTrigger == "" {
			return false
		}
	}
	return true
}

// readFirstEquip reports whether m equips one of the bot's creatures with
// an Equipment of the bot's that is on none of them and whose grant
// attach_host.go reads.
func (p *Policy) readFirstEquip(st *state, m legal.Move) bool {
	cp := decode[activateParams](m.Params)
	src := st.bf[cp.SourceCardID]
	if src == nil || src.Controller != st.me {
		return false
	}
	if row := rowAt(src, cp.AbilityIndex); row == nil || !row.Equip {
		return false
	}
	if h := st.attach.hostOf(src); h != nil && h.Controller == st.me && isCreature(h) {
		return false
	}
	if t := equipTarget(st, cp); t == nil || t.Controller != st.me || !isCreature(t) {
		return false
	}
	_, ok := p.hostGrant(st, src)
	return ok
}
