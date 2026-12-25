package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// commander_cap_counters.go is Config.CommanderCapCounters (#8195): the
// counters an opposing commander loses when removal sends it away are
// counted under #2679's cap.
//
// The cap (net_removal.go) prices a spell's or an activation's removal of
// an opposing commander at 2 × CommanderTax and one turn of its power,
// because the commander comes back from the command zone. Its counters
// don't: they cease to exist as it leaves the battlefield (CR 122.2), and
// the recast commander is a new object (CR 400.7). Valgavoth, Olivia,
// Morska and Mirko grow with +1/+1 counters every turn, so a 12/12
// Valgavoth with 8 counters was capped at what a fresh 4/4 is worth.
// Heads-up at 41 life the bot spent Terminate on a 6/6 Demon (13.07) over
// him (6.72), and his two hits were 24 commander damage (seed 11600315).
//
// With the switch on the capped price also counts the body the counters
// give: CreatureValue of the commander as it is, less that of the same
// creature without its counters (copyBody), the term #6719's
// commanderRecastCost already counts in a target prompt. Never above the
// uncapped price. A target prompt of the bot's own is left to
// pickedCommanderValue (CommanderPickByRecast), which prices the recast
// with the counters, or keeps the cap where the prompt offers players.
func (st *state) capCountersLost(cfg Config, c *protocol.CardView, capped, full float64) float64 {
	if !cfg.CommanderCapCounters || c == nil || !c.IsCommander || c.Controller == st.me || c.Owner == st.me ||
		!isCreature(c) || capped >= full || len(c.Counters) == 0 {
		return capped
	}
	if st.answersOwnTargetPrompt() {
		// pickedCommanderValue's rules: its own prompt prices the recast
		// with the counters, and one that offers players keeps the cap
		// (Pyrogoyf's 6 damage at a 5/9, judged-d8b11db9-1077-s3).
		return capped
	}
	fresh := copyBody(c)
	lost := st.w.CreatureValue(c) - st.w.CreatureValue(&fresh)
	if lost <= 0 {
		return capped
	}
	return min(full, capped+lost)
}

// answersOwnTargetPrompt reports whether the bot is answering a target
// prompt of its own, whether or not it also offers players.
func (st *state) answersOwnTargetPrompt() bool {
	for _, ch := range st.choices {
		if ch != nil && ch.Kind == choicePickTarget && ch.Chooser == st.me && ch.PickTarget != nil &&
			(ch.PickTarget.ChosenFor == "" || ch.PickTarget.ChosenFor == st.me) {
			return true
		}
	}
	return false
}
