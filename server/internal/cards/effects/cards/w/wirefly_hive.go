package cardsw

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wirefly Hive — Artifact {3} (Darksteel, S82 OLD gap batch d069, #5605):
//
//	"{3}, {T}: Flip a coin. If you win the flip, create a 2/2 colorless Insect
//	 artifact creature token with flying named Wirefly. If you lose the flip,
//	 destroy all permanents named Wirefly."
//
// The keyed coin flip (Boompile's shape): the player calls it as the ability
// resolves. Won, the token is made; lost, every permanent named Wirefly is
// destroyed, whoever controls it (a mass destroy, so indestructible and
// regeneration are honoured).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "846bedc3-a1e0-4f11-a095-85b60ad482da",
		Name:         "Wirefly Hive",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label: "{3}, {T}: Flip a coin. If you win the flip, create a 2/2 colorless Insect artifact creature token with flying named Wirefly. " +
				"If you lose the flip, destroy all permanents named Wirefly.",
			Cost:    effects.Plus(effects.ManaCost("{3}"), effects.TapCost()),
			Purpose: game.Purpose{Tokens: 1, CreatureTokens: 1, Answers: game.AnswerValue},
			Effect: func(g *game.Game, item *game.StackItem) error {
				g.FlipCoinForEffect(game.CoinFlipSpec{
					Flipper:  item.Controller,
					Source:   item.SourceCardID,
					Question: "Wirefly Hive — call the coin flip",
					ThenKey:  wireflyHiveFlipped,
					Asked:    game.NewAskedItem(item),
				})
				return nil
			},
		}},
	})
}

var wireflyHiveFlipped = effects.CoinFlipThen("coin-flip/wirefly-hive", func(ctx *effects.Context, r game.CoinFlipped) error {
	if effects.WonFirstFlip(r) {
		return effects.CreateToken{Template: effects.TokenCard("2/2 colorless Insect artifact with flying named Wirefly"), N: 1}.Apply(ctx)
	}
	return effects.DestroyAllMatching{Match: func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
		return game.PermanentHasName(c, "Wirefly")
	}}.Apply(ctx)
})
