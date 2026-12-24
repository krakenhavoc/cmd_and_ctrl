package heuristic

import (
	"strconv"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// stun_rows.go is #7620's Config.PriceStunRows: the pick of an ability of
// the bot's own that only taps one target and puts stun counters on it
// ("Tap target creature. Put two stun counters on it.", declared as the
// row's StunsTarget) is priced by how long the creature stays tapped, not
// as removal.
//
// Undeclared, such a row's pick of an opposing creature was priced as
// answered for good: Kaito, Bane of Nightmares spent two of his four
// loyalty at +2.93 to hold Meren of Clan Nel Toth for two turns
// (judged-f169e2ec-642-s2). Each stun counter replaces one untap,
// so the creature misses about one attack a counter, and tapAttackShare is already what one attack a tap stops is worth. The pick
// keeps that share of its removal price for each counter, never more than
// all of it, and before the bot's blocks also what a plain tap is worth
// there (tapPicksValue): the blocker it takes away.
//
// A pick of the bot's own creature, or of anything but a creature, keeps
// the ordinary price, as in tap_targets.go.

// stunsTarget is how many stun counters row, which does nothing but tap
// and stun its target, puts on it. Zero for every other row.
func stunsTarget(row *protocol.ActivatedAbilityView) int {
	if row.Purpose == nil {
		return 0
	}
	return row.Purpose.StunsTarget
}

// stunPicksValue prices picks, opposing creatures, for a row that taps
// them and puts n stun counters on each.
func (p *Policy) stunPicksValue(st *state, picks []*protocol.CardView, n int) float64 {
	v := p.tapPicksValue(st, picks)
	share := min(float64(n)*tapAttackShare, 1)
	for _, c := range picks {
		v += share * st.targetsValue(p.cfg, []targetRef{{Kind: "card", ID: c.InstanceID}})
	}
	return v
}

// stunNote is the row's part of the move's reason.
func stunNote(n int) string { return " (stun: " + strconv.Itoa(n) + " untaps)" }
