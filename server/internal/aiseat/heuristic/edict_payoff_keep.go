package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// edict_payoff_keep.go is Config.EdictKeepsDeathPayoff (#9296, bot262): an
// edict's pick of a death payoff costs the deaths it would still turn into
// drains, the edict side of keep_payoff.go's charge on a sacrifice cost.
//
// The pick ("each player sacrifices a creature", choices.go) priced a
// payoff at its body (sacrificeLoss) and credited the payoffs the death
// fires (sacrificePickPayoffs). What a payoff given up would still drain
// was not in its price, so under Teysa Karlov the bot's Nadier's
// Nightblade (−2.85) went to Merciless Executioner over either of its two
// 1/1 flying Spirit tokens (−3.35), the tokens the Nightblade drains for
// (seed 2600301, round 5). With the switch on, a permanent with
// `death_payoff` rows in the pick costs Config.DeathPayoff per row, times
// the times each death triggers it (one, plus the Teysa Karlovs that
// stay), for each creature that stays but one, up to outletFodderCap: the
// one is the edict's other pick, whose death now the credit above already
// counts, so the charge is the deaths the payoff would see after it. With
// no sacrifice outlet staying, only the tokens count as the fodder: they
// are what chump blocks, clamps and the next edict take. Off, the payoff
// is its body.

// edictPayoffKeep is the charge for the death payoffs among an edict's
// pick ids, read off the battlefield. Zero with the switch off.
func (p *Policy) edictPayoffKeep(st *state, ids []string) float64 {
	if !p.cfg.EdictKeepsDeathPayoff || p.cfg.DeathPayoff == 0 {
		return 0
	}
	var v float64
	for _, id := range ids {
		v += p.edictPayoffCost(st, st.bf[id], ids)
	}
	return v
}

// edictPayoffCost is edictPayoffKeep for one picked permanent c.
func (p *Policy) edictPayoffCost(st *state, c *protocol.CardView, ids []string) float64 {
	if c == nil || c.Controller != st.me || c.Unimplemented {
		return 0
	}
	rows, tokensOnly := 0, true
	for i := range c.AbilityRows {
		if r := &c.AbilityRows[i]; r.Kind == "triggered" && r.Purpose != nil && r.Purpose.DeathPayoff {
			rows++
			tokensOnly = tokensOnly && r.Purpose.DeathPayoffTokensOnly
		}
	}
	if rows == 0 {
		return 0
	}
	outlet := false
	creatures, tokens, triggers := 0, 0, 1
	for _, b := range st.bfCards() {
		if b.Controller != st.me || slices.Contains(ids, b.InstanceID) {
			continue
		}
		if hasSacrificeOutlet(b) {
			outlet = true
		}
		triggers += deathExtraTriggers(b)
		if isCreature(b) {
			creatures++
			if b.IsToken {
				tokens++
			}
		}
	}
	fodder := tokens
	// #9480 (death_payoff_tokens.go): a payoff only a token pays sees the
	// tokens alone, whatever outlet stays.
	if outlet && !tokensOnly {
		fodder = creatures
	}
	// One of the fodder is the edict's other pick, whose death now
	// sacrificePickPayoffs already credits: only the rest are deaths the
	// payoff would see later.
	return p.cfg.DeathPayoff * float64(rows*triggers*min(max(fodder-1, 0), outletFodderCap))
}
