package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// attack_counted_damage.go is Config.AttackCountedDamage (#7638): the
// damage an attacker's own attack trigger deals to each opponent when no
// printed number says how much.
//
// Giggling Skitterspike "deals damage equal to its power to each
// opponent" as it attacks. The row declared nothing, so in
// judged-858221b7-1418-s3 the bot kept home an indestructible creature
// whose attack costs nothing and pings the table. The catalog now declares
// the amount as its source's power (DamageEachOpponentPower) or as a
// count of its controller's permanents (DamageEachOpponentPerType:
// Dáin of the Ancient Halls' Dwarves, Eivor, Battle-Ready's Equipment).
// The attack's price reads it at one opponent's damage each
// (attackTriggerValue), and the kill checks read it beside a printed
// amount (selfAttackDamage).

// countedAttackDamage is the damage to each opponent that row pp of src's
// own attack counts as it resolves, read off the board now. Zero with the
// switch off, or for a row that counts none.
func (st *state) countedAttackDamage(src *protocol.CardView, pp *protocol.PurposeView) int {
	if !st.attackCountedDamage || src == nil || pp == nil {
		return 0
	}
	if pp.DamageEachOpponentPower {
		return max(src.Power, 0)
	}
	sub := pp.DamageEachOpponentPerType
	if sub == "" || st.view == nil {
		return 0
	}
	n := 0
	for i := range st.view.Battlefield.Cards {
		if c := &st.view.Battlefield.Cards[i]; c.Controller == src.Controller && isType(c, sub) {
			n++
		}
	}
	return n
}
