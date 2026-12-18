package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// saddle_attack.go is #6851's Config.PriceSaddleAttacks: a saddle of the
// bot's own Mount on its own turn, before attackers, priced by what the
// Mount's "attacks while saddled" rows pay.
//
// Saddle taps creatures with total power N or more to make the Mount
// saddled until end of turn (CR 702.171a), and the only thing that buys
// is its "whenever it attacks while saddled" trigger. #6663's crew price
// (crew_attack.go) leaves saddle out, so a saddle kept the flat activation
// price less its saddlers, and in round 12 Autarch Mammoth's Saddle 5 was
// offered in 59 windows and taken in none, with 16 to 64 untapped power
// that was not going to attack.
//
// Now, in the bot's precombat main phase and beginning of combat, a
// saddle of a Mount that is not saddled and could attack is worth one
// firing of each of its triggered rows declared Fires "saddled_attacks"
// (firingValue: Autarch Mammoth's 3/3 Elephant), in place of ActivateBase,
// as long as the Mount's attack with that payoff is worth sending. The
// saddlers are charged as crew is: tapCreatureCost, the attack each gives
// up before combat and the blocker. Every other window keeps the old
// price.

// saddleAttackValue prices a saddle of the bot's own Mount by the
// payoff its saddled attack makes. False when the Config, the row or the
// window does not price one.
func (p *Policy) saddleAttackValue(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView) (float64, bool) {
	if !p.cfg.PriceSaddleAttacks || src == nil || row == nil || !row.Saddle || src.Controller != st.me || !st.myTurn {
		return 0, false
	}
	if st.step != "precombat_main" && st.step != "begin_combat" {
		return 0, false
	}
	if src.Saddled || !couldAttack(src) {
		return 0, true
	}
	pay := 0.0
	for i := range src.AbilityRows {
		r := &src.AbilityRows[i]
		if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.Fires == "saddled_attacks" {
			pay += st.firingValue(p.cfg, r.Purpose) + st.declaredTokenBodies(p.cfg, r.Purpose)
		}
	}
	if pay <= 0 {
		return 0, false
	}
	// The Mount must attack for the payoff: an attack that loses more
	// than it pays is not made.
	best := -1e9
	for _, o := range st.opps {
		if a, _ := p.attackValue(st, src, o, 0, 0); a > best {
			best = a
		}
	}
	if best+pay <= 0 {
		return 0, true
	}
	return pay, true
}

// declaredTokenBodies is what a row's creature tokens of a declared size
// are worth as bodies beyond the flat token weight firingValue already
// counts for each.
func (st *state) declaredTokenBodies(cfg Config, pp *protocol.PurposeView) float64 {
	if pp.CreatureTokens <= 0 || pp.CreatureTokenPower+pp.CreatureTokenToughness <= 0 {
		return 0
	}
	token := protocol.CardView{Power: pp.CreatureTokenPower, Toughness: pp.CreatureTokenToughness, IsToken: true,
		TypeLine: "Token Creature", Controller: st.me}
	return float64(pp.CreatureTokens) * max(st.w.CreatureValue(&token)-cfg.TokenWeight, 0)
}
