package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// race_power.go — #7064 (Config.RaceNeedsPower): the two-turn race and
// the attrition plan read every legal attacker off the move list, and
// evasiveFirst sorts a 0-power flier (Birds of Paradise, Ornithopter of
// Paradise, Gilded Goose) first. The plan's own model prices it at
// nothing ("0 of mine for 0 of theirs"), so it went along: a mana
// source tapped before the second main phase, one blocker fewer for
// the crack-back, and a body a block kills (judged16 `be1fab2b-741`).
// couldAttack's Power > 0 rule and #2675's FocusNeedsValue already keep
// such an attacker home elsewhere.

// poweredJoiners is joinable without the attackers that deal no combat
// damage, unless the attack rewards them: an attack trigger or exert on
// the creature, a "whenever a creature you control attacks" payoff on
// the bot's battlefield, or an attack-trigger team pump in the swing
// that may give them power (own_attack_pumps.go).
func poweredJoiners(st *state, committed, joinable []*protocol.CardView) []*protocol.CardView {
	for _, c := range committed {
		if hasAttackPump(c) {
			return joinable
		}
	}
	for _, c := range joinable {
		if hasAttackPump(c) {
			return joinable
		}
	}
	if st.attackPayoffOnBoard() || st.ninjutsuReady() {
		return joinable
	}
	out := joinable[:0:0]
	for _, c := range joinable {
		if combatPower(c) <= 0 && !attackRewards(c) {
			continue
		}
		out = append(out, c)
	}
	return out
}

// attackRewards reports whether c's own attack does something besides
// its damage: a trigger as it attacks (or as it attacks saddled), or an
// exert.
func attackRewards(c *protocol.CardView) bool {
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Exert != "" {
			return true
		}
		if r.Kind != "triggered" || r.Purpose == nil {
			continue
		}
		switch r.Purpose.Fires {
		case "self_attacks", "saddled_attacks":
			return true
		}
	}
	return false
}

// attackPayoffOnBoard reports whether a permanent of the bot's declares a
// trigger on any creature of its attacking.
func (st *state) attackPayoffOnBoard() bool {
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me {
			continue
		}
		for j := range c.AbilityRows {
			r := &c.AbilityRows[j]
			if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.Fires == "creature_attacks" {
				return true
			}
		}
	}
	return false
}

// ninjutsuReady reports whether a card in the bot's hand or command zone
// has a ninjutsu row (ninjutsuRow): any unblocked attacker, power or not,
// can bring it in.
func (st *state) ninjutsuReady() bool {
	if st.seat == nil {
		return false
	}
	for _, z := range [][]protocol.CardView{st.seat.Hand.Cards, st.seat.Command.Cards} {
		for i := range z {
			if ninjutsuRow(&z[i]) != nil {
				return true
			}
		}
	}
	return false
}
