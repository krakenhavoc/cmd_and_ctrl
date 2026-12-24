package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// creature_before_equip.go is Config.CreatureBeforeEquip (#7635): a
// creature the bot can cast goes before the first equip of a plain pump.
//
// A first equip is priced flat (ActivateBase plus OwnPermanentTarget,
// +0.90), whatever the mana would buy instead, so it beat every small
// creature the bot wanted to cast: with one Plains open on turn 2 the bot
// put Bonesplitter on Usher of the Fallen for 2 more damage at a table of
// 40-life opponents and left Mother of Runes in hand
// (judged-e073b258-240-s1). Both are on offer again next turn, but a turn
// later the creature is still a turn from attacking or using its {T}
// ability, while the Equipment has lost only one attack's extra damage.
//
// So when the decision is a first equip (the Equipment is on none of the
// bot's creatures) whose Equipment only adds power and toughness, and the
// mana does not pay for it and a creature card in hand priced above the
// pass bar, the best such creature is cast instead. It does not apply
//
//   - to an Equipment with any other row (a keyword, protection, a trigger,
//     Skullclamp's draw), which may be worth more than its numbers;
//   - against a single opponent, where the damage is the race, or when the
//     bot's attack with the pump could take an opponent's last life;
//   - to a creature the bot holds for its flash, its ninjutsu or its own
//     stack.

// creatureBeforeEquip replaces a decision that makes a plain first equip
// with the best creature cast it would leave unpaid.
func (p *Policy) creatureBeforeEquip(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.CreatureBeforeEquip || !st.sorcerySpeed || st.view == nil || len(st.opps) < 2 ||
		d.Index < 0 || d.Index >= len(moves) || len(st.generalVals) != len(moves) {
		return d, false
	}
	m := moves[d.Index]
	power, ok := st.plainFirstEquip(m)
	if !ok || st.attackReaches(power) {
		return d, false
	}
	left := st.myMana - st.manaSpentBy(m)
	best, bestVal := -1, p.cfg.PassThreshold
	for i := range moves {
		if moves[i].Kind != legal.KindCast || st.generalVals[i] <= bestVal || st.manaSpentBy(moves[i]) <= left {
			continue
		}
		cp := decode[castParams](moves[i].Params)
		c := castFaceOf(st.castSource(cp.InstanceID), cp.Face)
		if c == nil || !isCreature(c) || !fromHand(cp) || p.castHeld(st, moves[i]) {
			continue
		}
		best, bestVal = i, st.generalVals[i]
	}
	if best < 0 {
		return d, false
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("a creature before %s (+%.2f)", m.Label, bestVal)}, true
}

// plainFirstEquip reports whether m equips one of the bot's creatures with
// an Equipment of its own that is on none of them and only adds power and
// toughness, and the power it adds.
func (st *state) plainFirstEquip(m legal.Move) (int, bool) {
	if m.Kind != legal.KindActivate {
		return 0, false
	}
	cp := decode[activateParams](m.Params)
	src := st.bf[cp.SourceCardID]
	if src == nil || src.Controller != st.me {
		return 0, false
	}
	if row := rowAt(src, cp.AbilityIndex); row == nil || !row.Equip {
		return 0, false
	}
	if h := st.attach.hostOf(src); h != nil && h.Controller == st.me {
		return 0, false
	}
	if t := equipTarget(st, cp); t == nil || t.Controller != st.me {
		return 0, false
	}
	return plainPump(src)
}

// plainPump reports whether all c's rows are the equip ability and static
// grants of power and toughness, and the power they add.
func plainPump(c *protocol.CardView) (int, bool) {
	for i := range c.AbilityRows {
		if r := &c.AbilityRows[i]; r.Kind != "static" || !attachRowReads(r.Label) {
			return 0, false
		}
	}
	g, ok := readAttachGrant(c)
	if !ok || len(g.pump.Keywords) > 0 || len(g.protection) > 0 || g.pump.CantBeBlocked {
		return 0, false
	}
	return g.pump.Power, true
}

// attackReaches reports whether every untapped creature the bot can attack
// with, unblocked and with `extra` more power, would take the last life of
// some opponent.
func (st *state) attackReaches(extra int) bool {
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me && isCreature(c) && !c.Tapped && !c.SummoningSick {
			extra += combatPower(c)
		}
	}
	for _, o := range st.opps {
		if o.Life <= extra {
			return true
		}
	}
	return false
}
