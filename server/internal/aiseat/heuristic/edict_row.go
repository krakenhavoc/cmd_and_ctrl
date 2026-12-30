package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// edict_row.go is Config.PriceEdictRows (#3615's third precon sweep): an
// activated row of the bot's own whose whole effect is "Each opponent
// sacrifices a creature …" on the battlefield (Professor Onyx's −3)
// is priced by what the opponents lose, as an edict on a death trigger
// already is (edictValue, attack_blocks.go).
//
// The row declares no purpose (ADR 0142 refuses an answer on a loyalty
// row, and no Purpose field says "each opponent sacrifices"), so it kept
// the flat ActivateBase less its cost: Professor Onyx's −3 priced −0.70
// and was never used in 8 seat-games of 102 precon games (dsc-death-toll,
// dsc-endless-punishment), while its +1 was used 17 times. Each live opponent sacrifices a
// creature; edictValue counts each one's least valuable creature,
// their choice, so a row whose victim is picked another way ("with the
// greatest power", Onyx) is priced at a floor, never above what it
// does. A row that reaches past creatures ("a permanent") is not read.
// The effect is read off the row's label, as adapt.go reads "Adapt N".
//
// Config.PriceGreatestPowerEdict (#8187): the floor priced Onyx's −3 at
// +0.15 heads-up against a seat whose 16/16 Bird stood beside 1/1s, and
// the +1 (+0.90) was taken three turns running (seed 11300300, rounds
// 13–15). That victim is no choice: each opponent sacrifices one of its
// creatures with the greatest power, choosing only among a tie (CR
// 701.21a), so the row is priced by the least valuable creature of each
// opponent's greatest power.

// edictRowValue prices row when it is such an edict, false otherwise or
// with the switch off.
func (p *Policy) edictRowValue(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView, targets int) (float64, bool) {
	if !p.cfg.PriceEdictRows || src == nil || row == nil || targets > 0 || src.Controller != st.me || st.bf[src.InstanceID] == nil {
		return 0, false
	}
	if (row.Purpose != nil && entryAt(row.Purpose, 0) != nil) || !edictLabel(row.Label) {
		return 0, false
	}
	if p.cfg.PriceGreatestPowerEdict && greatestPowerEdict(row.Label) {
		return st.greatestPowerEdictValue(), true
	}
	return st.edictValue(1), true
}

// greatestPowerEdict reports whether label's edict takes a creature with
// the greatest power among the sacrificing player's creatures.
func greatestPowerEdict(label string) bool {
	return strings.Contains(label, "sacrifices a creature with the greatest power among creatures")
}

// greatestPowerEdictValue is what the opponents lose to a greatest-power
// edict: for each live opponent, the least valuable of its creatures
// with the greatest power.
func (st *state) greatestPowerEdictValue() float64 {
	var v float64
	for _, o := range st.opps {
		if o.Life <= 0 {
			continue
		}
		top, found := 0, false
		var least float64
		for _, c := range st.bfCards() {
			if c.Controller != o.ID || !isCreature(c) {
				continue
			}
			cv := st.w.CombatValue(c)
			switch {
			case !found || c.Power > top:
				top, least, found = c.Power, cv, true
			case c.Power == top && cv < least:
				least = cv
			}
		}
		if found {
			v += least
		}
	}
	return v
}

// edictLabel reports whether label's effect is "Each opponent sacrifices
// a creature", the cost before its colon left out.
func edictLabel(label string) bool {
	if i := strings.Index(label, ": "); i >= 0 {
		label = label[i+2:]
	}
	return strings.HasPrefix(label, "Each opponent sacrifices a creature")
}
