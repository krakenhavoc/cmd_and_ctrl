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

// edictRowValue prices row when it is such an edict, false otherwise or
// with the switch off.
func (p *Policy) edictRowValue(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView, targets int) (float64, bool) {
	if !p.cfg.PriceEdictRows || src == nil || row == nil || targets > 0 || src.Controller != st.me || st.bf[src.InstanceID] == nil {
		return 0, false
	}
	if (row.Purpose != nil && entryAt(row.Purpose, 0) != nil) || !edictLabel(row.Label) {
		return 0, false
	}
	return st.edictValue(1), true
}

// edictLabel reports whether label's effect is "Each opponent sacrifices
// a creature", the cost before its colon left out.
func edictLabel(label string) bool {
	if i := strings.Index(label, ": "); i >= 0 {
		label = label[i+2:]
	}
	return strings.HasPrefix(label, "Each opponent sacrifices a creature")
}
