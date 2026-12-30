package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// landfall_team.go is #7276's Config.LandfallTeamCounters: a landfall row
// that puts +1/+1 counters on a team (Avenger of Zendikar's on each
// Plant) pays the bot those counters.
//
// The row declares TeamCounters, which engine_growth.go reads when the
// Avenger is an opponent's, but the bot's own landfall price
// (landfall.go) read it as nothing. In judged-7964e286-983-s2 the bot had
// the Avenger and five Plants, and Rampant Growth priced at its one land
// (+0.10), under Swiftfoot Boots. With the switch on, one land pays one
// counter for each creature the row reaches that can have counters, times
// the bot's counter doublers, at a +1/+1 counter's price.

// landfallTeamValue is what one land pays the bot through row l's
// counters on its team.
func (st *state) landfallTeamValue(cfg Config, l *protocol.LandfallPayoffView) float64 {
	if !cfg.LandfallTeamCounters || l == nil || l.TeamCounters <= 0 {
		return 0
	}
	n := 0
	for _, c := range st.bfCards() {
		if c.Controller == st.me && !c.CantHaveCounters && growsUnder(c, l) {
			n++
		}
	}
	return (st.w.Power + st.w.Toughness) * float64(n*l.TeamCounters*st.counterMultiplier())
}
