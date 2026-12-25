package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// untap_swap.go is Config.UntapSwapIsIdle (#8081, bot87): an untap-only
// row that taps its own source ("{T}: Untap another target permanent.",
// Kiora's Follower) aimed at another of the bot's permanents that has such
// a row itself nets nothing. One of the two ends tapped either way, and
// anything the untapped one could untap next, the source could have
// untapped instead.
//
// untap_permanents.go (#7419) prices a tapped pick at the flat activation
// price, +0.60. On seed 8710003 a Quasiduplicate copy of Kiora's Follower
// made a pair, and on turn 4 the two untapped each other about 2,500 times,
// each activation +0.60, until the game was stopped: no loop rule ended it.
// With the switch such a pick is priced idleEquipMove's way, below
// passing, when its body is no bigger than the source's (an untapped 1/1
// for an untapped 5/5 blocker would be a real swap). Off (the arena's
// `heuristic-without:UntapSwapIsIdle`) it keeps the flat price.

// tapUntapRow reports whether an activated row's cost taps its source
// and its whole effect untaps one target permanent.
func tapUntapRow(label string) bool {
	if !untapPermanentLabel(label) {
		return false
	}
	l := label
	if i := strings.Index(l, "\u2014 "); i >= 0 {
		l = l[i+len("\u2014 "):]
	}
	cost, _, ok := strings.Cut(l, ": ")
	return ok && strings.Contains(cost, "{T}")
}

// hasTapUntapRow reports whether c has such a row.
func hasTapUntapRow(c *protocol.CardView) bool {
	for i := range c.ActivatedAbilities {
		if tapUntapRow(c.ActivatedAbilities[i].Label) {
			return true
		}
	}
	return false
}

// untapSwapPicks reports whether an activation of the bot's own
// tap-to-untap row names only tapped untappers of its own whose bodies are
// no bigger than the source's.
func (p *Policy) untapSwapPicks(st *state, cp activateParams) bool {
	src := st.bf[cp.SourceCardID]
	if !p.cfg.UntapSwapIsIdle || src == nil || src.Controller != st.me || len(cp.Targets) == 0 {
		return false
	}
	row := rowAt(src, cp.AbilityIndex)
	if row == nil || !tapUntapRow(row.Label) {
		return false
	}
	for _, t := range cp.Targets {
		c := st.bf[t.ID]
		if t.Kind == "player" || c == nil || c.Controller != st.me || !c.Tapped || !hasTapUntapRow(c) {
			return false
		}
		if c.Power > src.Power || c.Toughness > src.Toughness {
			return false
		}
	}
	return true
}
