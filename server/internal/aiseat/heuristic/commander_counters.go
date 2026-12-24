package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// commander_counters.go is Config.CommanderLosesCounters (#7656): the
// +1/+1 counters on an opposing commander do not come back with it.
//
// #2679 (net_removal.go) prices removal of an opposing commander at its
// tax and one turn of its body, because its owner casts it again. What is
// cast again is the printed card, a new object (CR 400.7), so the
// counters it had grown are gone for good. In judged-856e1482-1591-s3 a
// "destroy target creature" trigger priced Olivia, Opulent Outlaw, 7/7
// flying lifelink by four counters, at 3.28 and a 3/2 Cankerbloom at
// 4.64, and took the Cankerbloom.
//
// With the switch on, the cap also counts what the creature is worth over
// itself without the counters, less the one turn of their power the cap
// already charges. The price still never passes the creature's full
// value, and a commander with no counters is priced as before.
//
// It is read only while the bot picks the target of a trigger of its own
// that says it destroys or exiles the pick (removalRowLabel). That pick
// spends no card, so it is only a question of which target loses more.
// Whether a removal spell is worth spending on a commander stays #2679's
// to answer, and a trigger that only damages its pick (Pyrogoyf's six at a
// 5/9) may not remove it at all.

// commanderCounterValue is what opposing commander c's +1/+1 counters add
// to the cap on removing it. Zero with the switch off, outside a pick of
// the bot's own removal trigger, for a noncreature and with no such counters.
func (st *state) commanderCounterValue(cfg Config, c *protocol.CardView) float64 {
	n := c.Counters["+1/+1"]
	if !cfg.CommanderLosesCounters || n <= 0 || !isCreature(c) || !st.pickingOwnRemoval() {
		return 0
	}
	bare := *c
	bare.Counters = nil
	bare.Power, bare.Toughness = max(c.Power-n, 0), max(c.Toughness-n, 0)
	turn := cfg.DamageToOpponent * float64(max(c.Power, 0)-bare.Power)
	return max(st.w.CreatureValue(c)-st.w.CreatureValue(&bare)-turn, 0)
}

// pickingOwnRemoval reports whether the bot owes a pick_target for a
// permanent of its own whose trigger destroys or exiles the pick.
func (st *state) pickingOwnRemoval() bool {
	for _, ch := range st.choices {
		if ch.Kind != choicePickTarget || ch.PickTarget == nil || ch.Chooser != st.me ||
			ch.PickTarget.ChosenFor != "" && ch.PickTarget.ChosenFor != st.me {
			continue
		}
		if src := st.bf[ch.Source]; src != nil && src.Controller == st.me && removalRowLabel(st.ownPickText(ch)) {
			return true
		}
	}
	return false
}
