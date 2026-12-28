package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// trigger_damage.go is Config.PriceTriggerDamage (#9418): the target of the
// bot's own "it deals that much damage" trigger is priced by how much that
// is.
//
// Boros Reckoner's prompt said "any target" and no amount, so its pick was
// priced as removal. Dealt 2, the Reckoner sent them at a Brightcap Badger
// 3/4, which lived, over a Nissa, Who Shakes the World on 1 loyalty.
//
// The prompt now carries the damage (PendingChoiceView.TriggerDamage), and
// each pick is priced as that much damage is: a creature at removal only if
// it dies, a planeswalker by the loyalty it loses, a player by the life.
// The amount is on the prompt and not on a row, so it is read as well for a
// source that died to the damage, or for a Sliver that no longer has the
// ability it was granted.
//
// With it, reflected_damage.go's guess at the amount is not needed: it
// stays for a prompt that carries none.

// triggerDamageValue prices a pick_target answer for such a trigger. ok is
// false for any other prompt.
func (p *Policy) triggerDamageValue(st *state, ch *protocol.PendingChoiceView, targets []targetRef) (float64, bool) {
	if !p.cfg.PriceTriggerDamage || ch == nil || ch.TriggerDamage <= 0 || len(targets) == 0 ||
		(ch.PickTarget != nil && ch.PickTarget.ChosenFor != "") {
		return 0, false
	}
	src := st.bf[ch.Source]
	if src == nil {
		src = st.departedSource(p.cfg, ch.Source)
	}
	if src != nil && src.Controller != "" && src.Controller != st.me {
		return 0, false
	}
	if src != nil && (!isCreature(src) || reflectsDamageOf(src) != "") {
		// The damaged creature deals it, not the Equipment or the
		// Wrathful Raptors that set it off, so their deathtouch and
		// colours say nothing.
		src = nil
	}
	entry := &protocol.TargetPurposeView{Damage: ch.TriggerDamage}
	v, _ := p.pricedTargetsValue(st, targets, func(targetRef) *protocol.TargetPurposeView { return entry }, nil, src)
	return v, true
}
