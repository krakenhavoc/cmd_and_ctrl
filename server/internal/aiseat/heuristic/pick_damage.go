package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// pick_damage.go is Config.PricePickDamage (#7449): the target of a
// reflexive trigger whose prompt says how much damage the pick takes.
//
// Foray of Orcs' "when you do, Foray of Orcs deals X damage to target
// creature an opponent controls, where X is the amassed Army's power" is
// created as the sorcery resolves (CR 603.12), so it has no catalog row
// for trigger_targets.go to read, and its pick was priced as removal
// whatever the damage. Judged windows judged-53f50caf-1389-s3 and
// judged-1bc0890e-652-s1 (#3615 judged43): 2 damage aimed at Aurora
// Phoenix (5/3) over Xorn (3/2), and at Goldspan Dragon (4/4) over
// Audacious Infiltrator (3/1).
//
// The prompt now carries the damage as the board stands
// (LegalTargetsView.Damage), and with the switch the pick is priced as a
// damage entry of that size: removal only of a creature it kills, a chip
// of any other.

// pickDamageValue prices targets by the damage their prompt declares. src
// is the trigger's source, for protection and the like: nil when the bot
// cannot see it. ok is false with the Config off, for a prompt that
// declares no damage, or for another player's trigger.
func (p *Policy) pickDamageValue(st *state, ch *protocol.PendingChoiceView, targets []targetRef, src *protocol.CardView) (float64, bool) {
	if !p.cfg.PricePickDamage || ch.PickTarget.Damage <= 0 || ch.PickTarget.ChosenFor != "" || ch.Chooser != st.me {
		return 0, false
	}
	entry := &protocol.TargetPurposeView{Damage: ch.PickTarget.Damage}
	return p.pricedTargetsValue(st, targets, func(targetRef) *protocol.TargetPurposeView { return entry }, nil, src)
}
