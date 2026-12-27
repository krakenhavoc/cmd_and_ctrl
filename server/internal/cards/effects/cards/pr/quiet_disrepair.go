package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Quiet Disrepair — Enchantment — Aura {1}{G} (Planechase 2012, S82 OLD gap
// batch c017, #5569):
//
//	"Enchant artifact or enchantment
//	 At the beginning of your upkeep, choose one —
//	 • Destroy enchanted permanent.
//	 • You gain 2 life."
//
// Mister Hyde's upkeep trigger with a mode chosen as it goes on the stack.
// "Your" is the Aura's controller. The destroy mode destroys the permanent
// the Aura is attached to (it may take the Aura with it), or last enchanted if
// the Aura has left (the card's ruling); the life mode needs
// nothing.
//
// No simplification.
func init() {
	const name = "Quiet Disrepair"
	upkeep := effects.AtYourUpkeep(name+" — choose one", func(_ *game.Game, _ *game.StackItem) error { return nil })
	upkeep.Modes = effects.ChooseOne(
		effects.ModeDoing("Destroy enchanted permanent.", nil,
			func(item *game.StackItem, ctx *effects.Context, _ int) error {
				host := effects.LastAttachedHost(ctx.Game, item)
				if host == nil {
					return nil
				}
				return effects.DestroyTarget{Target: host.InstanceID}.Apply(ctx)
			}),
		effects.ModeDoing("You gain 2 life.", nil,
			func(_ *game.StackItem, ctx *effects.Context, _ int) error {
				return effects.GainLife{Player: ctx.Controller(), Amount: 2}.Apply(ctx)
			}),
	)
	effects.Register(effects.Spec{
		OracleID:     "311666bf-705b-4f78-a0b3-0d5bf46db205",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPermanent("enchant artifact or enchantment", effects.Or(effects.Artifact(), effects.Enchantment())),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Triggered:    []game.TriggeredAbility{upkeep},
	})
}
