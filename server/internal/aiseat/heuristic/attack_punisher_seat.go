package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// attack_punisher_seat.go is Config.PunisherKillsSeat (#6610): a seat an
// attack-count trigger kills needs none of the attackers.
//
// judged-c2e81d24-1541-s0: heuristic3's Aurelia, the Law Above deals 3 to
// each of its opponents when any player attacks with five or more
// creatures, and heuristic2 was on 3. The bot was sending all five of its
// Dragons, one of them at heuristic2, who is dead before blocks: that
// Dragon is removed from combat and wasted.
//
// The trigger resolves in the declare attackers step, so its damage is as
// certain as the count. With the switch on, for a seat such a trigger
// kills (attackPunishGifts, damage less any life the firing gives it):
//
//   - the attacker that brings the count to the trigger's is sent, at
//     another seat, even when the plan would stop one short: it kills a
//     player, as an all-in push does;
//   - an earlier attacker the bot would send at that seat goes elsewhere
//     when the bot's own plan, dry run to its end (dryRunAttack), already
//     sends enough creatures. A plan that stops short of the count is
//     left alone.
//
// A trigger whose damage would kill the bot is never set off for this.

// punisherSeats is the opponents that bringing the bot's attackers to n
// kills before blocks; nil when it kills none, or kills the bot.
func (st *state) punisherSeats(n int) map[string]bool {
	gifts, _ := st.attackPunishGifts(n)
	if len(gifts) == 0 || st.myEval == nil {
		return nil
	}
	dies := func(e *SeatEval) bool {
		g := gifts[e.ID]
		return g != nil && !e.CantLoseLife && !e.NoDamage && e.Life > 0 && g.damage-g.lifeGain >= e.Life
	}
	if g := gifts[st.me]; g != nil && !st.myEval.CantLoseLife && g.damage-g.lifeGain >= st.myEval.Life {
		return nil
	}
	var out map[string]bool
	for _, o := range st.opps {
		if o.Eliminated || !dies(o) {
			continue
		}
		if out == nil {
			out = map[string]bool{}
		}
		out[o.ID] = true
	}
	return out
}

// punisherSeatPick is the attack made in place of the planner's pick d
// (picked false when the planner is done) for the seat an attack-count
// trigger kills, and true when there is one.
func (p *Policy) punisherSeatPick(st *state, moves []legal.Move, d aiseat.Decision, picked bool) (aiseat.Decision, bool) {
	if !p.cfg.PunisherKillsSeat || !p.cfg.AttackPunishers {
		return d, false
	}
	picked = picked && d.Index >= 0 && d.Index < len(moves) && plainAttack(moves[d.Index])
	target := ""
	if picked {
		target = decode[attackParams](moves[d.Index].Params).Target
	}
	n := st.myAttackers()
	able := map[string]bool{}
	for i := range moves {
		if plainAttack(moves[i]) {
			able[decode[attackParams](moves[i].Params).Attacker] = true
		}
	}
	// The count that kills: the next attacker's, else the one that makes
	// the planner's pick a waste.
	at, dead := n+1, st.punisherSeats(n+1)
	if len(dead) == 0 {
		for t := n + 2; picked && t <= n+len(able); t++ {
			if s := st.punisherSeats(t); s[target] {
				at, dead = t, s
				break
			}
		}
	}
	if len(dead) == 0 {
		return d, false
	}
	why := fmt.Sprintf("the %s attacker's trigger kills a seat before blocks", ordinal(at))
	if picked && !dead[target] {
		return aiseat.Decision{Index: d.Index, Reason: d.Reason + ", " + why}, true
	}
	var rest []legal.Move
	var index []int
	elsewhere := map[string]bool{}
	for i := range moves {
		if moves[i].Kind == legal.KindAttack {
			ap := decode[attackParams](moves[i].Params)
			if dead[ap.Target] {
				continue
			}
			if plainAttack(moves[i]) {
				elsewhere[ap.Attacker] = true
			}
		}
		rest, index = append(rest, moves[i]), append(index, i)
	}
	if n+len(elsewhere) < at || (at > n+1 && n+len(p.dryRunAttack(st, *st.view, p.spareMana(st), nil)) < at) {
		return d, false
	}
	if r, ok := p.decideAttack(st, rest); ok && r.Index >= 0 && r.Index < len(rest) && plainAttack(rest[r.Index]) {
		r = aiseat.Decision{Index: index[r.Index], Reason: r.Reason + ", " + why}
		if at > n+1 {
			// A lower count's trigger on the way is priced as ever.
			if _, stop := p.attackPunisherGate(st, moves, r); stop {
				return d, false
			}
		}
		return r, true
	}
	if at > n+1 {
		return d, false
	}
	// The planner wants no attack elsewhere: the one worth the most.
	best, bestVal := -1, 0.0
	for i := range rest {
		if !plainAttack(rest[i]) {
			continue
		}
		ap := decode[attackParams](rest[i].Params)
		atk, def := st.bf[ap.Attacker], st.evals[ap.Target]
		if atk == nil || def == nil {
			continue
		}
		declared, power := declaredAgainst(st, def.ID, p.cfg.FocusNeedsValue)
		v, _ := p.attackValue(st, atk, def, declared, power)
		v -= float64(attackTaxValue(rest[i])) * p.cfg.AttackTaxPenalty
		if best < 0 || v > bestVal {
			best, bestVal = i, v
		}
	}
	if best < 0 {
		return d, false
	}
	return aiseat.Decision{Index: index[best], Reason: "attack: " + why}, true
}
