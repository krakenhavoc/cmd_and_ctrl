package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// star_ally_chip.go — #10183 (data172, Config.StarAllyChipAttacks).
//
// ADR 0252 §6: at a Star table the bot attacks an ally only with a
// lethal swing at a racing ally (StarRacingAllyWeight), or once the
// aggression rotation has turned to that ally after three ineffective
// turns into its enemies' blockers. The attack pricer still paid an
// ally of convenience (both of its own enemies still in) "undefended"
// and "free damage": StarAllyWeight scaled the threat, but the hit
// stayed above zero. In 40 Star games the bot declared 96 such attacks,
// 54 of them "free damage" at +0.03 to +0.81 (seed 17230201 round 4:
// Y'shtola, Night's Blessed at an ally while its enemies sat at 38 and
// 40). That damage wins the bot nothing; it weakens a player whose own
// enemies include one of the bot's enemies.
//
// starChipSpared is the allies of convenience the bot declares no
// attack at this turn; bufferSafeMoves drops those attacks, so holding
// the creature back is what is left. An attacker whose own attack
// triggers price above zero (attackTriggerValue) still may: the swing
// is for the trigger (starChipForTrigger). Planeswalker and battle attacks name the
// permanent, not the seat, and are unchanged.

// starChipSpared reports the allies of convenience that are not the
// aggression rotation's focus. Nil when there are none.
func (p *Policy) starChipSpared(st *state) map[string]bool {
	if !p.cfg.StarAware || !p.cfg.StarAllyChipAttacks || len(st.opps) == 0 {
		return nil
	}
	var out map[string]bool
	for _, o := range st.opps {
		if starAllyOfConvenience(o) && !o.Eliminated {
			if out == nil {
				out = map[string]bool{}
			}
			out[o.ID] = true
		}
	}
	if out == nil {
		return nil
	}
	// The rotation's pick is the one decideAttackAny reads next; within
	// a turn a second pick returns the same seat and changes nothing.
	delete(out, p.agg.pick(st.turn, p.focusCandidates(st)))
	if len(out) == 0 {
		return nil
	}
	return out
}

// starChipForTrigger reports whether moves[i], an attack at an ally of
// convenience, is kept for its attacker's own attack triggers. #10453
// (data204, Star seed 20410300 seq 764): Adeline, Resplendent Cathar
// (6/4) went at an ally on 40 "(attack triggers +2.00)", although her
// "whenever you attack" Human comes whichever player she attacks and an
// enemy's two blockers could neither kill her nor survive her. So the
// exception holds only when no attack by the same creature at another
// player, one the bot may attack (an enemy, or a racing ally), earns at
// least the same triggers as safely: no blocker there, or none that
// profits alone or kills it in a gang. A trigger that needs the ally as
// its defender prices below the ally's there and keeps today's answer.
func (p *Policy) starChipForTrigger(st *state, moves []legal.Move, i int, chips, kings, buffers map[string]bool) bool {
	ap := decode[attackParams](moves[i].Params)
	atk := st.bf[ap.Attacker]
	v := p.attackTriggerValue(st, atk, ap.Target)
	if v <= 0 {
		return false
	}
	for j := range moves {
		if j == i || moves[j].Kind != legal.KindAttack || moves[j].Cost != nil && moves[i].Cost == nil {
			continue
		}
		alt := decode[attackParams](moves[j].Params)
		if alt.Attacker != ap.Attacker || alt.Target == ap.Target || chips[alt.Target] || kings[alt.Target] || buffers[alt.Target] {
			continue
		}
		if def := st.evals[alt.Target]; def == nil || def.Eliminated {
			continue
		}
		if p.attackTriggerValue(st, atk, alt.Target) >= v && st.safeSwingAt(alt.Target, atk) {
			return false
		}
	}
	return true
}

// safeSwingAt reports whether atk attacking seat defender survives any
// block there and no blocker gains by blocking it: none can, or each
// dies blocking it alone and together they cannot kill it.
func (st *state) safeSwingAt(defender string, atk *protocol.CardView) bool {
	if st.noBlockerFor(defender, atk) {
		return true
	}
	if !st.noProfitableBlockFor(defender, atk) {
		return false
	}
	var blockers []*protocol.CardView
	for _, b := range defenderBlockers(st, defender) {
		if couldBlock(st, defender, atk, b) {
			blockers = append(blockers, b)
		}
	}
	return len(blockers) < 2 || !gangKills(atk, blockers)
}
