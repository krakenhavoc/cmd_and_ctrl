package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Diabolical Salvation — Instant {2}{R}{R}{R}{R} (Mystery Booster 2 playtest, S82 gap7 batch f044,
// #6479):
//
//	"Split second
//	 Create four 4/4 red Devil creature tokens with haste and "When this creature dies, create a
//	 colorless Treasure artifact token with '{T}, Sacrifice this artifact: Add one mana of any
//	 color.'" Sacrifice the Devil tokens at the beginning of the next end step."
//
// Balduvian Dead's shape: the tokens are made through the keyed creation door and the delayed
// sacrifice (CR 603.7) is handed exactly the ones that landed. A Devil that dies, or is sacrificed at
// the end step, makes its Treasure.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "255bd94e-119e-4fc2-ad3b-8b74762ed3f6",
		Name:            "Diabolical Salvation",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"split second"},
		Purpose:         game.Purpose{Tokens: 4, CreatureTokens: 4, Answers: game.AnswerMakesBlocker},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return ctx.Game.CreateTokensKeyedForEffect(game.TokenCreation{
				Controller: ctx.Controller(),
				Source:     ctx.Source(),
				Groups:     []game.TokenGroup{{Template: ctx.TextToken(effects.OldF044SalvationDevilToken()), Count: 4}},
			}, ctx.ItemTail(effects.OldF044SalvationSacrificeDevils))
		},
	})
}
