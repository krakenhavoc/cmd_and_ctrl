package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Golden Sidekick — Enchantment Creature — Bat Glimmer {W}{B}, 1/3 (Alchemy:
// Duskmourn remix, S82 GAP7 f204, #6479):
//
//	"Flying, lifelink
//	 Whenever you gain life, a random creature card in your hand perpetually
//	 gets +X/+X, where X is the amount of life you gained."
//
// The card is chosen by the keyed pick stream among the creature cards in your
// hand and gets S7-04's perpetual +X/+X, X being the life gained by the event
// that triggered it. With no creature card in hand nothing happens.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "447dda85-0807-4f09-a83e-c343bae92a5f",
		Name:            "Golden Sidekick",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "lifelink"},
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouGainLife("Golden Sidekick — a random creature card in your hand perpetually gets +X/+X, where X is the amount of life you gained",
				effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					x := ctx.Trigger().Event.Amount
					id := effects.RandomHandCard(ctx, ctx.Controller(), func(c game.Card) bool { return c.IsCreature() })
					return effects.PerpetuallyModifyCard(ctx, id, game.ModifyPTMod(x, x))
				}))),
		},
	})
}
