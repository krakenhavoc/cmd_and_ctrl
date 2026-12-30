package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// hold_chip_attack.go is Config.HoldThroughChip (#7608): an attack that
// costs next to nothing is no reason to spend held removal.
//
// hold_removal.go and keep_answers.go hold instant removal for a later
// window, and let it go at a pick in combat with the bot, because waiting
// then costs this combat's damage or a creature. Neither asked how much.
// judged-199558c5-208-s2 (#6700): on turn 2, at 40 life, the bot cast
// Infernal Grasp at a 1/1 Goldvein Hydra attacking it, with two more
// opponents' turns to come before its mana untapped. Waiting cost 1 life.
//
// So an attacker at the bot is no fight for those two rules while what its
// hit costs on the life curve, on top of everything else attacking the bot
// (attackerSaved: a lethal attack and commander damage count there), is no
// more than PassThreshold, the least a play must be worth. The spell stays
// on offer: after a pump, on a bigger attacker, or in the end step before
// the bot's turn. An attacker the bot blocks is still a fight, and so is
// one whose hit does more than its power: infect, toxic, double strike, or
// a combat damage trigger of its own or of something attached to it.
//
// The wire names few combat damage triggers: Ragavan's row says "Treasure,
// and exile their top card". So a triggered row that declares nothing is
// taken for one, unless it is marked as a death trigger (Dies). Since
// #9030 (Config.ChipSkipsNonHitRows) the rows marked for another event are
// left out too: an enters row (Aftermath Analyst's mill, CR 603.6a), an
// enrage row (DamagedPayoff), and an Equipment row whose HostTrigger is not
// combat_damage (Sword of the Animist's attacks). In seed 24600300, turn 4,
// the bot cast Putrefy at a lone 1/3 Analyst attacking it at 40 life, with
// two opponents' turns to come and a 5/6 commander on the board.

// holdsThroughChip reports whether m, priced v, is removal the hold rules
// let go only for a chip attack. Not when the card has a much better pick
// held (held_pick.go): the card then goes at that one, as #6767 measured.
func (p *Policy) holdsThroughChip(st *state, m legal.Move, v float64) bool {
	if !p.cfg.HoldThroughChip || m.Kind != legal.KindCast {
		return false
	}
	if _, better := p.bestPickOf(st, m, v); better {
		return false
	}
	bar := p.chipBar(st, m, v)
	return p.holdsRemovalUnless(st, m, func(id string) bool {
		return st.inCombatWithMe(id) && !p.chipAttacker(st, id, bar)
	})
}

// chipAttacker reports whether id attacks the bot itself and its hit costs
// the bot no more than bar (chipBar).
func (p *Policy) chipAttacker(st *state, id string, bar float64) bool {
	atk := st.bf[id]
	if atk == nil || len(blockersOn(st, id)) > 0 || hitDoesMore(st, atk, p.cfg.ChipSkipsNonHitRows) {
		return false
	}
	saved, ok := p.attackerSaved(st, id)
	return ok && saved <= bar
}

// hitDoesMore reports whether atk's combat damage to a player does, or may
// do, more than take that much life. skip is mayFireOnHit's skipOther.
func hitDoesMore(st *state, atk *protocol.CardView, skip bool) bool {
	if hasKeyword(atk, "infect") || hasKeyword(atk, "double strike") || toxic(atk) > 0 || mayFireOnHit(atk, skip) {
		return true
	}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.AttachedTo != nil && c.AttachedTo.ID == atk.InstanceID && mayFireOnHit(c, skip) {
			return true
		}
	}
	return false
}

// mayFireOnHit reports whether a triggered row of c is a combat damage
// trigger, or says nothing of when it fires. With skipOther, a row marked
// for another event (firesOnOtherEvent) says when it fires.
func mayFireOnHit(c *protocol.CardView, skipOther bool) bool {
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind != "triggered" || r.Dies || skipOther && firesOnOtherEvent(r) {
			continue
		}
		p := r.Purpose
		if p == nil || p.Fires == "combat_damage_to_player" ||
			p.Fires == "" && !p.DeathPayoff && p.LandfallPayoff == nil && p.CreatureEnterPayoff == nil {
			return true
		}
	}
	return false
}

// firesOnOtherEvent reports whether triggered row r is marked as firing on
// an event that is not its source's combat damage to a player: its own
// entering, its being dealt damage, or an equipped creature's other event.
func firesOnOtherEvent(r *protocol.AbilityRowView) bool {
	return r.Enters || r.DamagedPayoff || r.HostTrigger != "" && r.HostTrigger != "combat_damage"
}
