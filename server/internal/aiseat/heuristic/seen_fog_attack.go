package heuristic

// seen_fog_attack.go is Config.AttackPriceReadsSeenFog (#9967 window 2,
// the #8362 look-ahead series, ADR 0247 §3): an ordinary attack at a seat
// whose hand the bot has been shown a castable fog in is priced as the
// damage that never lands.
//
// AttackReadsSeenFog (seen_fog.go, #9262) stopped the all-in swing from
// reading a kill there, and RaceReadsSeenFog (#9457) the two-turn race
// from banking this turn's damage. The attack price itself still paid
// for the damage: in seen_attack_test.go's table, seat 1 on 10 with Holy
// Day seen and a Plains open, the Bear went in at "undefended (threat
// ×0.32) (toward next turn's kill: life 10, reach 8) (needed at home
// −1.83) (+1.36)", giving up its block against seat 2's crack-back for
// damage the fog prevents. The wide swing (attack_wide.go) sent the
// Giant and the Bear at a seat on 7 for "8 through" the same way.
//
// With the switch on, an attack at such a seat this turn keeps no gain
// from its damage: the price is the lower of nothing and what the blocks
// cost it, and none of what rides on the damage connecting is added (the
// threat scale, the focus, the monarch, hit triggers, next turn's kill,
// the commander track). What it costs at home still counts, so a
// creature needed there stays. The wide swing skips the seat. Attack
// triggers, which need no damage, are still priced.
//
// Only what the seat has been shown is read, as seenFog reads it: a hand
// card without KnownByYou, a library and another seat's hand never are
// (TestSeenFogAttackReadsNoHiddenCard).

// foggedAttack reports whether an attack declared now at seat meets a fog
// the bot has seen in that seat's hand and its open mana pays for.
func (p *Policy) foggedAttack(st *state, seat string) bool {
	return p.cfg.AttackPriceReadsSeenFog && !st.laterTurn && st.seenFog(seat)
}

// foggedAttackNote marks an attack price foggedAttack zeroed.
const foggedAttackNote = " (into a seen fog: no damage)"
