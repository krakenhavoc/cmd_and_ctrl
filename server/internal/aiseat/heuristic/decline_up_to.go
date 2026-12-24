package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// decline_up_to.go is Config.DeclineUpToPicks (#7651): a trigger's "up to
// one target" answered with no target.
//
// The move list used to hold one answer per candidate and none without a
// target, so the bot put a harmful pick on its own permanent when that was
// the only one legal. The list now ends with the no-target answer, and
// that answer is worth nothing: the rest of the ability still resolves, and
// nothing is done to anybody.
//
// Nothing is also what an unread clause's pick must not lose to. Those
// prices stay at or above zero for a permanent or a graveyard card
// (cardTargetValue: the bot's own at OwnPermanentTarget), and a pick priced
// at exactly nothing is listed first and wins the tie. Only a price below
// nothing, where the bot read that the pick costs it something, is
// declined: an opponent's creature under a Beneficial clause, its own under
// a Harmful one, a fight that loses its own creature, a target it has
// picked in a loop.

// noTargetNeverPrice is the no-target answer's price with the switch off:
// below every price a pick can have.
const noTargetNeverPrice = -1e9

// noTargetValue prices the no-target answer to a prompt that takes at most
// one target. ok is false for a pick, and for the empty set of a clause
// that takes several or has a total, which the move list always offered and
// which keeps its price.
func (p *Policy) noTargetValue(ch *protocol.PendingChoiceView, targets []targetRef) (float64, string, bool) {
	if len(targets) > 0 || ch == nil || ch.PickTarget == nil {
		return 0, "", false
	}
	pt := ch.PickTarget
	if pt.Min != 0 || pt.Total != nil || (pt.Max != 1 && len(pt.Cards)+len(pt.Players) != 1) {
		return 0, "", false
	}
	if !p.cfg.DeclineUpToPicks {
		return noTargetNeverPrice, "choose no target", true
	}
	return 0, "choose no target: every pick costs more than it gives", true
}
