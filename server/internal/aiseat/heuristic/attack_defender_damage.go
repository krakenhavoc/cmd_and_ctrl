package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_defender_damage.go — #8234: a self_attacks row's damage to the
// defending player, counted on that player's permanents
// (Config.SelfAttackDefenderDamage).
//
// #7638's selfAttackDamage adds what an attack trigger deals each
// opponent. Generous Plunderer's "whenever this creature attacks, it
// deals damage to defending player equal to the number of artifacts they
// control" declared nothing, so the kill checks read a swing one short.
// Audit bot123, seed 12300605, round 8: nine Goblins and Purphoros
// attacked a seat on 7 with one Treasure, whose blockers were Dragonlord
// Dromoka (lifelink) and The Ur-Dragon. Rabblemaster and the Plunderer
// stayed home, though with them the best blocks let 11 through, the
// trigger dealt 1 and Dromoka's 5 left exactly 7. The seat lived on 4.
//
// The row now declares the type it counts (Purpose.DamageDefenderPerType,
// "artifact"). With the knob on, lethalCombatWith adds, for each declared
// attacker in the swing at defender with such a row, defender's
// permanents of that type, through the bot's damage amplifiers. Like the
// pings it counts only while the attack is still to come.

// selfAttackDefenderDamage is what the swing's attack triggers deal
// defender, counted on defender's permanents.
func selfAttackDefenderDamage(st *state, defender string, attackers []*protocol.CardView, extra []*protocol.DamageBonusView) int {
	if st == nil || !st.defenderPerType || !st.myTurn || len(attackers) == 0 || !st.attackToCome() || st.view == nil {
		return 0
	}
	var amps []*protocol.DamageBonusView
	ampsRead := false
	total := 0
	for _, a := range attackers {
		if a.Controller != st.me {
			return 0
		}
		if strings.HasPrefix(a.InstanceID, "attack-token:") {
			continue
		}
		for ri := range a.AbilityRows {
			r := &a.AbilityRows[ri]
			if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.Fires != "self_attacks" || r.Purpose.DamageDefenderPerType == "" {
				continue
			}
			n := 0
			for i := range st.view.Battlefield.Cards {
				if c := &st.view.Battlefield.Cards[i]; c.Controller == defender && isType(c, r.Purpose.DamageDefenderPerType) {
					n++
				}
			}
			if n == 0 {
				continue
			}
			if !ampsRead {
				amps = st.ampsOf(st.me)
				if len(extra) > 0 {
					amps = append(amps[:len(amps):len(amps)], extra...)
				}
				ampsRead = true
			}
			total += ampDamage(n, a.Colors, amps)
		}
	}
	return total
}
