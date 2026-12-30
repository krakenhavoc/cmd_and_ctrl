package heuristic

import "strings"

// early_death_growth.go is #6700's Config.EarlyDeathGrowth: a blocker
// the bot sacrifices before combat damage is not free when its death
// grows the attackers that are still to hit it.
//
// In #3615's round 9 (`judged-babdf269-1398-s1`) the bot blocked with
// Meren of Clan Nel Toth, which the attacker kills, and in the declare
// blockers step sacrificed it to Umbral Collar Zealot for a surveil
// (sacrifice.go's "dying anyway"). The attacking seat's Cordial Vampire
// ("whenever this creature or another creature dies, put a +1/+1 counter
// on each Vampire you control") then put a counter on each of its five
// unblocked Vampires before damage: five more damage for one surveil.
// Had Meren died in combat, the counters would have come after the
// damage.
//
// With the switch, a sacrifice of one of the bot's blockers before the
// combat damage step is not dying anyway when an opposing death_payoff
// row with TeamCounters sees that death and its controller has a
// matching attacker at the bot that nothing blocks (or that tramples).
// Off (BaselineConfig and the arena's `heuristic-earlydeaths`) it is.

// earlyDeathGrowth is the combat damage the bot takes more when the
// blockers in ids die now, before combat damage, than when they die in
// it: each opposing team-counter death payoff that sees their deaths,
// times the attackers at the bot it grows that still connect.
func (p *Policy) earlyDeathGrowth(st *state, ids []string) int {
	if !p.cfg.EarlyDeathGrowth || st.view == nil {
		return 0
	}
	switch st.view.Turn.Step {
	case "declare_attackers", "declare_blockers":
	default:
		return 0
	}
	var dying []string
	for _, id := range ids {
		if c := st.bf[id]; c != nil && (c.BlockingTarget != "" || len(c.BlockingTargets) > 0) {
			dying = append(dying, id)
		}
	}
	if len(dying) == 0 {
		return 0
	}
	blocked := map[string]bool{}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.BlockingTarget != "" {
			blocked[c.BlockingTarget] = true
		}
		for _, a := range c.BlockingTargets {
			blocked[a] = true
		}
	}
	extra := 0
	for _, src := range st.bfCards() {
		if src.Controller == st.me || src.Unimplemented {
			continue
		}
		for i := range src.AbilityRows {
			r := &src.AbilityRows[i]
			pp := r.Purpose
			if r.Kind != "triggered" || pp == nil || !pp.DeathPayoff || pp.TeamCounters <= 0 || !pp.DeathPayoffAnyCreature {
				continue
			}
			grown := 0
			for _, a := range st.bfCards() {
				if a.Controller != src.Controller || !isCreature(a) || a.CantHaveCounters || !st.atUs(a.AttackingTarget) {
					continue
				}
				if blocked[a.InstanceID] && !hasKeyword(a, "trample") {
					continue
				}
				if pp.TeamSubtype == "" || hasSubtypeWord(a, strings.ToLower(pp.TeamSubtype)) {
					grown++
				}
			}
			extra += len(dying) * (1 + st.seatDeathExtraTriggers(src.Controller)) * pp.TeamCounters * grown
		}
	}
	return extra
}
