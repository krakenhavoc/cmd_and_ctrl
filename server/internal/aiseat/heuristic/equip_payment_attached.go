package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// equip_payment_attached.go is Config.EquipKeepsAttachedTreasure (#7938,
// #3615 judged62): an equip whose payment has to crack the Treasure it
// would replace buys nothing.
//
// Gemcutter Buccaneer makes the bot's Treasures Equipment ("Equipped
// creature gets +2/+0", equip Pirate {1}, equip {3}), and each keeps its
// "{T}, Sacrifice: Add one mana". In judged62's
// `judged-7d858831-1571-s3` (deal 6262304, seat 3, round 10) every land
// was tapped. One untapped Treasure was on Admiral Brass and a tapped one
// was unattached. The bot equipped the tapped one onto Brass at the flat
// +0.90, and the auto-tapper paid the {1} by sacrificing the one already
// there: Brass kept its +2/+0 and the bot lost a Treasure. 10 of the
// round's 23 Treasure equips were paid this way.
//
// With the switch on, an equip whose mana is more than the bot's
// untapped repeatable sources make, plus its untapped one-shot sources
// (a Treasure, a Gold, Lotus Petal) that are neither attached to a
// permanent nor the equip's own source, is idle (idleEquipMove): paying
// it gives up an Equipment the bot is using, or the Equipment the equip
// moves. Floating mana counts toward the payment. The count is the
// estimate leftoverCracksTreasure and paymentSacrificePoison make: the
// auto-tapper spends one-shot sources last.

// With Config.EquipKeepsTreasureEquipment (#8115, #3615 judged73), after
// combat on the bot's own turn an untapped unattached one-shot source
// that is itself an Equipment is not spare either. Under Gemcutter
// Buccaneer every Treasure is an Equipment. In judged73's
// `judged-8f655762-1030-s1` (seed 7373103, seat 1, round 6, postcombat
// main) every land was tapped, and the bot moved its tapped Treasure
// onto a tapped Admiral Brass by sacrificing its untapped one. The +2/+0
// waits for the next combat, when a land pays the same {1}, so the bot
// lost an Equipment and a mana for nothing.

// equipCracksAttached reports whether paying for m, an equip of src,
// has to sacrifice one of the bot's attached one-shot mana sources or
// src itself.
func (p *Policy) equipCracksAttached(st *state, src *protocol.CardView, cp activateParams, m legal.Move) bool {
	if !p.cfg.EquipKeepsAttachedTreasure || src == nil {
		return false
	}
	row := rowAt(src, cp.AbilityIndex)
	if row == nil || !row.Equip {
		return false
	}
	need := st.manaSpentBy(m)
	if need <= 0 {
		return false
	}
	have := 0
	if st.seat != nil {
		for _, run := range st.seat.ManaPool {
			if len(run.Restrictions) == 0 {
				have += run.Count
			}
		}
	}
	spareOneShot, attachedOneShot := 0, 0
	keepEquipment := p.cfg.EquipKeepsTreasureEquipment && st.myTurn && !stepUpcoming(st.view, "begin_combat") &&
		(st.step == "postcombat_main" || st.step == "end")
	for _, c := range st.bfCards() {
		if c.Controller != st.me || c.Tapped {
			continue
		}
		if r := repeatableMana(c); r > 0 {
			have += r
			continue
		}
		if !sacrificesForMana(c) {
			continue
		}
		if c.InstanceID == src.InstanceID || st.attach.hostOf(c) != nil || (keepEquipment && isEquipment(c)) {
			attachedOneShot++
			continue
		}
		spareOneShot++
	}
	return attachedOneShot > 0 && need > have+spareOneShot
}
