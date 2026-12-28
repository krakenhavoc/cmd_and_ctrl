package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// keep_payoff.go is Config.KeepDeathPayoff (#9118, judged112): a death payoff
// the bot sacrifices to its own outlet costs the deaths it would still
// turn into drains.
//
// sacrificeCost prices a sacrificed permanent at its board value. A
// payoff's board value is its body: Blood Artist, a 0/1, is 1.05, below
// a 1/1 flying Spirit token's 4.09. So with Carrion Feeder out, the
// Feeder's +1/+1 counter was bought with Blood Artist and not with one
// of three Spirits (seed 11200102, round 5), and beside Teysa Karlov,
// whose doubling the Artist was there to use, with no other fodder
// (11200105, round 4). The deaths the outlet goes on to make then drain
// nothing.
//
// With the switch on, sacrificing a permanent with `death_payoff` rows,
// while another of the bot's permanents with a sacrifice-outlet row
// stays, also costs Config.DeathPayoff for each of those rows, times the
// times each death triggers it (one, plus the Teysa Karlovs that stay),
// for each creature that stays, up to outletFodderCap: last_outlet.go's
// charge for the outlet, from the payoff's side. sacrificeCost scales it
// by the chance the bot keeps the payoff, so a payoff that is dying
// anyway costs nothing more. Off (the baseline and
// `heuristic-without:KeepDeathPayoff`) the payoff is its body.

// keptPayoffCost is what sacrificing c, among `ids`, adds for the death
// payoffs it takes off the bot's board. Zero with the switch off, for a
// permanent with no death_payoff row, and when no outlet stays.
func (p *Policy) keptPayoffCost(st *state, c *protocol.CardView, ids []string) float64 {
	if !p.cfg.KeepDeathPayoff || p.cfg.DeathPayoff == 0 || c == nil || c.Controller != st.me || c.Unimplemented {
		return 0
	}
	// #9480: a token-only row drains for the tokens that stay alone.
	rows, tokenRows := st.payoffRowsOf(c)
	if rows+tokenRows == 0 {
		return 0
	}
	outlet := false
	fodder, tokens, triggers := 0, 0, 1
	for _, b := range st.bf {
		if b.Controller != st.me || b.InstanceID == c.InstanceID || slices.Contains(ids, b.InstanceID) {
			continue
		}
		if hasSacrificeOutlet(b) {
			outlet = true
		}
		triggers += deathExtraTriggers(b)
		if isCreature(b) {
			fodder++
			if b.IsToken {
				tokens++
			}
		}
	}
	if !outlet {
		return 0
	}
	return p.cfg.DeathPayoff * float64(triggers*(rows*min(fodder, outletFodderCap)+tokenRows*min(tokens, outletFodderCap)))
}
