package heuristic

import (
	"fmt"
	"sort"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// dead_anyway.go is Config.DeadAnywayAttacks (#6724, #6791): the
// swing that is the bot's only out.
//
// With one opponent left, the attack price weighs what each attacker
// is worth at home (keepValue) and what a block costs it. Both assume
// the bot lives to use what it keeps. Two judged positions had it
// pass where it could not:
//   - judged-127a9d40-2445-s0: Kynaios and Tiro at 7 life, the last
//     opponent on 1 with Atraxa, a 7/7 land and a 3/2 to swing back.
//     Kynaios blocks one of them, and the other two kill the bot.
//   - judged-74ce2d84-1903-s1: 11 life against 14 flying power, no
//     flier or reach at home, the last opponent on 4 with six
//     untapped blockers against Hakbal, Tireless Tracker and Merrow
//     Reejerey.
//
// When the crack-back with every creature the bot can still keep home
// kills it (crackBackThreat's killers: the opponent swings everything,
// each blocker stops one attacker), nothing kept home buys a turn. The
// bot then sends every attacker with power at the last opponent, the
// biggest first, as long as the swing's power reaches the opponent's
// life: a misblock, or a blocker the bot cannot see, is its only way
// to win. A seat that can't lose life or take damage is left alone,
// and so is a swing that could not kill even unblocked.
func (p *Policy) deadAnywayAttack(st *state, moves []legal.Move) (aiseat.Decision, bool) {
	if !p.cfg.DeadAnywayAttacks || st.myEval == nil || st.myEval.CantLoseLife {
		return aiseat.Decision{}, false
	}
	// #9575 (team_last_chance.go): or both players of the last team.
	defs := hittable(p.lastOpponents(st))
	if len(defs) == 0 || defs[0].Life <= 0 {
		return aiseat.Decision{}, false
	}
	life := defs[0].Life
	if p.crackBackKillers(st, homeBlockers(st)) == 0 {
		return aiseat.Decision{}, false
	}
	type cand struct {
		i   int
		atk *protocol.CardView
	}
	var cands []cand
	// power is the swing's damage if nothing blocks: the attackers
	// already declared at the seat and every one still to declare, the
	// teammate's with them.
	power := st.mateSwingPower(defs)
	seen := map[string]bool{}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me && isCreature(c) && isSeat(defs, c.AttackingTarget) {
			seen[c.InstanceID] = true
			power += max(combatPower(c), 0)
		}
	}
	for i := range moves {
		if !plainAttack(moves[i]) || attackTaxValue(moves[i]) > 0 {
			continue
		}
		ap := decode[attackParams](moves[i].Params)
		atk := st.bf[ap.Attacker]
		if atk == nil || !isSeat(defs, ap.Target) || combatPower(atk) <= 0 {
			continue
		}
		if !seen[atk.InstanceID] {
			seen[atk.InstanceID] = true
			power += combatPower(atk)
		}
		cands = append(cands, cand{i, atk})
	}
	if len(cands) == 0 || power < life {
		return aiseat.Decision{}, false
	}
	sort.SliceStable(cands, func(a, b int) bool { return combatPower(cands[a].atk) > combatPower(cands[b].atk) })
	return aiseat.Decision{
		Index:  cands[0].i,
		Reason: fmt.Sprintf("attack: dead to the crack-back anyway, the swing is the only out (%d power at %d life)", power, life),
	}, true
}
