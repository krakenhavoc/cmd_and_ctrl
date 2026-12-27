package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_walker_sure.go is Config.WalkerKillBeforeAttrition (#7611): a
// planeswalker one attacker certainly kills is killed before an attrition
// plan is made.
//
// The attrition plan (attrition.go) prices seats only, and decideAttack
// asks for it before it prices any one attack. So with an exchange or two
// to play out against a seat, the bot never read the price of an attack at
// a planeswalker. Beast Whisperer added 2 damage to a player on 37 whose
// board was tapped, with that player's Garruk, Cursed Huntsman on 2 loyalty
// (judged-90083d92-1256-s3), and a face-down 2/2 went at a player on 16
// past Elspeth, Storm Slayer on 2 (judged-b23915b1-975-s0).
// walkerGangAttack (#7332) already goes ahead of the plan, but it leaves a
// walker one attacker kills alone to the ordinary price, which the plan
// then hides.
//
// The kill is certain when the attacker alone deals the planeswalker the
// loyalty it has left and nothing untapped at its controller's seat can
// block it, or when it tramples over everything that can
// (Config.TramplersKillWalkers). The attack still pays the ordinary walker price's costs
// (walkerAttack: the reserve, the attack tax, what the attacker is worth
// at home), and gives up the damage it would deal a player. The all-in
// kill and the two-turn race still come first: they end the game.

// sureWalkerKill is the best attack that certainly kills an opponent's
// planeswalker, if it is worth more than passing.
func (p *Policy) sureWalkerKill(st *state, moves []legal.Move, home []*protocol.CardView, keepHome, bodies int) (aiseat.Decision, bool) {
	if !p.cfg.WalkerKillBeforeAttrition || !p.cfg.AttackPlaneswalkers {
		return aiseat.Decision{}, false
	}
	best, bestVal, bestReason := -1, 0.0, ""
	for i := range moves {
		if !plainAttack(moves[i]) {
			continue
		}
		ap := decode[attackParams](moves[i].Params)
		atk, w := st.bf[ap.Attacker], st.bf[ap.Target]
		if atk == nil || w == nil || st.evals[ap.Target] != nil || !isType(w, "planeswalker") ||
			w.Controller == st.me || protectedFrom(w, atk) {
			continue
		}
		// #9180: or kills it past everything that can
		// (attack_walker_trample.go).
		blockers, _, _ := p.walkerBlockers(st, atk, w)
		up, certain := p.certainWalkerKill(st, atk, w, blockers)
		if !certain {
			up = atk
			left := gangLoyaltyLeft(st, w, atk, 0)
			if canBeBlockedAt(st, w.Controller, atk) || left <= 0 || combatPower(atk) < left {
				continue
			}
		}
		v, reason, ok := p.walkerAttack(st, moves[i], atk, home, nil, nil, keepHome, bodies)
		if !ok {
			continue
		}
		v -= float64(combatPower(up)) * p.cfg.DamageToOpponent
		if best < 0 || v > bestVal {
			best, bestVal, bestReason = i, v, reason
		}
	}
	if best < 0 || bestVal <= p.cfg.PassThreshold {
		return aiseat.Decision{}, false
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("attack: %s, before an attrition plan (+%.2f)", bestReason, bestVal)}, true
}
