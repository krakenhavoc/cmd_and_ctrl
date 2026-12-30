package heuristic

// haste_window.go is Config.HasteNeedsOpenAttack (#7150): haste for a
// summoning-sick creature is worth its attack only while the creature could
// still be declared once the haste resolves.
//
// In the bot's own declare-attackers step it can activate a row beside the
// attacks it has not declared, but the row resolves only after every player
// passes, and the bot's pass with an attacker declared ends the declaration
// (CR 508.1, #3621): the engine refuses a later attacker. So Shifting
// Ceratops' "{G}: ... haste" was priced at an attack it could never make
// (+1.20 in judged-877466f0-1575-s0, under the instant bar only because the
// Ceratops is no bigger). With nothing declared yet the pass leaves the
// declaration open and the haste is in time, as it is in the main phase and
// at the beginning of combat. Off (BaselineConfig), every haste grant before
// blocks counts.

//
// Config.LockedAttackGrants (#3615 data129) widens the same reading to every
// grant on a creature of the bot's that is not attacking, the haste of a
// summoning-sick one staying HasteNeedsOpenAttack's. With one creature
// attacking, any action locks the declaration in, an activation included
// (game.commitAttackDeclarationLocked runs at the top of the state checks),
// so the creature can't attack this combat. pumpAttackGain priced such a
// grant by the attack it would add, because beforeAttackers is true for the
// whole step. In data129's heads-up seed 12910702
// (lcc-explorers-of-the-deep against otc-desert-bloom, round 12), Thassa
// attacked alone for the kill and the bot then paid {1}{U} three times, at
// +26.80, +26.80 and +26.50, to make Svyelun, Hakbal and World Breaker
// unblockable. The first activation closed the declaration with eight
// attacks still on offer, and none of the three attacked.

// hasteTooLate reports that the bot has declared an attacker, so a creature
// given haste now can no longer join the attack.
func (p *Policy) hasteTooLate(st *state) bool {
	return p.cfg.HasteNeedsOpenAttack && st.ownAttackerDeclared()
}

// grantTooLate reports that the bot has declared an attacker, so a grant
// now on a creature that is not attacking adds no attack
// (Config.LockedAttackGrants).
func (p *Policy) grantTooLate(st *state) bool {
	return p.cfg.LockedAttackGrants && st.ownAttackerDeclared()
}

// ownAttackerDeclared reports whether a creature of the bot's is attacking
// in its own declare-attackers step.
func (st *state) ownAttackerDeclared() bool {
	if !st.myTurn || st.step != "declare_attackers" {
		return false
	}
	for _, c := range st.bfCards() {
		if c.Controller == st.me && c.AttackingTarget != "" {
			return true
		}
	}
	return false
}
