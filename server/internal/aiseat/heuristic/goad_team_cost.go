package heuristic

// goad_team_cost.go is #10118's Config.TeamGoadPickCost (data165, 2HG).
//
// A goad or suspect trigger's pick (goadTargetsValue) of the bot's own
// creature, or since #8731 (goad_teammate.go) its teammate's, went through
// targetsValue as the bot's own permanent and paid OwnPermanentTarget, a
// pump's +0.40. A pick at an opponent's creature the bot had already
// goaded or suspected scores 0, so once every opposing creature was taken
// the bot picked its own team's:
//
//   - seed 16511000, round 7, seq 744: Vengeful Ancestor's attack trigger
//     goaded the teammate's Vampire token over Olivia, already goaded;
//   - seed 16510000, round 5, seq 433, and round 8, seq 1011: Nelly
//     Borca, with no legal opposing pick, suspected the teammate's Voice
//     of Victory, then its commander Trostani, the first listed among
//     six 1/1 Soldiers that all priced the same.
//
// A goaded creature must attack each combat (CR 701.15b), and a suspected
// one can't block (CR 701.60c): either takes it out of the team's blocks,
// and the team shares one life total (CR 810.4). So at a team table such
// a pick costs the creature's combat value at home: a redundant pick at an
// opponent's creature (0) beats it, and where every pick is the team's the
// cheapest body is taken. A creature the pick already marks (suspected
// again, or goaded by the bot again) costs nothing more.
//
// #10151 (bot332, Config.OwnGoadPickCost): the same holds for the bot's
// own creature at a free-for-all table. In seed 3320302, round 11, seq
// 1682, heuristic0 on 1 life had Nelly Borca's trigger suspect its own
// untapped, vigilant Nelly (+0.40) over four creatures of a seat leaving
// the game that combat (0): a suspected creature stays one that can't
// block, and the next attacker at it had to be chumped with two.

// teamGoadPickCost is what a goad or suspect pick t of the bot's own
// team's creature costs. False when t is not one or the switch is off.
// At a free-for-all table the team is the bot alone (OwnGoadPickCost).
func (st *state) teamGoadPickCost(cfg Config, t targetRef, goads, suspects bool) (float64, bool) {
	if !cfg.TeamGoadPickCost || t.Kind != "card" {
		return 0, false
	}
	c := st.bf[t.ID]
	if c == nil || !isCreature(c) {
		return 0, false
	}
	switch {
	case len(st.mates) > 0:
		if !cfg.TeamLosses || (c.Controller != st.me && !st.goadSparesMate(cfg, c)) {
			return 0, false
		}
	// #10151: at a free-for-all table, the bot's own creature.
	case !cfg.OwnGoadPickCost || c.Controller != st.me:
		return 0, false
	}
	if (suspects && c.Suspected) || (goads && !suspects && st.goadedByMe(t.ID)) {
		return 0, true
	}
	body := *c
	body.Tapped, body.SummoningSick = false, false
	return st.w.CombatValue(&body), true
}
