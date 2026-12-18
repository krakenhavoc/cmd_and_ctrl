package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const causticTarGrant = "caustic-tar/target-player-loses-3"

// Caustic Tar — Enchantment — Aura {4}{B}{B} (Duel Decks: Ajani vs. Nicol Bolas,
// S82 gap batch c014, #5555):
//
//	"Enchant land
//	 Enchanted land has "{T}: Target player loses 3 life.""
//
// Squirrel Nest's granted activated ability on a land (ADR 0093): the land's
// controller activates it and picks the player, which is not always the Aura's
// controller. Bile Urchin's life loss, three.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2b5f70ec-33da-4dff-9cff-fe05eb906685",
		Name:         "Caustic Tar",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantLand(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Grants: []effects.AbilityGrant{{
			Key: causticTarGrant,
			Activated: []effects.ActivatedAbility{{
				Label:   "{T}: Target player loses 3 life.",
				Cost:    effects.TapCost(),
				Targets: effects.TargetPlayer("target player"),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, t := range ctx.LegalTargets() {
						if t.Kind == game.TargetPlayer {
							return effects.GainLife{Player: t.ID, Amount: -3}.Apply(ctx)
						}
					}
					return nil
				},
			}},
			Text: "{T}: Target player loses 3 life.",
		}},
		Static: []game.StaticAbility{effects.GrantAbilitiesToAttached(causticTarGrant)},
	})
}
