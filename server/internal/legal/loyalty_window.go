package legal

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// loyalty_window.go is #7751 and #7759 (the owner's decisions of
// 2026-12-24). A planeswalker's loyalty ability can be activated once each
// turn (CR 606.3), so one that can be activated at instant speed (Teferi,
// Master of Time by its own text, any planeswalker under Teferi, Temporal
// Archmage's emblem) has an activation on every opponent's turn that is
// lost when that turn ends. An untargeted one answers now at an opponent's
// empty end step and is no response anywhere else.

// untargetedLoyalty reports whether an activation is of a loyalty row with
// no target clause, or of an untargeted mode of one. An "up to one target"
// row announced with none is a targeted row and keeps its class (#7759).
func untargetedLoyalty(ab game.ActivatedAbilityShape, targets []game.TargetRef) bool {
	return ab.Cost.Loyalty != nil && ab.Targets == nil && !hasTargets(targets)
}

// loyaltyEndStepVerdict is v, or true for an untargeted loyalty ability of
// one of the seat's planeswalkers at an opponent's empty end step
// (oppEndEmpty) while that planeswalker has activated none this turn. The
// enumerator offers the move there only when something opens it at instant
// speed. A second activation in the turn (The Chain Veil) keeps v.
func (e *enumerator) loyaltyEndStepVerdict(source *game.Card, zone game.ZoneKind, ab game.ActivatedAbilityShape, targets []game.TargetRef, v *bool) *bool {
	if !e.answerWindow().oppEndEmpty || zone != game.ZoneBattlefield || source.Controller != e.seat ||
		!untargetedLoyalty(ab, targets) || e.g.LoyaltyActivatedThisTurn[source.InstanceID] {
		return v
	}
	yes := true
	return &yes
}
