package heuristic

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
// is for the trigger. Planeswalker and battle attacks name the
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
