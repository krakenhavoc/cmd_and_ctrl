package heuristic

// shield_keep.go is #9908's Config.KeepShields: a team shield is kept for
// a save worth it, as a counter is (counter_threat.go's keepsCounter) and
// an instant answer is (keep_answers.go).
//
// A spell that shields the bot's whole side (Heroic Intervention,
// Teferi's Protection, Flawless Maneuver, Dawn's Truce) was cast whenever
// its save cleared the card (shieldCastValue). In seed 288205, turn 14,
// group-hug cast Heroic Intervention to save seven 1/2 Spider tokens
// from combat damage, about 3.8, while the last opponent held five cards:
// the hand a wipe comes from.
//
// So a shield's save below KeepShieldThreat × threatsToCome is no reason
// to cast it while an opponent holds a card. It is priced as a shield
// that saves nothing (shieldIdle), so the card stays in hand. It is never
// kept when it saves the bot's commander, against a sweep on the stack
// (the card it would be kept for), nor for a lethal save
// (shieldLethalSave clears any bar).

// keepShieldThreat is Config.KeepShieldThreat's default: KeepCounterThreat's
// bar. It sits between seed 288205's seven 1/2 tokens (about 3.8) and
// Heroic Intervention's saves of Titania from Path to Exile (about 5.0)
// and of Avenger of Zendikar from Swords to Plowshares (about 7.5).
const keepShieldThreat = 4.0

// keepsShield reports whether a team shield whose save here is `saved`
// is kept for a bigger one.
func (p *Policy) keepsShield(st *state, saved float64) bool {
	if !p.cfg.KeepShields || p.cfg.KeepShieldThreat <= 0 || saved >= shieldLethalSave || !st.opponentsHoldCards() {
		return false
	}
	if saved >= p.cfg.KeepShieldThreat*st.threatsToCome() {
		return false
	}
	return !p.shieldMeetsItsMoment(st)
}

// shieldMeetsItsMoment reports whether the window is one a team shield is
// never kept through: one of the bot's commanders is threatened, by an
// item on the stack (state.threatsTo) or, once blockers are declared, by
// combat damage (combatDeath), or a sweep on the stack threatens any of
// its creatures. The sweep is the card it would be kept for.
func (p *Policy) shieldMeetsItsMoment(st *state) bool {
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || !isCreature(c) {
			continue
		}
		if len(st.view.StackItems) > 0 {
			if t, ok := st.threatsTo(c, p.cfg.RemovalConfidence); ok && (t.sweep || c.IsCommander) {
				return true
			}
			continue
		}
		if !c.IsCommander {
			continue
		}
		if _, _, dies := combatDeath(st, c); dies {
			return true
		}
	}
	return false
}
