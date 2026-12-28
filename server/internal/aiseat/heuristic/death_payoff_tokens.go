package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// death_payoff_tokens.go is Config.DeathPayoffTokensOnly (#9480, trig124):
// a death_payoff row that only a token pays is not counted for a nontoken
// creature's death.
//
// Nadier's Nightblade drains "whenever a token you control leaves the
// battlefield", and Mirkwood Bats "whenever you sacrifice a token". Their
// rows declared only death_payoff, so every reader that counts a payoff
// per death counted them for each of the bot's creatures: at seed
// 26296304, round 10, the bot's board was Teysa Karlov, Woe Strider and
// the Nightblade with no token, and #9296's edict charge kept the
// Nightblade over Woe Strider for nontoken deaths it would never drain on.
// The row now says death_payoff_tokens_only.
//
// With the switch on, a token-only row is counted for a token's death
// alone in the sacrifice cost and an edict's pick credit
// (deathPayoffRowsOn: sacrificeCost, sacrificePickPayoffs), in the fodder
// a kept payoff still drains for (keptPayoffCost, edictPayoffCost: the
// tokens that stay), in the death count (drainRun), in the drains an
// opponent's payoffs take when creatures die (deathDrainsAimed,
// killDrainLoss), and in what casting a drain is worth (deathDrainYield,
// deathLifeGain: the expected token deaths). Off (the baseline and
// `heuristic-without:DeathPayoffTokensOnly`) such a row is counted for
// every death, as before.

// payoffMisses reports whether death_payoff row pp does not pay for the
// death of dead: a token-only row and a nontoken, with the switch on.
func (st *state) payoffMisses(pp *protocol.PurposeView, dead *protocol.CardView) bool {
	return st.tokenOnlyPayoffs && pp != nil && pp.DeathPayoffTokensOnly && (dead == nil || !dead.IsToken)
}

// deathPayoffRowsOn is deathPayoffRows for the death of dead: the rows a
// token-only payoff declares are left out unless dead is a token.
func (st *state) deathPayoffRowsOn(sacrificed []string, dead *protocol.CardView) int {
	if !st.tokenOnlyPayoffs {
		return st.deathPayoffRows(sacrificed)
	}
	n := 0
	for _, c := range st.bf {
		if c.Controller != st.me || c.Unimplemented || slices.Contains(sacrificed, c.InstanceID) {
			continue
		}
		for _, r := range c.AbilityRows {
			if r.Purpose != nil && r.Purpose.DeathPayoff && !st.payoffMisses(r.Purpose, dead) {
				n++
			}
		}
	}
	return n
}

// payoffRowsOf splits c's triggered death_payoff rows into those any
// creature's death pays and the token-only ones. With the switch off every
// row is in the first count.
func (st *state) payoffRowsOf(c *protocol.CardView) (all, tokens int) {
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind != "triggered" || r.Purpose == nil || !r.Purpose.DeathPayoff {
			continue
		}
		if st.tokenOnlyPayoffs && r.Purpose.DeathPayoffTokensOnly {
			tokens++
		} else {
			all++
		}
	}
	return all, tokens
}

// expectedTokenDeaths is expectedDeaths for a token-only row: the bot's
// creature tokens, one a turn, and with a free sacrifice outlet as many
// as an outlet's price counts. Card c, being cast, is not a token.
func (st *state) expectedTokenDeaths(c *protocol.CardView) float64 {
	tokens, outlet := 0, hasSacrificeOutlet(c)
	for _, b := range st.bf {
		if b.Controller != st.me {
			continue
		}
		outlet = outlet || hasSacrificeOutlet(b)
		if isCreature(b) && b.IsToken {
			tokens++
		}
	}
	n := float64(min(tokens, engineTurns))
	if outlet {
		n += float64(min(tokens, outletFodderCap))
	}
	return n
}

// drainTokensOnly reports whether drain row r is counted for tokens'
// deaths alone.
func (st *state) drainTokensOnly(r drainRow) bool {
	return st.tokenOnlyPayoffs && r.tokensOnly
}

// tokenRowsRead is rows with the token-only mark taken off when the
// switch is off, for the drainBody readers that do not see the state.
func (st *state) tokenRowsRead(rows []drainRow) []drainRow {
	if st.tokenOnlyPayoffs || !slices.ContainsFunc(rows, func(r drainRow) bool { return r.tokensOnly }) {
		return rows
	}
	rows = slices.Clone(rows)
	for i := range rows {
		rows[i].tokensOnly = false
	}
	return rows
}
