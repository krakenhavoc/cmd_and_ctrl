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

// hasteTooLate reports that the bot has declared an attacker, so a creature
// given haste now can no longer join the attack.
func (p *Policy) hasteTooLate(st *state) bool {
	if !p.cfg.HasteNeedsOpenAttack || !st.myTurn || st.step != "declare_attackers" {
		return false
	}
	for _, c := range st.bf {
		if c.Controller == st.me && c.AttackingTarget != "" {
			return true
		}
	}
	return false
}
