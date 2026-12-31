package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attacker_big_hit.go is Config.AttackerRemovalBigHit (#10348): removal
// at an attacker in an opponent's declare attackers step is credited
// with the big hit it stops, even while the bot has an untapped
// creature that could block.
//
// #7089's credit (attacker_save.go) reads the combat damage only once
// the blocks are known, so in the declare attackers step, with a
// blocker at home, a kill was priced by the attacker's body alone.
// judged158's seed 15840000 (table F4, round 12, seq 2093):
// m3c-eldrazi-incursion on 18 life, Ulalek (2/5) untapped and Beast
// Within in hand, was attacked by Worldspine Wurm (15/15 trample),
// Experiment Twelve (8/8) and a face-down 2/2. Beast Within went at
// Experiment Twelve (+9.01); at the Wurm it was −6.43, because the
// Wurm's death makes three 5/5 tokens (victim_dies.go). The Wurm hit for
// 15 and the Ballista pinged the rest.
//
// The owner's call on #10348 (12-30): count the damage the kill stops
// when it is lethal or about 40% or more of the bot's life, the same
// share as #10137's Shredder chump (BlockHalverChumpShare). Smaller hits
// keep #7089's rule. The damage is read after the bot's best blocks
// (bestBlockedDamage): each untapped creature of the bot's blocks the
// attacker it stops the most damage from. The kill is credited what the
// life it keeps is worth on the evaluation's curve
// (Weights.LifeCostValue), and shieldLethalSave on top, as #7089's
// credit is, when the hit it stops was lethal. Lethal counts the
// opponents' ping reach on the board (opponentPingReach, fateful_hour.go:
// a Walking Ballista's counters), which #10348 asked to settle here: a
// kill that leaves the bot inside that reach saves nothing, and one that
// takes it out of reach is a save. In seed 15840000 Experiment Twelve
// tramples too, so Ulalek's best block stops 5 of either: 20 is coming
// at 18, and dsc-jump-scare's untapped Ballista has 6 counters. The
// Wurm's kill leaves 5 + 6, and the bot lives; Experiment Twelve's
// leaves 12 + 6, and it dies. Damage the bot dies to either way earns
// nothing.

// attackerBigHitSave is Config.AttackerRemovalBigHit's credit for the
// move's picks.
func (p *Policy) attackerBigHitSave(st *state, targets []targetRef, entryOf func(targetRef) *protocol.TargetPurposeView, source *protocol.CardView) float64 {
	if !p.cfg.AttackerRemovalBigHit || st.myTurn || st.step != "declare_attackers" ||
		st.myEval == nil || st.myEval.CantLoseLife || st.myEval.Life <= 0 {
		return 0
	}
	skip := p.removedAttackers(st, targets, entryOf, source)
	if len(skip) == 0 {
		return 0
	}
	// #10407 (attacker_save_doom.go): what the stack already removes is gone.
	base, full, ok := p.withoutStackRemoved(st, skip)
	if !ok {
		return 0
	}
	life := st.myEval.Life
	with, without := st.bestBlockedDamage(base), st.bestBlockedDamage(full)
	if with <= without {
		return 0
	}
	// The opponents' pings (opponentPingReach) finish what combat leaves.
	reach := st.opponentPingReach()
	if without+reach >= life {
		return 0
	}
	saved := st.w.LifeCostValue(life, min(with, life)) - st.w.LifeCostValue(life, without)
	if with+reach >= life {
		return shieldLethalSave + saved
	}
	if float64(with-without) < p.cfg.BlockHalverChumpShare*float64(life) {
		return 0
	}
	return saved
}

// bestBlockedDamage is the combat damage coming at the bot from the
// attackers not in skip once the bot's untapped creatures have made
// their best blocks: one blocker an attacker, each taking the attacker
// it stops the most damage from, the biggest saving first. A menace
// attacker is left unblocked: one blocker can't block it.
func (st *state) bestBlockedDamage(skip map[string]bool) int {
	var atks, blks []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		switch {
		case st.atUs(c.AttackingTarget) && !skip[c.InstanceID] && !st.leavesCombat(c.InstanceID):
			atks = append(atks, c)
		case c.Controller == st.me && isCreature(c) && !c.Tapped:
			blks = append(blks, c)
		}
	}
	through := make([]int, len(atks))
	dmg := 0
	for i, a := range atks {
		through[i] = blockedThrough(a, blockersOn(st, a.InstanceID))
		dmg += through[i]
	}
	blocked := make([]bool, len(atks))
	used := make([]bool, len(blks))
	for {
		bi, ai, best := -1, -1, 0
		for j, b := range blks {
			if used[j] {
				continue
			}
			for i, a := range atks {
				if blocked[i] || through[i] <= 0 || hasKeyword(a, "menace") || !couldBlock(st, st.me, a, b) {
					continue
				}
				if s := through[i] - blockedThrough(a, []*protocol.CardView{b}); s > best {
					bi, ai, best = j, i, s
				}
			}
		}
		if bi < 0 {
			return dmg
		}
		used[bi], blocked[ai] = true, true
		dmg -= best
	}
}

// blockedThrough is the combat damage attacker a deals the bot past
// blockers: all of it unblocked, and a trampler's excess when blocked.
func blockedThrough(a *protocol.CardView, blockers []*protocol.CardView) int {
	if len(blockers) == 0 {
		return combatDamage(a)
	}
	d := connects(a, blockers)
	if hasKeyword(a, "double strike") {
		d *= 2
	}
	return d
}
