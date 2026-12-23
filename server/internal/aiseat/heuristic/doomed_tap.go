package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// doomed_tap.go is Config.DoomedTapRows (#7303): an activated row whose
// cost taps a permanent the stack is about to destroy does not wait for
// the stack.
//
// ADR 0142 decision 6 (answers.go, valueWaits) holds a row declared
// `value` while anything is on the stack, so that it is used once the
// stack resolves. A row that sacrifices a source the bot is losing anyway
// was already exempt (sacrifice.go's dying anyway); a row that only taps
// one was not, so the bot held the row until the source was gone.
// judged30's judged-d01c09d9-1514-s3: with its own Nevinyrral's Disk on
// the stack and six mana open, the bot passed with Leyline Dowser's
// "{1}, {T}: Mill a card. You may put an instant or sorcery card milled
// this way into your hand" on offer, and the Disk destroyed the Dowser
// unused.
//
// With the switch on, such a row is priced as it would be with the stack
// empty when the source is dying anyway: dyingAnyway above zero (a swept
// spell on the stack, removal an opponent aims at it, a lost block), or
// an activated ability on the stack whose row declares a sweep that takes
// the source. dyingAnyway reads only spells' sweeps, and the Disk's is an
// activation; the activation is read here alone, so no other rule that
// reads dyingAnyway changes.

// doomedTapRow reports whether row taps src and src is dying anyway.
func (p *Policy) doomedTapRow(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView) bool {
	if !p.cfg.DoomedTapRows || src == nil || row == nil || !row.TapCost {
		return false
	}
	return p.dyingAnyway(st, src) > 0 || st.activatedSweepTakes(src)
}

// activatedSweepTakes reports whether an activated ability on the stack
// declares a sweep that removes c (Nevinyrral's Disk).
func (st *state) activatedSweepTakes(c *protocol.CardView) bool {
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Kind != "activated" {
			continue
		}
		_, row := st.stackItemRow(it)
		if row == nil || row.Purpose == nil || row.Purpose.Sweep == nil {
			continue
		}
		if st.sweepRemoves(c, row.Purpose.Sweep, it.Controller, it.XValue) > 0 {
			return true
		}
	}
	return false
}

// doomedTapMove reports whether m activates a row of a permanent the bot
// controls whose only costs are mana and tapping that permanent, while
// the permanent is dying anyway (doomedTapRow). decideGeneral takes such
// a move at the leftover bar, as it takes a sacrifice of what the bot is
// about to lose (ADR 0126 §7): the tap spends nothing the bot keeps.
func (p *Policy) doomedTapMove(st *state, m legal.Move) bool {
	if !p.cfg.DoomedTapRows || m.Kind != legal.KindActivate || paramsSet(m.Params, nonManaActivateKeys) {
		return false
	}
	if c := m.Cost; c != nil && (c.Life > 0 || c.Loyalty != 0 || c.Hand > 0 || c.Energy > 0 || len(c.Counters) > 0) {
		return false
	}
	ap := decode[activateParams](m.Params)
	src := st.bf[ap.SourceCardID]
	if src == nil || src.Controller != st.me {
		return false
	}
	row := activatedRow(src, ap.AbilityIndex)
	if row == nil || row.SacrificeSelf || !rowCostsOnlyManaAndTaps(row) {
		return false
	}
	return p.doomedTapRow(st, src, row)
}
