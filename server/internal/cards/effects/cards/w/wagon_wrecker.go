package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wagon Wrecker — Creature — Ogre Mercenary {1}{R}, 2/1 (Alchemy: Outlaws of
// Thunder Junction, S82 GAP8 g008, #6479):
//
//	"Menace
//	 Whenever Wagon Wrecker deals combat damage to a player, a random nonland
//	 card in that player's hand perpetually gains 'When you cast this spell,
//	 you lose 2 life.'"
//
// The pick comes from the effect's keyed random stream as the trigger
// resolves. The gained trigger is a bundle this card registers (ADR 0093),
// granted perpetually (S7-04) and harvested from the stack when the card is
// cast; "you" is its caster.
//
// No simplification.
func init() {
	const key = "wagon-wrecker/cast-lose-life"
	effects.Register(effects.Spec{
		OracleID:        "eeaa9ed6-c3a4-44f9-aa1d-74f213e853f8",
		Name:            "Wagon Wrecker",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"menace"},
		Grants:          []effects.AbilityGrant{effects.Gap8CastLoseLifeGrant(key, 2)},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisDealsCombatDamageToAPlayer("Wagon Wrecker — a random nonland card in that player's hand perpetually gains \"When you cast this spell, you lose 2 life.\"",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return effects.Gap8RandomCardInHandGains(ctx, item.Trigger.Event.Target, effects.Gap8NonlandCard, game.GrantAbilitiesMod(key))
				}),
		},
	})
}
