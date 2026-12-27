package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// life_gain_drain.go — "Whenever you gain life, target opponent loses
// that much life." (Sanguine Bond, Vito, Thorn of the Dusk Rose,
// Enduring Tenacity).
//
// The trigger watches EventChangeLife for a positive delta on its
// controller, which every lifegain path emits (lifelink included), and
// captures the amount by value in Build, so a life total that changes
// again before the trigger resolves does not change the drain. The
// drain is life LOSS, not damage.
//
// Append-only: a new card printing the same sentence uses this row.

// WheneverYouGainLifeTargetOpponentLosesThatMuch is the row; label is
// the whole stack label.
func WheneverYouGainLifeTargetOpponentLosesThatMuch(label string) game.TriggeredAbility {
	return game.TriggeredAbility{
		Watches:   []game.EventKind{game.EventChangeLife},
		LifeWatch: game.LifeWatch{YouGain: true},
		AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
			return ev.Target == source.Controller && ev.Amount > 0
		},
		Targets: TargetPlayer("target opponent", Opponent()),
		Key:     label,
		// #6595: once per life-gain event, the amount gained.
		Purpose: game.Purpose{Fires: game.FiresLifeGain, LoseLifeThatMuch: true},
		Build: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) *game.StackItem {
			item := game.NewTriggeredItem(source, label)
			item.Params.Amount = ev.Amount
			return item
		},
		// #8064: a declared step, so the trigger-order check can compare
		// it with the rest of its batch.
		Effect: Do(TargetPlayerLosesItemAmount{}),
	}
}

// TargetPlayerLosesItemAmount is "target <player> loses that much life":
// the first legal player target (CR 608.2b) loses the item's own
// Params.Amount, the amount its Build froze as the trigger was put on the
// stack. Life loss, not damage. Its footprint is a targeted loss read off
// the item (game.FootprintStep.AmountFromItem, #8064).
type TargetPlayerLosesItemAmount struct{}

func (TargetPlayerLosesItemAmount) Apply(ctx *Context) error {
	if ctx.Item == nil {
		return nil
	}
	amount := ctx.Item.Params.Amount
	if amount <= 0 && ctx.Item.Trigger != nil && ctx.Item.Trigger.Event.Kind == game.EventChangeLife {
		// An Enduring Tenacity trigger saved before #8709 froze no
		// amount: its row read the life it saw gained, so this does.
		amount = ctx.Item.Trigger.Event.Amount
	}
	if amount <= 0 {
		return nil
	}
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetPlayer {
			continue
		}
		return ctx.Game.ChangePlayerLifeForEffect(ctx.Source(), t.ID, -amount)
	}
	return nil
}

func (TargetPlayerLosesItemAmount) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintTargetPlayerLosesLife, AmountFromItem: true}, true
}
