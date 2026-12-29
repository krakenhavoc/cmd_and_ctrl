package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// amp_lethal_release.go is Config.AmpLethalRelease (#10135, judged138):
// held removal at the damage amplifier that makes a combat lethal.
//
// hold_removal.go lets held instant removal go when its pick is in combat
// with the bot. In judged138's seed 13810202, round 10, heuristic3 was on
// 16. heuristic1 attacked it with Disa the Restless and two Tarmogoyfs,
// and Gonti chumped one Tarmogoyf. A third seat's Gisela, Blade of
// Goldnight doubles any source's damage to her controller's opponents, so
// the 10 still coming was dealt as 20. Pongify at Gisela was the bot's top
// move (+6.37), but Gisela wasn't attacking, so it was held "for an
// opponent's turn" and the bot died. Without Gisela it lives on 6.
//
// With the switch on, once the blocks are known (blocksKnown), a cast is
// not held when one of its picks is an opposing permanent with a declared
// DamageBonus (Purpose.DamageBonus) and the combat damage coming at the
// bot, with the amplifiers that apply to it (incomingAmps, #7750), kills
// it, while without the amplifiers of the permanents it picks the same
// damage doesn't. The pick must be one the spell removes (removalPick).

// releasesLethalAmp reports whether m removes an amplifier the combat
// damage coming at the bot needs to kill it.
func (p *Policy) releasesLethalAmp(st *state, m legal.Move) bool {
	if !p.cfg.AmpLethalRelease || m.Kind != legal.KindCast || st.view == nil || st.myEval == nil ||
		st.myEval.CantLoseLife || !st.blocksKnown(p.cfg.EvasiveAttackSave) {
		return false
	}
	cp := decode[castParams](m.Params)
	card := st.castCard(cp)
	if card == nil {
		return false
	}
	gone := map[string]bool{}
	for _, t := range spellTargets(card, cp) {
		if t.Kind != "card" {
			continue
		}
		bc := st.bf[t.ID]
		if bc == nil || bc.Controller == st.me || st.sameTeam(bc.Controller, st.me) ||
			bc.Purpose == nil || bc.Purpose.DamageBonus == nil || !removalPick(card, cp, t) {
			continue
		}
		gone[bc.InstanceID] = true
	}
	if len(gone) == 0 {
		return false
	}
	life := st.myEval.Life
	return st.ampedCombatDamage(nil) >= life && st.ampedCombatDamage(gone) < life
}

// ampedCombatDamage is the combat damage coming at the bot from attackers
// not blocked (or trampling over their blockers), with the amplifiers that
// apply to each attacker's damage at the bot, leaving out those of the
// permanents in gone.
func (st *state) ampedCombatDamage(gone map[string]bool) int {
	dmg := 0
	for i := range st.view.Battlefield.Cards {
		a := &st.view.Battlefield.Cards[i]
		if !st.atUs(a.AttackingTarget) || st.leavesCombat(a.InstanceID) {
			continue
		}
		through := combatDamage(a)
		if blockers := blockersOn(st, a.InstanceID); len(blockers) > 0 {
			if !hasKeyword(a, "trample") {
				continue
			}
			for _, b := range blockers {
				through -= max(b.Toughness, 0)
			}
		}
		if through <= 0 {
			continue
		}
		dmg += st.ampDamageOf(a, through, st.ampsAtMeFrom(a.Controller, gone))
	}
	return dmg
}

// ampsAtMeFrom is incomingAmps' list for the sources seat src controls,
// leaving out the amplifiers of the permanents in gone: src's own, and
// every AnySource amplifier (Gisela) a third seat controls.
func (st *state) ampsAtMeFrom(src string, gone map[string]bool) []*protocol.DamageBonusView {
	if src == st.me || !st.damageAmps {
		return nil
	}
	var amps []*protocol.DamageBonusView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if gone[c.InstanceID] || c.Purpose == nil || c.Purpose.DamageBonus == nil || c.Unimplemented {
			continue
		}
		a := c.Purpose.DamageBonus
		if a.OpponentsLifeOnOwnTurn || !st.lifeAmpLive(a, c.Controller) {
			continue
		}
		switch {
		case c.Controller == src:
			amps = append(amps, a)
		case a.AnySource && c.Controller != st.me && !st.sameTeam(c.Controller, st.me):
			amps = append(amps, a)
		}
	}
	return amps
}
