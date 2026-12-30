package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// leftover_wipes.go is #9933's Config.LeftoverKeepsWipes: mana that
// would empty does not spend a wipe card either.
//
// #6696 (leftover_answers.go) keeps a cast that aims removal at an
// opposing permanent off the leftover bar (ADR 0126 §5): the mana
// empties, the card keeps. A sweep names no target, so it never asked
// there. In data148 (seed 14810300, round 4) the bot, on 39 life with no
// creatures and eight cards in hand, cast Toxic Deluge for X=5 in its
// own second main phase at a 1/1, a morph and a commander: `cast wipe,
// leftover mana (+0.10)`. Its "pay X life" is no declared cost, so
// costsOnlyManaAndTaps let it through as well.
//
// So a non-permanent cast whose sweep removes an opposing permanent is
// not leftover-eligible: it must clear PassThreshold on its own price. It
// still is while an opponent's item is on the stack, as with #6696, and
// when the sweep removes no opposing permanent: Aetherize with nothing
// attacking spends no answer, and is cast in the last end step for what
// else it brings (Arcane Bombardment's copy, cast_fuel.go).

// leftoverSpendsWipe reports whether m is the cast of a sweep spell that
// removes an opposing permanent (Config.LeftoverKeepsWipes).
func (p *Policy) leftoverSpendsWipe(st *state, m legal.Move) bool {
	if !p.cfg.LeftoverKeepsWipes || m.Kind != legal.KindCast || st.opponentOnStack() {
		return false
	}
	cp := decode[castParams](m.Params)
	card := st.castCard(cp)
	if card == nil || isPermanentSpell(card) {
		return false
	}
	sweeps := castPurpose(card, cp).sweeps
	for _, c := range st.bfCards() {
		if c.Controller == st.me {
			continue
		}
		for k := range sweeps {
			if st.sweepRemoves(c, &sweeps[k], st.me, cp.XValue) > 0 {
				return true
			}
		}
	}
	return false
}
