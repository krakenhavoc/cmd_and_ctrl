package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// attack_hit_triggers.go: an attack at a player that connects is worth
// the attacker's own "deals combat damage to a player" triggers
// (Config.AttackPricesHitTriggers, #7351).
//
// attackValueOf prices an attack at a player by its damage and the
// blocks it meets, so a 1-power attacker's hit was worth one point of
// life. An attack at a planeswalker (attack_walker.go) is priced as
// removal, so it won: Yuriko, the Tiger's Shadow took 1 of Nissa's 8
// loyalty (+7.03) when neither opponent had a blocker and its reveal
// and drain needed a player (judged-02a5dffd-1664-s1). Combat damage to
// a planeswalker is not damage to a player (CR 120.3c), so no such
// trigger fires on it.
//
// The trigger is counted only where the attack connects: no blocker
// that could stop it, or none that profits from the block. A blocked
// attacker deals its damage to the blocker (CR 510.1c), and the
// defender's best block is already in the price.

// hitTriggerValue is what atk's hit triggers add to an attack at a
// player whose price attackValueOf gave as reason. Zero when the switch
// is off, when the attack can be blocked at a profit, or when the
// attacker has no such trigger.
func (p *Policy) hitTriggerValue(st *state, atk *protocol.CardView, reason string) float64 {
	if !p.cfg.AttackPricesHitTriggers || atk == nil || combatPower(atk) <= 0 {
		return 0
	}
	if !attackConnects(reason) {
		return 0
	}
	ninja := hitTriggers(atk) > 0
	v := 0.0
	for _, r := range atk.AbilityRows {
		if r.Kind != "triggered" {
			continue
		}
		switch {
		case r.Purpose != nil && r.Purpose.Fires == "combat_damage_to_player":
			once := st.firingValue(p.cfg, r.Purpose)
			if r.Purpose.PerOpponent {
				once *= float64(len(st.opps))
			}
			v += once
		case ninja:
			// ninjutsu.go's reading: a Ninja's triggered row is, card
			// for card, its hit trigger, priced at a card.
			v += st.w.Hand
		}
	}
	return v
}

// attackConnects reports whether an attack attackValueOf priced with this
// reason meets no block that stops it at a profit.
func attackConnects(reason string) bool {
	switch withoutSweepNote(reason) {
	case "undefended", "outnumbers their blockers", "blockers can't profit", "lethal, unblockable":
		return true
	}
	return false
}

// hitForgone is the most atk's hit triggers would pay at an opponent it
// could attack instead of a planeswalker: what an attack at the
// planeswalker gives up, since its damage to the walker fires none of
// them. Zero when the switch is off or no opponent's attack connects.
func (p *Policy) hitForgone(st *state, atk *protocol.CardView) float64 {
	if !p.cfg.AttackPricesHitTriggers || atk == nil {
		return 0
	}
	best := 0.0
	for _, o := range st.opps {
		if o == nil || o.Eliminated || o.NoDamage {
			continue
		}
		declared, declaredPower := declaredAgainst(st, o.ID, p.cfg.FocusNeedsValue)
		_, reason := p.attackValueOf(st, atk, o, defenderBlockers(st, o.ID), declared, declaredPower)
		best = max(best, p.hitTriggerValue(st, atk, reason))
	}
	return best
}
