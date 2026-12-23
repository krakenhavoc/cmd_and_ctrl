package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// self_attack_tokens.go is Config.SelfAttackTokensInKill (#7205): the
// tokens a creature's OWN attack makes attacking each opponent count in
// the all-in kill check, as attack_tokens.go counts a "whenever you
// attack" row's.
//
// In judged-14dde8be-1593-s0 (seed 285308, round 10) the last opponent was
// on 5 behind two untapped blockers, and the bot had attackers of 3, 3, 2
// and 1 with Sword of the Animist to equip. Ainok Strike Leader makes a
// 1/1 Goblin tapped and attacking each opponent as it attacks, so the
// Sword's +1/+1 on the 2 or on the 1 puts exactly 5 past two blocks, and
// on either 3 only 4. Without the Goblin no host was a kill.
//
// The catalog declares the row as Fires "self_attacks" with CreatureTokens
// and PerOpponent. It counts only for a creature that is in the swing: one
// still able to join it, or one already sent at this seat whose tokens are
// not on the battlefield yet. Each token is a 1/1, attack_tokens.go's
// lower bound.

// selfAttackTokens is the tokens the attackers' own "whenever this
// creature attacks" rows add to a swing at def, as 1/1 stand-ins.
func (st *state) selfAttackTokens(def string, attackers []*protocol.CardView) []*protocol.CardView {
	var out []*protocol.CardView
	for _, c := range attackers {
		if c.Unimplemented || c.AttackingTarget != "" && st.tokenAttacking(def) {
			continue
		}
		for ri := range c.AbilityRows {
			r := &c.AbilityRows[ri]
			pp := r.Purpose
			if r.Kind != "triggered" || pp == nil || pp.Fires != "self_attacks" || !pp.PerOpponent {
				continue
			}
			for k := 0; k < pp.CreatureTokens; k++ {
				out = append(out, &protocol.CardView{
					InstanceID:      fmt.Sprintf("self-attack-token:%s:%d:%d", c.InstanceID, ri, k),
					Name:            "Token",
					Controller:      st.me,
					Owner:           st.me,
					TypeLine:        "Token Creature",
					Power:           1,
					Toughness:       1,
					IsToken:         true,
					Tapped:          true,
					AttackingTarget: def,
				})
			}
		}
	}
	return out
}

// tokenAttacking reports whether a creature token of the bot's is already
// attacking def: the trigger may have resolved, and counting its token
// again would call a swing lethal that is not.
func (st *state) tokenAttacking(def string) bool {
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me && c.IsToken && isCreature(c) && c.AttackingTarget == def {
			return true
		}
	}
	return false
}
