package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_spell_counter_confirm.go is Config.DeclineOwnSpellCounter (#10307,
// data185): a "you may ... If you do, counter target spell" trigger whose
// only targets are the bot's own spells, or its teammate's, is declined.
//
// Ulamog's Nullifier's enters trigger must target a spell. Under Ulalek,
// Fused Atrocity the copy of the Nullifier resolves first, and its token's
// trigger finds only the original Nullifier on the stack, so the engine
// aims it there. The confirm's generic "take the offer" then said yes, and
// the bot countered its own four-mana flyer and put two opposing cards from
// exile into their graveyards (seeds 18510002 and 18510008).
//
// The trigger is read by what it declares: its row's purpose, else its
// source's, answers "remove", and every target it names is a spell on the
// stack an ally controls. A yes is then a removal of the bot's own spell
// and nothing else, so no is worth more. A trigger aimed at any opposing
// item, or one that declares no removal (a copy's "copy target spell"), is
// answered as before.

// ownSpellCounterConfirm reports whether ch is the bot's confirm on its own
// removal trigger whose every target is an ally's spell on the stack.
func (st *state) ownSpellCounterConfirm(ch *protocol.PendingChoiceView) bool {
	if ch == nil || ch.Kind != choiceConfirm || ch.Chooser != st.me || st.view == nil {
		return false
	}
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Kind != "triggered" || it.SourceCardID != ch.Source || it.Controller != st.me || len(it.Targets) == 0 {
			continue
		}
		if !st.triggerAnswersRemove(it) {
			continue
		}
		if slices.ContainsFunc(it.Targets, func(ref protocol.TargetRefView) bool { return !st.allySpellOnStack(ref.ID) }) {
			continue
		}
		return true
	}
	return false
}

// triggerAnswersRemove reports whether the trigger's row, or failing a
// declared row its source card, declares a "remove" answer.
func (st *state) triggerAnswersRemove(it *protocol.StackItemView) bool {
	pv := st.stackAbilityPurpose(it)
	if pv == nil {
		if src := st.bf[it.SourceCardID]; src != nil {
			pv = src.Purpose
		}
	}
	return pv != nil && pv.Answers != nil && slices.Contains(*pv.Answers, "remove")
}

// allySpellOnStack reports whether id names a spell on the stack that the
// bot or its teammate controls.
func (st *state) allySpellOnStack(id string) bool {
	if id == "" {
		return false
	}
	for i := range st.view.StackItems {
		s := &st.view.StackItems[i]
		if s.Kind == "spell" && (s.ID == id || s.SourceCardID == id) {
			return st.ally(s.Controller)
		}
	}
	return false
}

// ownSpellCounterAnswer scores one answer to such a confirm; ok is false
// for any other prompt.
func (p *Policy) ownSpellCounterAnswer(st *state, ch *protocol.PendingChoiceView, yes bool) (float64, string, bool) {
	if !p.cfg.DeclineOwnSpellCounter || !st.ownSpellCounterConfirm(ch) {
		return 0, "", false
	}
	if yes {
		return 0.25, "confirm: decline, its only target is our own spell", true
	}
	return 1, "confirm: decline, its only target is our own spell", true
}
