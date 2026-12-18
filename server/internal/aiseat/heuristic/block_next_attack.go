package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// block_next_attack.go is Config.BlockNextAttack (#6791): spare tokens
// chump when the life this combat leaves is inside the next attack.
//
// decideBlock prices saved damage at the steep desperate rate only when
// the combat itself takes the bot to BlockChumpLife or below. At 53 life
// against ten attackers with 44 power unblocked it read the combat as
// survivable and priced each further chump at the token it costs against
// MarginalLife at 53, so it stopped after three chumps with twenty Warrior
// tokens home (#6791, Dn-9027 / judged-422b22be-2040-s3). The 9 life it
// kept was dead to the same attackers' next swing, and in the game to
// their death and lifegain triggers the same turn.
//
// With the switch on, when the life left after this combat is no more
// than the power now attacking the bot, a block whose new blockers are
// all creature tokens (not a commander) prices the damage it saves as a
// desperate block does (desperateSaved, on the life curve). A creature
// card still chumps only under BlockChumpLife's rule.

// nextAttackLethal reports whether the life left after this combat,
// life less through, is no more than the combat power of incoming.
func (p *Policy) nextAttackLethal(life, through int, incoming map[string]*protocol.CardView) bool {
	if !p.cfg.BlockNextAttack {
		return false
	}
	power := 0
	for _, c := range incoming {
		power += combatPower(c)
	}
	return life-through <= power
}

// allSpareTokens reports whether every creature in cs is a token that is
// not a commander.
func allSpareTokens(cs []*protocol.CardView) bool {
	for _, c := range cs {
		if !c.IsToken || c.IsCommander {
			return false
		}
	}
	return len(cs) > 0
}
