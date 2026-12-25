package heuristic

// plan_storm.go is Config.PlanStormLast (#8330, bot138): a spell with
// storm goes after the other casts of the turn plan.
//
// Storm copies a spell once for each other spell cast before it this turn
// (CR 702.40a), so a spell cast before it is a copy and one cast after it
// is not. Nothing on the wire said a spell had storm, so §4's order took
// it by value like any other spell, and the plan cast it first. In
// bot138's games four of ten storm casts came before another of the
// turn's own casts: seed 13800001 round 9 and seed 13810010 round 5 cast
// Elemental Eruption and then Winged Boots (one 4/4 Dragon, not two), and
// seed 13810000 round 6 cast it before Grapeshot (a Dragon short for one
// more damage).
//
// Purpose.Storm now says so (read off the card's rows, never declared),
// and such a member goes after the rest, beside a counted draw
// (planCountedDrawClass) and before a whole-hand discard, which would
// throw it away. Only the order moves: which casts the plan holds and what
// each is worth are unchanged.

// planStormClass is the place in §4's order of a storm spell: after the
// other spells, with a counted draw.
const planStormClass = planCountedDrawClass

// orderStormLast moves each candidate with storm after the other casts.
func (p *Policy) orderStormLast(cands []*planCandidate) {
	if !p.cfg.PlanStormLast {
		return
	}
	for _, c := range cands {
		if c.sweep || c.card == nil || c.card.Purpose == nil || c.card.Purpose.Storm == 0 {
			continue
		}
		c.class, c.baseClass = max(c.class, planStormClass), max(c.baseClass, planStormClass)
	}
}
