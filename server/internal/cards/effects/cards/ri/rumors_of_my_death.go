package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// "Rumors of My Death . . ." — Enchantment {2}{B} (Unstable, S82 gap7 f167,
// #6479):
//
//	"{3}{B}, Exile a permanent you control with a League of Dastardly Doom
//	 watermark: Return a permanent card with a League of Dastardly Doom
//	 watermark from your graveyard to the battlefield."
//
// The exiled permanent is a cost, a permanent whose printing has the
// watermark (game.PrintedFacts.Watermark, S7-10; game.ExilePermanentsCost.
// Watermark), and it may be any permanent you control, not only a creature.
// The return is not targeted: the card is chosen as the ability resolves
// (ReturnChosenFromGraveyard), from the permanent cards with the watermark in
// your graveyard as it is then, so the permanent exiled as the cost is not on
// offer (it is in exile) and a card put there in response is. A token has no
// printing, so it is never exiled for the cost and never returned.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "38bcba8b-2838-4ac8-9976-f9ccaa94fdba",
		Name:         "\"Rumors of My Death . . .\"",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label: "{3}{B}, Exile a permanent you control with a League of Dastardly Doom watermark: Return a permanent card with a League of Dastardly Doom watermark from your graveyard to the battlefield.",
			Cost: effects.Plus(effects.ManaCost("{3}{B}"),
				effects.F167ExileAPermanentYouControlWithWatermark("a permanent you control with a League of Dastardly Doom watermark", "leagueofdastardlydoom")),
			Purpose: game.Purpose{Answers: game.AnswerSacOutlet},
			Effect: effects.Do(effects.Instruction(func(ctx *effects.Context) error {
				return effects.ReturnChosenFromGraveyard{
					Question: "\"Rumors of My Death . . .\" — return a permanent card with a League of Dastardly Doom watermark from your graveyard to the battlefield",
					Match: func(c game.Card) bool {
						return effects.F167WithWatermarkOf(c, "leagueofdastardlydoom")
					},
					Min: 1,
					Max: 1,
				}.Apply(ctx)
			})),
		}},
	})
}
