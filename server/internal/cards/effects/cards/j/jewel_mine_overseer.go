package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Jewel Mine Overseer — Creature — Human Noble {1}{R}{W}, 3/3 (Alchemy:
// Wilds of Eldraine, S82 GAP7 f132, #6479):
//
//	"When Jewel Mine Overseer enters, conjure seven cards named Seven Dwarves
//	 on top of your library. They perpetually gain 'When this creature
//	 enters, draw a card.' Then shuffle.
//	 At the beginning of your upkeep, exile the top card of your library. You
//	 may play that card this turn."
//
// The conjure is the ordinary library conjure (seven cards, Seven Dwarves is
// a catalog card with a conjurable record); its tail gives each new card
// the bundle this card registers (ADR 0093), a permanent's "when this
// creature enters" that the card keeps in every zone (S7-04), and the
// library is then shuffled. The upkeep ability is the impulse exile of
// Elemental Mascot, for this turn only.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ca1a5d2a-e147-404e-bfff-e2476a85068a",
		Name:         "Jewel Mine Overseer",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: jewelMineOverseerDrawKey,
			Triggered: []game.TriggeredAbility{
				effects.WhenThisEnters("Seven Dwarves — draw a card", effects.Do(effects.DrawCards{N: 1})),
			},
			Text: "When this creature enters, draw a card.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Jewel Mine Overseer — conjure seven cards named Seven Dwarves on top of your library; they perpetually gain \"When this creature enters, draw a card.\"; then shuffle",
				effects.Do(effects.Conjure{
					Names:    []string{"Seven Dwarves", "Seven Dwarves", "Seven Dwarves", "Seven Dwarves", "Seven Dwarves", "Seven Dwarves", "Seven Dwarves"},
					Zone:     game.ZoneLibrary,
					ThenTail: jewelMineOverseerGrant,
				}, effects.Instruction(func(ctx *effects.Context) error {
					return ctx.Game.ShuffleLibraryForEffect(ctx.Controller())
				}))),
			effects.AtYourUpkeep("Jewel Mine Overseer — exile the top card of your library; you may play it this turn",
				effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					return effects.ExileTopWithPermission{From: ctx.Controller(), GrantTo: ctx.Controller(), N: 1}.Apply(ctx)
				}))),
		},
	})
}

const jewelMineOverseerDrawKey = "jewel-mine-overseer/draw-on-enter"

// jewelMineOverseerGrant gives each conjured Seven Dwarves the draw trigger,
// perpetually. An on-disk key: never renamed, never reused.
var jewelMineOverseerGrant = effects.CardTail("conjure/gap7-f132-jewel-mine-overseer-dwarves", func(ctx *effects.Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		if err := effects.PerpetuallyModifyCard(ctx, id, game.GrantAbilitiesMod(jewelMineOverseerDrawKey)); err != nil {
			return err
		}
	}
	return nil
})
