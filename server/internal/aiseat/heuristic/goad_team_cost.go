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
// again, or goaded by the bot again) costs nothing more. A free-for-all
// table (no teammates on the wire) is unchanged.

// teamGoadPickCost is what a goad or suspect pick t of the bot's own
// team's creature costs. False when t is not one, the table has no
// teams, or the switch is off.
func (st *state) teamGoadPickCost(cfg Config, t targetRef, goads, suspects bool) (float64, bool) {
	if !cfg.TeamGoadPickCost || !cfg.TeamLosses || len(st.mates) == 0 || t.Kind != "card" {
		return 0, false
	}
	c := st.bf[t.ID]
	if c == nil || !isCreature(c) || (c.Controller != st.me && !st.goadSparesMate(cfg, c)) {
		return 0, false
	}
	if (suspects && c.Suspected) || (goads && !suspects && st.goadedByMe(t.ID)) {
		return 0, true
	}
	body := *c
	body.Tapped, body.SummoningSick = false, false
	return st.w.CombatValue(&body), true
}
