package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// attack_hit_trigger.go: an attack at a player that connects fires the
// attacker's own "deals combat damage to a player" triggers
// (Config.AttackPricesHitTriggers, #7351).
//
// attackValueOf priced an attack at a player by its damage and the
// blocks it meets, and walkerAttackValue prices an attack at a
// planeswalker as removal. So a small attacker whose hit is the point
// went at a planeswalker whenever its damage was small: Yuriko, the
// Tiger's Shadow took 1 of Nissa, Who Shakes the World's 8 loyalty over
// an open seat on 9 (judged-02a5dffd-1664-s1), and gave up her reveal,
// its drain on each opponent and the commander damage. Combat damage to
// a planeswalker is not damage to a player (CR 120.3c), so none of
// those triggers fire there.
//
// The triggers are read the way ninjutsu.go reads a Ninja's: a row that
// declares fires: combat_damage_to_player is priced as the engine yield
// prices one firing (firingValue), and a Ninja's other triggered rows,
// which are card for card its hit triggers (hitTriggers), at a card
// each. The value is added only when no blocker can profit from
// stopping the attacker: a blocked attacker deals no damage to the
// player.

// hitTriggerValue is what one connection of atk with a player fires
// among atk's own triggered rows. Zero with the switch off.
func (p *Policy) hitTriggerValue(st *state, atk *protocol.CardView) float64 {
	if !p.cfg.AttackPricesHitTriggers || atk == nil || atk.Unimplemented || combatPower(atk) <= 0 {
		return 0
	}
	v := 0.0
	declared := 0
	for i := range atk.AbilityRows {
		r := &atk.AbilityRows[i]
		if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.Fires != "combat_damage_to_player" {
			continue
		}
		declared++
		once := st.firingValue(p.cfg, r.Purpose)
		if r.Purpose.PerOpponent {
			once *= float64(len(st.opps))
		}
		v += max(once, 0)
	}
	if n := hitTriggers(atk) - declared; n > 0 {
		v += float64(n) * st.w.Hand
	}
	return v
}
