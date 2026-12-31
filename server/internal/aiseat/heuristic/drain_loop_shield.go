package heuristic

// drain_loop_shield.go is #10408: a shield that keeps its controller's
// life from changing (Teferi's Protection: SurvivePhasesOut) reads the
// rest of an opposing death-payoff loop that is firing now, not only the
// triggers already on the stack.
//
// look51's seed 510001401 (wubrg-dragons, group-hug, orzhov-aristocrats,
// mono-green-stompy rotated; round 10, seq 1870): orzhov-aristocrats
// looped Woe Strider's "Sacrifice another creature: Scry 1" into Cruel
// Celebrant and Mirkwood Bats in its precombat main, with six other
// creatures left to sacrifice. wubrg-dragons, on 6 life with three
// Treasures, cast Anguished Unmaking at Woe Strider (#10375's "stops a
// drain looping at me", +16.95). Its own 3 life and the two triggers on
// the stack left it on 1, and Teysa Karlov and Spawning Pit, a second
// outlet from orzhov's hand, finished it that turn. Teferi's Protection
// was ranked last, "a shield with nothing to save": shieldStackLethal
// read the 2 life on the stack, short of lethal, and nothing after it.
//
// Under Config.ShieldReadsStackDamage and Config.DrainReleasesHold (the
// switches the two readings already need), the loop's next deaths count
// as the stack's damage does: for each opponent with a sacrifice outlet
// that drainPunisherFiring finds firing, its death payoffs' drain per
// death, once for each other creature of theirs left to sacrifice
// (stoppedDrain's estimate). When that and the stack kill the bot, the
// shield is the lethal save. A fog of damage alone doesn't stop a loss of
// life, so it is left out.

// drainLoopAhead is the life the opposing death-payoff loops firing now
// would still take from the bot after the stack, as stoppedDrain counts
// it. Zero with DrainReleasesHold off.
func (p *Policy) drainLoopAhead(st *state) int {
	if !p.cfg.DrainReleasesHold || st.view == nil {
		return 0
	}
	done := map[string]bool{}
	loss := 0
	for _, c := range st.bfCards() {
		if c == nil || done[c.Controller] || !sacrificeOutletRow(c) || !st.drainPunisherFiring(p.cfg, c) {
			continue
		}
		done[c.Controller] = true
		if st.sameLife(c.Controller, st.me) {
			continue
		}
		per, fodder := 0, 0
		for _, o := range st.bfCards() {
			if o == nil || o.Controller != c.Controller {
				continue
			}
			per += drainPunishes(o)
			if isCreature(o) && o.InstanceID != c.InstanceID {
				fodder++
			}
		}
		loss += per * fodder * st.eachLossOn(st.me, true)
	}
	return loss
}
