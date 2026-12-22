package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// self_target_sacrifice.go is Config.VoidSelfTargetSacrifice (#7182): an activation whose cost sacrifices its own source, aimed
// at that source, does nothing.
//
// Targets are chosen before costs are paid (CR 602.2b, 601.2c and
// 601.2h), so Seal of Cleansing's "Sacrifice this enchantment: Destroy
// target artifact or enchantment." is offered with the Seal itself as
// its pick. Once the cost is paid the pick is gone, the ability's only
// target is illegal and it does not resolve (CR 608.2b). The card is
// spent for nothing. The undeclared row was priced as a free one-shot
// sink (one_shot.go) at +0.90, so the MKC precons cast the Seal and
// sacrificed it at itself in the same turn: mkc-deadly-disguise in
// 151002 B turn 2 and mkc-blame-game in 151004 A turn 2, against the
// pin. The pin passes.
//
// With the switch on such a move is priced at minus the source's
// board value, so it is never taken while a pass is on offer.

// sacrificesOwnTarget reports whether m activates a sacrifice-this row of
// the bot's own permanent with every pick that permanent.
func (st *state) sacrificesOwnTarget(m legal.Move) bool {
	if m.Kind != legal.KindActivate {
		return false
	}
	ap := decode[activateParams](m.Params)
	src := st.bf[ap.SourceCardID]
	if src == nil || src.Controller != st.me || len(ap.Targets) == 0 {
		return false
	}
	row := activatedRow(src, ap.AbilityIndex)
	if row == nil || !row.SacrificeSelf {
		return false
	}
	for _, t := range ap.Targets {
		if t.Kind != "card" || t.ID != src.InstanceID {
			return false
		}
	}
	return true
}
