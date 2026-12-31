package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_row_conditions.go is Config.AttackRowConditions (#7638): attack
// triggers that depend on who is attacked, and by how big a creature.
//
// Bitter Work's "whenever you attack a player with one or more creatures
// with power 4 or greater, draw a card" fits no frequency the bot read:
// "you_attack" pays once, for a 1/1 too, and "creature_attacks" pays for
// each creature. In judged-bbcc57bb-1518-s3 the bot kept a 4/4 home from a
// seat whose one blocker, a 1/5, could not kill it, and drew nothing.
//
// The catalog now declares two things:
//
//   - Fires "you_attack_player": once for each player the controller
//     attacks. An attack at a planeswalker fires nothing.
//   - AttackerMinPower: only a creature with that power fires the row. On
//     a "you_attack" row any attacker will do (Jolene, Plundering
//     Pugilist); on a "you_attack_player" row it must attack that player.
//
// An attacker is paid for the row it is the first to fire
// (attackTriggerValue), so the second big creature earns a second card at
// a second player and none at the first. The permanent's cast is priced
// as a "you_attack" row's is, once a combat, when its controller has a
// creature that meets the condition. A draw it forces counts toward
// decking (attack_deck_out.go).

// conditionalAttackRow reports whether pp's firing depends on the player
// attacked or on the attacker's power.
func conditionalAttackRow(pp *protocol.PurposeView) bool {
	return pp.Fires == "you_attack_player" || (pp.Fires == "you_attack" && pp.AttackerMinPower > 0)
}

// attackerFiresRow reports whether creature c meets row pp's condition on
// its attackers: its power, and its FiresSubtype (#10396: Demonic
// Covenant fires on Demons only).
func attackerFiresRow(pp *protocol.PurposeView, c *protocol.CardView) bool {
	return c.Power >= pp.AttackerMinPower && spellOfFiresSubtype(c, pp.FiresSubtype)
}

// conditionalRowFires reports whether declaring atk at target fires row
// pp of the bot's: atk meets the row's condition, and no attacker already
// declared has.
func (p *Policy) conditionalRowFires(st *state, pp *protocol.PurposeView, atk *protocol.CardView, target string) bool {
	if !p.cfg.AttackRowConditions || !conditionalAttackRow(pp) || !attackerFiresRow(pp, atk) {
		return false
	}
	perPlayer := pp.Fires == "you_attack_player"
	if perPlayer && st.evals[target] == nil {
		return false // a planeswalker
	}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me && c.InstanceID != atk.InstanceID && c.AttackingTarget != "" &&
			attackerFiresRow(pp, c) && (!perPlayer || c.AttackingTarget == target) {
			return false
		}
	}
	return true
}

// conditionalRowReady reports whether seat has a creature that can fire
// row pp of card c, c itself included.
func (st *state) conditionalRowReady(cfg Config, pp *protocol.PurposeView, seat string, c *protocol.CardView) bool {
	if !cfg.AttackRowConditions {
		return false
	}
	if isCreature(c) && attackerFiresRow(pp, c) {
		return true
	}
	for i := range st.view.Battlefield.Cards {
		b := &st.view.Battlefield.Cards[i]
		if b.Controller == seat && isCreature(b) && attackerFiresRow(pp, b) {
			return true
		}
	}
	return false
}

// conditionalRowDraws is the cards the bot's rows with a condition make
// it draw in this attack once atk is declared at target: one firing for
// atk and one for each player a declared attacker already fired the row
// at, whose draws are still to come. Zero when atk fires no such row; a
// "you may" row is left alone, as the attacker's own is.
func (p *Policy) conditionalRowDraws(st *state, atk *protocol.CardView, target string) int {
	if !p.cfg.AttackRowConditions || st.view == nil {
		return 0
	}
	n, fired := 0, false
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || c.Unimplemented {
			continue
		}
		for ri := range c.AbilityRows {
			r := &c.AbilityRows[ri]
			pp := r.Purpose
			if r.Kind != "triggered" || pp == nil || pp.Draws <= 0 || !conditionalAttackRow(pp) ||
				strings.Contains(strings.ToLower(r.Label), "you may") {
				continue
			}
			if p.conditionalRowFires(st, pp, atk, target) {
				n += pp.Draws
				fired = true
			}
			n += pp.Draws * st.conditionalRowFired(pp)
		}
	}
	if !fired {
		return 0
	}
	return n
}

// conditionalRowFired is how often the bot's attackers already declared
// have fired row pp.
func (st *state) conditionalRowFired(pp *protocol.PurposeView) int {
	hit := map[string]bool{}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || c.AttackingTarget == "" || !attackerFiresRow(pp, c) {
			continue
		}
		if pp.Fires != "you_attack_player" {
			return 1
		}
		if st.evals[c.AttackingTarget] != nil {
			hit[c.AttackingTarget] = true
		}
	}
	return len(hit)
}
