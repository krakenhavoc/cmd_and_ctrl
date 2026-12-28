package heuristic

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_pings.go — #6724: the damage the bot's "whenever a creature you
// control attacks" rows deal in its swing.
//
// Hellrider deals 1 damage to the player each of its controller's
// attacking creatures attacks, as the attack is declared: before any
// block, and once per attacker. With Torbran, Thane of Red Fell each ping
// is 3. The bot's swing counted none of it, so an all-in attack that the
// pings made lethal looked short, and the kill search never saw the
// mono-red deck's best line.
//
// The catalog declares such a row as Fires "creature_attacks" with
// DamageDefender, what one firing deals. With Config.AttackPings,
// lethalCombatWith adds, for each such row on a permanent the bot
// controls, DamageDefender for each of the bot's attackers in the swing,
// amplified as the row's source's damage (damage_bonus.go). The source
// need not attack. A token put onto the battlefield attacking
// (attack_tokens.go) was never declared as an attacker, so it fires
// nothing, and a source the stack already removes pings nothing. As
// with the attack pumps (own_attack_pumps.go), the pings count only
// while the attack is still to come; once it is declared they have been
// dealt, and the defender's life shows them.

// attackPingRow is one creature_attacks row the bot controls: what one
// firing deals the defender, and its source's colours for the
// amplifiers.
type attackPingRow struct {
	dmg  int
	cols []string
	// loss is the life one firing makes the defender lose, no damage so
	// no amplifier, and sub the attackers' subtype that fires it, ""
	// for any (#8385: Sanctum Seeker's 1 for each attacking Vampire).
	loss int
	sub  string
}

// attackPingRows lists the bot's creature_attacks rows on the
// battlefield, or nil with the config off.
func (st *state) attackPingRows() []attackPingRow {
	if !st.attackPings || st.view == nil {
		return nil
	}
	var out []attackPingRow
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || c.Unimplemented {
			continue
		}
		from := len(out)
		for ri := range c.AbilityRows {
			r := &c.AbilityRows[ri]
			if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.Fires != "creature_attacks" {
				continue
			}
			if pp := r.Purpose; pp.DamageDefender > 0 || pp.FiresSubtype != "" && pp.LoseLifeEachOpponent > 0 {
				out = append(out, attackPingRow{dmg: pp.DamageDefender, cols: c.Colors, loss: pp.LoseLifeEachOpponent, sub: pp.FiresSubtype})
			}
		}
		// A source the stack already removes (another seat's Doom Blade
		// at Hellrider, stack_doom.go) pings nothing in the swing. Asked
		// only of a permanent with a row to drop: it walks the stack, and
		// every swing the policy prices asks this of every permanent the
		// bot controls (#8623).
		if len(out) > from && st.doomedOnStack(c, true, true) {
			out = out[:from]
		}
	}
	return out
}

// attackPings is the damage the bot's creature_attacks rows deal the
// defender of a swing by attackers. Zero unless it is the bot's turn and
// its attack is still to come.
func attackPings(st *state, attackers []*protocol.CardView) int {
	return attackPingsAt(st, "", attackers, nil)
}

// attackPingsAt is attackPings off the life total defender is on: a row's
// each-opponent loss comes off a team's once for each player (#9573).
// extra is amplifiers on top of the bot's own (a line's Torbran).
func attackPingsAt(st *state, defender string, attackers []*protocol.CardView, extra []*protocol.DamageBonusView) int {
	if st == nil || !st.attackPings || !st.myTurn || len(attackers) == 0 || !st.attackToCome() {
		return 0
	}
	rows := st.attackPingRows()
	if len(rows) == 0 {
		return 0
	}
	for _, a := range attackers {
		if a.Controller != st.me {
			return 0
		}
	}
	amps := st.ampsOf(st.me)
	if len(extra) > 0 {
		amps = append(slices.Clip(amps), extra...)
	}
	total := 0
	for _, r := range rows {
		declared := 0
		for _, a := range attackers {
			if !strings.HasPrefix(a.InstanceID, "attack-token:") && spellOfFiresSubtype(a, r.sub) {
				declared++
			}
		}
		if r.dmg > 0 {
			total += declared * ampDamage(r.dmg, r.cols, amps)
		}
		if r.sub != "" {
			total += declared * r.loss * st.eachLossOn(defender, false)
		}
	}
	return total
}

// selfAttackDamage is the damage the defender of a swing takes from the
// attackers' own "whenever this creature attacks" rows (#6610): a row
// that fires as its source attacks (Fires self_attacks) and declares
// DamageEachOpponent, Tectonic Giant's 3, amplified as its source's
// damage. Only a declared attacker fires it (a token put onto the
// battlefield attacking was never declared). Like the pings it counts
// only while the attack is still to come; afterwards the life shows it.
// A modal row's declaration is its bullet the bot picks for the swing.
func selfAttackDamage(st *state, attackers []*protocol.CardView, extra []*protocol.DamageBonusView) int {
	if st == nil || !st.selfAttackDamage || !st.myTurn || len(attackers) == 0 || !st.attackToCome() {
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
			if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.Fires != "self_attacks" {
				continue
			}
			dmg := r.Purpose.DamageEachOpponent + st.countedAttackDamage(a, r.Purpose)
			if dmg <= 0 {
				continue
			}
			if !ampsRead {
				amps = st.ampsOf(st.me)
				if len(extra) > 0 {
					amps = append(slices.Clip(amps), extra...)
				}
				ampsRead = true
			}
			total += ampDamage(dmg, a.Colors, amps)
		}
	}
	return total
}
