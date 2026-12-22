package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// commander_engine.go is Config.CommanderCapYield (#7212): the cap on
// removal at an opposing engine commander counts a turn of its engine.
//
// #2679's cap (net_removal.go) prices removing an opposing commander at
// what it takes from its owner when it comes back from the command zone:
// the {2} of tax and one turn of the commander, counted as its combat
// power at DamageToOpponent. For an engine commander that turn is not
// its power. Purphoros, God of the Forge below its devotion deals no
// combat damage. What a turn without it costs its owner is the 2 damage
// to each opponent for each creature it casts. In judged-f50eed11-668-s1
// Bronzebeak Foragers exiled a 2/3 pinger rather than Purphoros. With
// its payoff priced (opposing_payoffs.go) the God is worth 5.3, but the
// cap held it at 3.8.
//
// With the switch on, the cap adds one turn of the yield that
// PriceOpposingYield counts over engineTurns for the commander's own rows,
// at its whole size (before opposingYieldShare). The cap still applies,
// so a commander is never priced above what removing it for good would
// be. A commander whose rows declare nothing is capped as before.

// commanderEngineTurn is one turn of what opposing commander c's
// declared engine rows yield its controller: zero with the switch off
// and for a commander that declares none.
func (st *state) commanderEngineTurn(cfg Config, c *protocol.CardView) float64 {
	if !cfg.CommanderCapYield || opposingYieldShare <= 0 {
		return 0
	}
	return st.opposingYield(cfg, c) / opposingYieldShare / engineTurns
}
