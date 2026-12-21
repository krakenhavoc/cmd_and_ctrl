package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_bounce_hold.go is #6770's Config.HoldAttackBounce: an instant
// that sweeps only the attacking creatures (Aetherize) is a hold card for
// HoldUpMana (holdup.go).
//
// holdCards knew draws, held removal, shields and counterspells. An
// attackers-only sweep is none of them: it declares no `survive`,
// `protect` or `prevent`, and it answers nothing in the bot's own main
// phase, so the turn plan spent its mana on whatever cleared the bar. In
// C 11000 (#6770) the bot cast Thought Vessel at the leftover bar with
// Aetherize in hand and then took 25 from an Elemental swarm.
//
// It is held the way a shield is against an attack: at the chance an
// opponent who can attack for the bot's life does so before its next
// turn (holdLethalChance, the reach shieldHoldValue reads), for the game
// it saves (shieldLethalSave), less the card. Against a board that
// cannot kill the bot it is no hold card: what a smaller attack costs is
// the life, which the development the mana buys is usually worth more
// than.

// isAttackBounce reports whether card is an instant whose only sweeps
// remove the attacking creatures, with no target.
func isAttackBounce(card *protocol.CardView) bool {
	if card == nil || !isType(card, "instant") || isPermanentSpell(card) || card.Modes != nil {
		return false
	}
	ps := castPurpose(card, castParams{})
	if len(ps.sweeps) == 0 || len(spellTargets(card, castParams{})) > 0 {
		return false
	}
	for i := range ps.sweeps {
		if ps.sweeps[i].Matches != "attacking_creatures" {
			return false
		}
	}
	return true
}

// attackBounceHoldValue is what an attackers-only sweep in hand is
// expected to save before the bot's next turn, as its value when cast and
// the chance it is: zero with no opponent able to attack for the bot's
// life.
func (p *Policy) attackBounceHoldValue(st *state) (float64, float64) {
	if p.lethalAttackReach(st) {
		return shieldLethalSave - st.w.Hand, holdLethalChance
	}
	return 0, 0
}

// lethalAttackReach reports whether an opponent's creatures reach the
// bot's life in an attack, half of their non-evasive power blocked when
// the bot has creatures (shieldHoldValue's reading).
func (p *Policy) lethalAttackReach(st *state) bool {
	if st.myEval == nil {
		return false
	}
	if p.cfg.HoldReadsCommanderDamage && st.cmdrAttackReach() {
		// #7116 (cmdr_shield_hold.go): one commander's next hit.
		return true
	}
	if st.myEval.CantLoseLife {
		return false
	}
	t := st.table()
	for _, o := range st.opps {
		s := t.Of(o.ID)
		if s == nil {
			continue
		}
		reach := s.Power
		if st.myEval.CreatureCount > 0 {
			reach = s.EvasivePower + (s.Power-s.EvasivePower)/2
		}
		if reach >= st.myEval.Life {
			return true
		}
	}
	return false
}
