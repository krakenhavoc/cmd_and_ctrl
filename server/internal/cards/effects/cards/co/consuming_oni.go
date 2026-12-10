package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Consuming Oni — Creature — Ogre Demon {2}{B}{B}, 6/6 (Alchemy: Kamigawa, S82
// GAP8 g008, #6479):
//
//	"Flying, menace
//	 At the beginning of your end step, a random nonland card in your hand
//	 perpetually gains 'When you cast this spell, you lose 3 life.'"
//
// The pick comes from the effect's keyed random stream as the trigger
// resolves. The gained trigger is a bundle this card registers (ADR 0093),
// granted perpetually (S7-04) and harvested from the stack when the card is
// cast; "you" is its caster.
//
// No simplification.
func init() {
	const key = "consuming-oni/cast-lose-life"
	effects.Register(effects.Spec{
		OracleID:        "af29d23a-4322-469b-bbf9-df97f0b57b67",
		Name:            "Consuming Oni",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "menace"},
		Grants:          []effects.AbilityGrant{effects.Gap8CastLoseLifeGrant(key, 3)},
		Triggered: []game.TriggeredAbility{
			effects.AtYourEndStep("Consuming Oni — a random nonland card in your hand perpetually gains \"When you cast this spell, you lose 3 life.\"",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return effects.Gap8RandomCardInHandGains(ctx, ctx.Controller(), effects.Gap8NonlandCard, game.GrantAbilitiesMod(key))
				}),
		},
	})
}
