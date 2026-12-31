package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_ahead_keep.go is #10413: #8197's keep of a fog's mana
// (attack_shield_hold.go, Config.AttackKeepsShield) looks ahead to the
// active opponent's attack, and covers an attackers-only sweep.
//
// look51's seed 510002003 (esper-control, jund-landfall, mono-green-stompy,
// dimir-ninjas rotated; round 11, seq 2106): esper-control on 5 life, with
// no creatures, held 4 mana for Aetherize through its own turn. In
// heuristic0's precombat main, with heuristic0's six untapped 2/2 Cat
// Warriors and Bloodghast on the battlefield, esper cast Murder at
// another seat's Mist-Syndicate Naga, which a third seat's Assassin's
// Trophy on the stack already targeted. That left 2 mana. heuristic0
// attacked with Bloodghast and three Cats and esper died with Aetherize
// in hand. takeStrandsShield waited for creatures to be attacking the bot,
// and read only a shield that declares `prevent`.
//
// So, under AttackKeepsShield:
//
//   - in an opponent's turn before its attack (upkeep, draw, precombat
//     main, beginning of combat), when that player's creatures that can
//     attack reach the bot's life (half the power of those without
//     evasion when the bot has a creature home to block, as
//     shieldHoldValue reads a reach), a fog is worth its lethal save
//     (shieldLethalSave) to the keep, as it will be once they attack;
//   - with Config.HoldAttackBounce, an attackers-only sweep (Aetherize,
//     #6770's isAttackBounce) is kept like a fog, before the attack and
//     once it is declared;
//   - a take aimed at a creature of the active player isn't held back:
//     it shrinks the attack itself.

// lethalAttackAhead reports an opponent's turn before its combat whose
// active player's creatures that can attack reach the bot's life.
func (p *Policy) lethalAttackAhead(st *state) bool {
	if !p.cfg.AttackKeepsShield || st.view == nil || st.myTurn || st.myEval == nil || st.myEval.CantLoseLife {
		return false
	}
	switch st.step {
	case "upkeep", "draw", "precombat_main", "begin_combat":
	default:
		return false
	}
	act := st.activeID()
	if act == "" || act == st.me || st.mate(act) {
		return false
	}
	blocks := st.homeBlockers() > 0
	reach := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != act || !couldAttack(c) {
			continue
		}
		d := max(combatDamage(c), 0)
		if blocks && !evasive(c) {
			d /= 2
		}
		reach += d
	}
	return reach > 0 && reach*st.damageToMeFactor() >= st.myEval.Life
}

// keptAttackShield reports whether card is one #8197's keep holds mana
// for: a shield that declares `prevent`, or with HoldAttackBounce an
// attackers-only sweep.
func (p *Policy) keptAttackShield(card *protocol.CardView, cp castParams) bool {
	if card == nil {
		return false
	}
	if p.shieldSpell(card, cp) && card.Purpose.Declares("prevent") {
		return true
	}
	return p.cfg.HoldAttackBounce && isAttackBounce(card)
}

// moveTargetsActiveCreature reports whether m targets a creature of the
// active player.
func (st *state) moveTargetsActiveCreature(m legal.Move) bool {
	act := st.activeID()
	for _, t := range decode[struct {
		Targets []targetRef `json:"targets"`
	}](m.Params).Targets {
		if c := st.bf[t.ID]; t.Kind == "card" && c != nil && c.Controller == act && isCreature(c) {
			return true
		}
	}
	return false
}
