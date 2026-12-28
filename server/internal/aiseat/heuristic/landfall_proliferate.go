package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// landfall_proliferate.go is Config.LandfallProliferate (#9587):
// Evolution Sage's "Landfall — whenever a land you control enters,
// proliferate" declares `proliferate: 1`.
//
// The row declared nothing, so the Sage was no landfall payoff to the
// heuristic. In judged117's otc-desert-bloom seat (seed 11710205, round
// 9, and seed 11710207, round 5) the bot played its land first and cast
// the Sage after, and the land proliferated nothing. With the switch on
// the row is read as a landfall row (landfallRowRead), so
// landfallPayoffFirst (#6765) casts the Sage before the land drop when
// the turn's spend allows, and each land is priced at one proliferate:
// what the engine's suggested pick adds (proliferateGain, #7041), which
// is nothing on a board with no counters.

// landfallProliferateValue is what row l's proliferates add for one
// land; 0 with the switch off.
func (st *state) landfallProliferateValue(cfg Config, l *protocol.LandfallPayoffView) float64 {
	if !cfg.LandfallProliferate || l == nil || l.Proliferate <= 0 {
		return 0
	}
	return float64(l.Proliferate) * st.proliferateGain()
}
