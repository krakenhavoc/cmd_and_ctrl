package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// combat_doom.go is #7099's Config.PriceCombatDoom: what this combat's
// damage still to come already does to an opposing creature, before the
// bot spends a pick on it.
//
// stack_doom.go reads the stack: a second Bolt at a creature the first
// already kills takes nothing. The same holds for combat. In judged17's
// judged-02507ae5-587-s1, Kellogg, Dangerous Mind (3/2, first strike) was
// blocked by Boros Reckoner and Ainok Survivalist. Its first-strike damage
// killed the Reckoner, whose trigger then offered "that much damage to
// any target", and the bot put the 3 damage on Kellogg (+6.53), which
// Ainok's 2 regular damage was about to kill anyway, over Olivia, the 3/3
// lifelink flier attacking it unblocked (+3.48).
//
// A creature is doomed by combat when the bot's creatures in combat with
// it deal it lethal damage in the steps still to come:
//
//   - the bot's blockers of it, when it attacks;
//   - the bot's attacker it blocks, when it is that attacker's only
//     blocker (with several, the attacker's controller divides its
//     damage among them, CR 510.1c, and the view does not say how).
//
// In the first-strike damage step that damage has been dealt, so only a
// creature with double strike or without first strike still deals any
// (CR 510.4). Earlier in combat a dealer counts twice with double strike,
// and one the doomed creature's first-strike damage could kill first is
// left out. Protection and indestructible are read by damageKills; a
// deathtouch dealer is lethal on any damage. Like stack_doom.go this bets
// on the combat going as declared: a pump or a removal in response would
// save the creature, and nothing on the wire says one is coming.

// combatDoomed reports whether opposing creature c dies to the combat
// damage the bot's creatures still deal it this combat.
func (st *state) combatDoomed(c *protocol.CardView) bool {
	if c == nil || !isCreature(c) || c.Controller == st.me {
		return false
	}
	step := st.view.Turn.Step
	switch step {
	case "declare_blockers", "first_strike_damage":
	default:
		return false
	}
	firstDone := step == "first_strike_damage"
	var dealers []*protocol.CardView
	if c.AttackingTarget != "" {
		for _, b := range blockersOn(st, c.InstanceID) {
			if b.Controller == st.me {
				dealers = append(dealers, b)
			}
		}
	}
	blocked := c.BlockingTargets
	if len(blocked) == 0 && c.BlockingTarget != "" {
		blocked = []string{c.BlockingTarget}
	}
	for _, id := range blocked {
		a := st.bf[id]
		if a == nil || a.Controller != st.me {
			continue
		}
		if bs := blockersOn(st, id); len(bs) == 1 && bs[0] == c {
			dealers = append(dealers, a)
		}
	}
	total := 0
	var deathtouch *protocol.CardView
	for _, d := range dealers {
		n := st.combatDamageLeft(d, c, firstDone)
		if n <= 0 || protectedFrom(c, d) {
			continue
		}
		total += n
		if hasKeyword(d, "deathtouch") {
			deathtouch = d
		}
	}
	if deathtouch != nil {
		return damageKills(deathtouch, c, total)
	}
	return damageKills(nil, c, total)
}

// combatDamageLeft is the combat damage creature d still deals its
// opponent c this combat: after the first-strike step only a double
// striker's or a regular creature's, and before it nothing from a
// creature c's own first-strike damage could kill first.
func (st *state) combatDamageLeft(d, c *protocol.CardView, firstDone bool) int {
	double := hasKeyword(d, "double strike")
	first := double || hasKeyword(d, "first strike")
	if firstDone {
		if first && !double {
			return 0
		}
		return combatPower(d)
	}
	cFirst := hasKeyword(c, "first strike") || hasKeyword(c, "double strike")
	if cFirst && !first && kills(c, d) {
		return 0
	}
	return combatDamage(d)
}

// combatDoomedAtNothing is combatDoomed for pricing a pick at c. With
// frees (Config.CombatDoomFreesAttackers, #6767) a doomed creature whose
// removal still changes this combat for the bot is priced as before. That is a blocker of one of the bot's attackers
// whose removal saves the attacker (its blockers kill it with c and not
// without it), or puts a trampler's damage through to a defender it
// kills (all of it once no blocker is left, CR 702.19e). A blocker that
// does neither leaves the attacker blocked (CR 509.1h): its removal buys
// nothing combat does not already do.
func (st *state) combatDoomedAtNothing(c *protocol.CardView, frees bool) bool {
	return st.combatDoomed(c) && !(frees && st.removalFreesAttacker(c))
}

// removalFreesAttacker reports whether removing blocker c saves one of
// the bot's attackers it blocks or lets a trampler's lethal damage past.
func (st *state) removalFreesAttacker(c *protocol.CardView) bool {
	blocked := c.BlockingTargets
	if len(blocked) == 0 && c.BlockingTarget != "" {
		blocked = []string{c.BlockingTarget}
	}
	for _, id := range blocked {
		a := st.bf[id]
		if a == nil || a.Controller != st.me {
			continue
		}
		blockers := blockersOn(st, id)
		others := make([]*protocol.CardView, 0, len(blockers))
		for _, b := range blockers {
			if b.InstanceID != c.InstanceID {
				others = append(others, b)
			}
		}
		if gangKills(a, blockers) && !gangKills(a, others) {
			return true
		}
		if !hasKeyword(a, "trample") {
			continue
		}
		def := st.evals[a.AttackingTarget]
		if def == nil {
			continue
		}
		through := combatPower(a)
		for _, b := range others {
			through -= max(lethalFrom(a, b), 0)
		}
		if through >= def.Life && through-max(lethalFrom(a, c), 0) < def.Life {
			return true
		}
	}
	return false
}
