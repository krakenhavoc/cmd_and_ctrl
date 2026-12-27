package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Followed Footsteps — Enchantment — Aura {3}{U}{U} (Conspiracy: Take the
// Crown, S82 older sets batch 272, #5540):
//
//	"Enchant creature
//	 At the beginning of your upkeep, create a token that's a copy of
//	 enchanted creature."
//
// The creature is read as the trigger resolves: the token copies the
// copiable values of whatever the Aura enchants then (CR 707.2), under its
// controller's control. If the Aura has left, the creature is the one it last
// enchanted, copied as it last existed if the two left together (CR 608.2h,
// the card's ruling); an Aura that enchanted nothing as it left copies nothing.
// The copy may be of an opponent's creature; it is the Aura
// controller's token either way.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "732b1314-68bb-4d3d-9f3f-7e66e763caf5",
		Name:         "Followed Footsteps",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Followed Footsteps — create a token that's a copy of enchanted creature",
				func(g *game.Game, item *game.StackItem) error {
					tmpl, ok := effects.LastAttachedHostTokenTemplate(g, item)
					if !ok {
						return nil
					}
					ctx := effects.NewContext(g, item)
					return effects.CreateTokenCopies(ctx, ctx.Controller(), tmpl, 1)
				}),
		},
	})
}
