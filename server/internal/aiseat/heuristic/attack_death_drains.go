package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// attack_death_drains.go is Config.AttackDeathDrainKills (judged106): a
// blocked attacker that dies drains through the bot's own death payoffs.
//
// judged106's Two-Headed Giant seed 10600107, turns 8 and 9: the bot at 29
// had Teysa Karlov, Falkenrath Noble and six 1/1 Vampire tokens, and the
// other team was on 3, then 5, with nine untapped blockers. The block
// model let the nine blockers stop the whole swing, so the bot passed
// twice. But a Vampire either connects for 1 or is blocked and dies, and
// its death drains 2 (the Noble, twice for Teysa). However the defenders
// block, six Vampires take 6.
//
// deathDrainBound is a lower bound on what the swing takes from defender,
// whatever the blocks:
//
//	Σ over the bot's attackers of min(its power, the drain of its death)
//
// An attacker no blocker can block counts its power. One that some
// blocker could stop without killing counts nothing, and so does any
// attacker the defender can block when the drain is 0. Each attacker is
// counted as if the defender could block it on its own, so a defender
// short of blockers only takes more. The drain of one death is what the
// bot's death_payoff rows take from defender's life: each-opponent loss
// and damage for every opponent on that life (both players of a team,
// CR 810.9), and a target drain when defender is the opponent closest to
// dead (where drainTargetValue aims it), times one plus the bot's
// death_extra_triggers. A blocker's own death, and what a trampler
// carries past its blocker, only add to it. It is 0 whenever the count
// could be wrong: a blocker with first strike or double strike could kill
// a payoff before the rest die.
//
// With a free sacrifice outlet on the battlefield it adds nothing: the
// drain line (death_drain.go) already counts every death the bot can make,
// precombat and without a block to wait on, and is the surer kill.
//
// The block model's other bounds stand beside it; the larger counts
// (lethalCombatWith, unblockedPower).

// deathDrainBound is the least the bot's attackers take from defender by
// damage and by the drains of their deaths in the blocks.
func deathDrainBound(st *state, defender string, attackers, blockers []*protocol.CardView) int {
	if st == nil || !st.deathDrainSwing || st.view == nil || defender == st.me {
		return 0
	}
	e := st.evals[defender]
	if e == nil || e.Eliminated {
		return 0
	}
	for _, b := range blockers {
		if firstStrikes(b) {
			return 0
		}
	}
	each, othersOnly, mult, outlet := st.swingDrainRows(defender)
	if each+othersOnly == 0 || outlet {
		return 0
	}
	total := 0
	for _, a := range attackers {
		if a.Controller != st.me || hasKeyword(a, "infect") {
			continue
		}
		power := max(combatPower(a), 0)
		eligible, dies := false, true
		for _, b := range blockers {
			if !couldBlock(st, defender, a, b) {
				continue
			}
			eligible = true
			if !kills(b, a) {
				dies = false
				break
			}
		}
		switch {
		case !eligible:
			total += power
		case dies:
			drain := each
			if !st.drainSource(a) {
				drain += othersOnly
			}
			total += min(power, drain*mult)
		}
	}
	return total
}

// swingDrainRows is what one death of the bot's creature takes from
// defender's life through the bot's death_payoff rows, with their target
// drains when defender is where they go: each is the rows that see any
// death of the bot's, othersOnly the "another creature" rows (Syr
// Konrad), which the attacker that is the source of one is not counted
// for at all. mult is one plus the bot's death_extra_triggers, and outlet
// is a free sacrifice outlet of the bot's on the battlefield.
func (st *state) swingDrainRows(defender string) (each, othersOnly, mult int, outlet bool) {
	onLife := 1
	if st.teamPlay() {
		for _, o := range st.opps {
			if o != nil && !o.Eliminated && o.ID != defender && st.sameTeam(o.ID, defender) {
				onLife++
			}
		}
	}
	aimed := st.closestToDeadFor(st.me, defender) && !st.untargetable(defender)
	mult = 1
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || c.Unimplemented || st.doomedOnStack(c, true, true) {
			continue
		}
		mult += deathExtraTriggers(c)
		outlet = outlet || hasSacrificeOutlet(c)
		for _, r := range deathDrainRows(c) {
			n := r.each * onLife
			if aimed {
				n += r.target
			}
			if r.othersOnly {
				othersOnly += n
			} else {
				each += n
			}
		}
	}
	return each, othersOnly, mult, outlet
}

// drainSource reports whether c carries a death_payoff row that fires
// only on another creature's death.
func (st *state) drainSource(c *protocol.CardView) bool {
	for _, r := range deathDrainRows(c) {
		if r.othersOnly {
			return true
		}
	}
	return false
}
