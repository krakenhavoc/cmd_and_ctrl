package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// death_payoff_tokens.go is #9480 (bot262, trig124, stale2, bot399): a
// death_payoff row declared death_payoff_tokens_only is not counted for a
// nontoken creature's death.
//
// Nadier's Nightblade drains "whenever a token you control leaves the
// battlefield", and Mirkwood Bats "whenever you create or sacrifice a
// token". Their rows declared only death_payoff, so the readers that
// count a payoff per death counted them for each of the bot's creatures:
// at seed 26296304 round 10 (Teysa Karlov, Woe Strider and the Nightblade,
// no token) the edict's keep charge held the Nightblade over Woe Strider
// for deaths it would never drain on. The row now says
// death_payoff_tokens_only (an ADR 0126 card fact, the opposite filter to
// death_payoff_creature_cards).
//
// The readers, each behind the switch it already had (Config.DeathPayoff
// is 0 in the baseline, so the baseline is unchanged):
//   - sacrificeCost and sacrificePickPayoffs credit a token-only row for
//     a token sacrificed alone (deathPayoffRowsFor);
//   - edictPayoffCost charges a token-only payoff for the tokens that stay
//     alone, whatever outlet stays (Config.EdictKeepsDeathPayoff).
//
// The drain counts (death_drain.go) need no filter: such a row declares
// what it drains as token_death_lose_life_each_opponent (#10411), which
// deathDrainRows does not read.

// deathPayoffRowsFor is deathPayoffRows for the death of dead: a row that
// only a token pays is left out unless dead is a token.
func (st *state) deathPayoffRowsFor(sacrificed []string, dead *protocol.CardView) int {
	token := dead != nil && dead.IsToken
	n := 0
	for _, c := range st.bfCards() {
		if c.Controller != st.me || c.Unimplemented || slices.Contains(sacrificed, c.InstanceID) {
			continue
		}
		for _, r := range c.AbilityRows {
			if r.Purpose != nil && r.Purpose.DeathPayoff && (token || !r.Purpose.DeathPayoffTokensOnly) {
				n++
			}
		}
	}
	return n
}
