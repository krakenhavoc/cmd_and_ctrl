package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// own_flicker_prompt.go is Config.DeclineOwnFlicker (#8223): a "you may
// exile target creature you control, then return it" that costs the bot
// more than it gives is declined.
//
// Restoration Angel, Soulherder and Conjurer's Closet take their target as
// the trigger goes on the stack (CR 603.3d), even when every legal one
// loses something. The "may" is asked as it resolves (CR 603.5), and every
// such prompt was a flat yes: with Hangarback Walker the only other
// creature, the bot blinked it into a 0/0. The trigger's declared flicker
// (TargetPurpose.Flickers) is priced again at the prompt, so a removal
// spell cast in the meantime still makes it a save.

// declineOwnFlicker reports whether the trigger prompt ch would flicker the
// bot's own permanents at a loss.
func (p *Policy) declineOwnFlicker(st *state, ch *protocol.PendingChoiceView) bool {
	if !p.cfg.DeclineOwnFlicker || ch == nil || ch.Kind != choiceTriggerPrompt || ch.Chooser != st.me {
		return false
	}
	item := st.promptedOwnTrigger(ch)
	if item == nil || len(item.Targets) == 0 {
		return false
	}
	pv := st.stackAbilityPurpose(item)
	if pv == nil || pv.Targets == nil || len(*pv.Targets) != 1 {
		return false
	}
	st.asked = item.ID
	defer func() { st.asked = "" }()
	var v float64
	for _, t := range item.Targets {
		c := st.bf[t.ID]
		if t.Kind != "card" || c == nil || c.Controller != st.me {
			return false
		}
		f, ok := p.flickerValue(st, targetRef{Kind: t.Kind, ID: t.ID}, &(*pv.Targets)[0])
		if !ok {
			return false
		}
		v += f
	}
	return v < 0
}
