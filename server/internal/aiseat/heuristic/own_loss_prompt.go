package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// own_loss_prompt.go is Config.DeclineOwnLoss (#7617): a "you may destroy
// target …" trigger that points at the bot's own permanent is answered by
// what the bot loses, not taken as free value.
//
// The trigger's target is chosen as it goes on the stack, and a target the
// rules demand is chosen even when the only legal one is the bot's own. The
// "may" is asked later, as it resolves, and every such prompt was a flat
// yes. With no opposing creature left, Noxious Gearhulk destroyed the bot's
// own 12/12 Ghalta for 12 life, one attack from the win
// (judged-50d1e18c-2332-s0). Reclamation Sage's kind have the same shape on
// a board where the bot owns the only artifact.
//
// The prompt names no target, so the stack item it is about is read: the
// one item of the bot's own from the prompt's source, with every target a
// permanent the bot controls. Its label must destroy the pick and nothing
// else (destroyOnlyLabel, destroy_targets.go); an exile is left alone, since
// a flicker or an imprint is printed to be aimed at one's own permanents.
// The loss is sacrificeLoss, less the share the bot is losing anyway
// (dyingAnyway). Whether the destroy gains life is not declared, so each
// creature's toughness is credited as life, as Noxious Gearhulk gives: a
// close call stays a yes.

// declineOwnLoss reports whether the trigger prompt ch would cost the bot
// more of its own board than it gives.
func (p *Policy) declineOwnLoss(st *state, ch *protocol.PendingChoiceView) bool {
	if !p.cfg.DeclineOwnLoss || ch == nil || ch.Kind != choiceTriggerPrompt || ch.Chooser != st.me {
		return false
	}
	item := st.promptedOwnTrigger(ch)
	if item == nil || len(item.Targets) == 0 || !destroyOnlyLabel(p.cfg, item.Label) {
		return false
	}
	var loss float64
	life := 0
	for _, t := range item.Targets {
		c := st.bf[t.ID]
		// data119 (team_losses.go): or the teammate's permanent.
		if t.Kind != "card" || c == nil || (c.Controller != st.me && !p.teamLossCard(st, c)) {
			return false
		}
		if hasKeyword(c, "indestructible") {
			// Not destroyed, so neither lost nor paid for.
			continue
		}
		loss += st.sacrificeLoss(p.cfg, c) * (1 - p.dyingAnyway(st, c))
		if isCreature(c) {
			life += max(c.Toughness, 0)
		}
	}
	gain := 0.0
	if e := st.evals[st.me]; e != nil {
		gain = st.w.lifeChange(e, life)
	}
	return loss > gain
}

// promptedOwnTrigger is the bot's own triggered item on the stack that the
// "you may" ch asks about: the one item from the prompt's source. Nil when
// there is none, or two, since the prompt does not say which.
func (st *state) promptedOwnTrigger(ch *protocol.PendingChoiceView) *protocol.StackItemView {
	var item *protocol.StackItemView
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.SourceCardID != ch.Source || it.Controller != st.me || it.Kind != "triggered" {
			continue
		}
		if item != nil {
			return nil
		}
		item = it
	}
	return item
}
