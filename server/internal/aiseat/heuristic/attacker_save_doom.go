package heuristic

// attacker_save_doom.go is #10407, data198's read of the stack for
// CreditAttackerRemoval (attacker_save.go) and AttackerRemovalBigHit
// (attacker_big_hit.go), under Config.PriceStackDoom: an attacker that a
// pending item already removes (stack_doom.go) is out of the combat
// damage coming at the bot before the bot adds removal of its own.
//
// Both credits priced a removal pick by the lethal damage it stops,
// without asking whether the stack already stops it. At a Two-Headed
// Giant table (seed 19820302, turn 11, round 6) Aurelia, the Law Above
// attacked the team on 11 with 11 power. One teammate cast Reality Shift
// at her; the other then cast Go for the Throat at her too, priced
// "cast spell (+20.00)", shieldLethalSave. Go for the Throat resolved
// first, and Reality Shift was countered on resolution: two cards for one
// creature. The removal price already reads the stack (targetValue's
// doomedOnStack gives a doomed pick 0); the save credit did not.
//
// The stack is bet on to resolve, as stack_doom.go's other readers do.

// stackRemovedAttackers is the set of attackers at the bot that the
// stack already removes, nil with Config.PriceStackDoom off or when
// there are none.
func (p *Policy) stackRemovedAttackers(st *state) map[string]bool {
	if !p.cfg.PriceStackDoom || len(st.view.StackItems) == 0 {
		return nil
	}
	var gone map[string]bool
	for i := range st.view.Battlefield.Cards {
		a := &st.view.Battlefield.Cards[i]
		if !st.atUs(a.AttackingTarget) || !st.doomedOnStack(a, p.cfg.PriceStackRemoval, p.cfg.AbilitiesOnStack) {
			continue
		}
		if gone == nil {
			gone = map[string]bool{}
		}
		gone[a.InstanceID] = true
	}
	return gone
}

// withoutStackRemoved splits the attackers the picks remove (skip) into
// what the stack leaves: base, the attackers the stack already removes,
// and full, those with the picks' added. It reports false when the picks
// remove no attacker the stack doesn't already.
func (p *Policy) withoutStackRemoved(st *state, skip map[string]bool) (base, full map[string]bool, ok bool) {
	base = p.stackRemovedAttackers(st)
	full = map[string]bool{}
	for id := range base {
		full[id] = true
	}
	added := false
	for id := range skip {
		if !full[id] {
			full[id], added = true, true
		}
	}
	return base, full, added
}
