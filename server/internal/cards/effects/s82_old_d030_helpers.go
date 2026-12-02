package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d030_helpers.go — S82 gap batch d030 (#5608). Append-only.

// DestroyTheTappedEnchantedPermanent is "destroy it" for "When enchanted
// permanent becomes tapped" (Uncontrolled Infestation, the shape Brink of
// Disaster prints): the permanent that became tapped is the one the event names.
func DestroyTheTappedEnchantedPermanent(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil || item.Trigger.Event.CardID == uuid.Nil {
		return nil
	}
	return DestroyTarget{Target: item.Trigger.Event.CardID}.Apply(NewContext(g, item))
}

// SourceDealsDamageToTheTarget is "this creature deals N damage to target
// <clause>" as an ability's Effect (Trap Digger): the source deals it (CR 609.7)
// to the first legal target, and nothing happens once the target is gone
// (CR 608.2b).
func SourceDealsDamageToTheTarget(amount int) func(g *game.Game, item *game.StackItem) error {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		id, ok := B16FirstLegalTargetCard(ctx)
		if !ok {
			return nil
		}
		return DealDamage{Source: item.SourceCardID, Target: id, Amount: amount}.Apply(ctx)
	}
}
