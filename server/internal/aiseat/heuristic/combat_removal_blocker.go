package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// combat_removal_blocker.go is #9469's Config.CombatRemovalSparesTheirBlocker:
// a Labyrinth of Skophos row spent on an opponent's blocker in a fight between
// two other seats is worth the damage it lets through, which is mostly none.
//
// combat_removal_pick.go (#8302) declines the row at an opponent's attacker
// aimed elsewhere, and left every blocker at its removal price. In seed
// 13570402, turn 7, seat 3's Pyrogoyf had been chump-blocked by seat 1's Beast
// Whisperer, and seat 2, not in the fight, paid {4} to take the Beast Whisperer
// out of it (+3.34). An attacker stays blocked when its blocker leaves combat
// (CR 509.1h), so nothing got through, and seat 1 kept its card-draw engine.
//
// With the switch on, a pick of an opponent's creature blocking an attacker
// that is not the bot's team's is worth the damage that trample then takes to
// the player attacked (CR 702.19e), at DamageToOpponent a point and LethalBonus when it
// kills, less the blocker when the fight would have killed it. When that is
// nothing the activation is declined. A blocker in front of the bot's or its
// teammate's attacker, a blocker of the bot's team's, and every attacker keep
// the price they had.

// theirBlockerRemoval is what a combat removal row gives the bot when every
// pick is a blocker of an opponent's in front of another opponent's attacker.
// ok is false for any other pick, and with the switch off.
func (p *Policy) theirBlockerRemoval(st *state, targets []targetRef) (float64, bool) {
	if !p.cfg.CombatRemovalSparesTheirBlocker || len(targets) == 0 {
		return 0, false
	}
	var v float64
	for _, t := range targets {
		c := st.bf[t.ID]
		if t.Kind == "player" || c == nil || st.ally(c.Controller) || c.AttackingTarget != "" {
			return 0, false
		}
		blocked := blockedBy(c)
		if len(blocked) == 0 {
			return 0, false
		}
		for _, id := range blocked {
			a := st.bf[id]
			if a == nil {
				continue // it blocks nothing any more
			}
			if st.ally(a.Controller) {
				return 0, false
			}
			v += p.tramplePast(st, a, c)
			if len(blockersOn(st, id)) == 1 && damageKills(a, c, st.combatDamageLeft(a, c, false)) {
				// The fight would have killed it, and it lives.
				v -= p.cfg.RemovalConfidence * st.w.CreatureValue(c)
			}
		}
	}
	return v, true
}

// blockedBy is the attackers c blocks.
func blockedBy(c *protocol.CardView) []string {
	if len(c.BlockingTargets) > 0 {
		return c.BlockingTargets
	}
	if c.BlockingTarget != "" {
		return []string{c.BlockingTarget}
	}
	return nil
}

// tramplePast is what the damage attacker a deals the opponent it attacks past
// its other blockers, once c is gone, is worth over what gets past them now.
func (p *Policy) tramplePast(st *state, a, c *protocol.CardView) float64 {
	o := st.evals[a.AttackingTarget]
	if st.step != "declare_blockers" || o == nil || o.Eliminated || o.CantLoseLife || st.ally(a.AttackingTarget) || !hasKeyword(a, "trample") {
		return 0
	}
	rest := combatDamage(a)
	for _, b := range blockersOn(st, a.InstanceID) {
		if b.InstanceID != c.InstanceID {
			rest -= trampleAbsorbs(a, b)
		}
	}
	after := max(rest, 0)
	before := max(rest-trampleAbsorbs(a, c), 0)
	v := p.cfg.DamageToOpponent * float64(min(after, o.Life)-min(before, o.Life))
	if after >= o.Life && before < o.Life {
		v += p.cfg.LethalBonus
	}
	return v
}

// trampleAbsorbs is the damage trampler a must assign blocker b before the
// rest goes past it (CR 702.19b).
func trampleAbsorbs(a, b *protocol.CardView) int {
	if hasKeyword(a, "deathtouch") {
		return 1
	}
	return max(effectiveToughness(b), 0)
}
