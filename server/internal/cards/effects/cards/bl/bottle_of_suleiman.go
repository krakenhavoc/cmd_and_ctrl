package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Bottle of Suleiman — Artifact {4} (Arabian Nights, S82 OLD batch 893, #5641):
//
//	"{1}, Sacrifice this artifact: Flip a coin. If you win the flip, create a 5/5 colorless Djinn
//	 artifact creature token with flying. If you lose the flip, this artifact deals 5 damage to you."
//
// The sacrifice is a cost, so the Bottle is gone when the coin lands; a lost flip has it deal the
// damage as its last-known self (CR 608.2h). The flip is called by the controller (CR 705).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f32d19d6-8ac1-4744-b2c2-5c9d4cd0da70",
		Name:         "Bottle of Suleiman",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}, Sacrifice this artifact: Flip a coin. If you win the flip, create a 5/5 colorless Djinn artifact creature token with flying. If you lose the flip, this artifact deals 5 damage to you.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{1}"), effects.SacrificeThis()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				g.FlipCoinForEffect(game.CoinFlipSpec{
					Flipper:  item.Controller,
					Source:   item.SourceCardID,
					Question: "Bottle of Suleiman — call the coin flip",
					ThenKey:  bottleOfSuleimanFlipped,
					Asked:    game.NewAskedItem(item),
				})
				return nil
			},
		}},
	})
}

var bottleOfSuleimanFlipped = effects.CoinFlipThen("coin-flip/bottle-of-suleiman", func(ctx *effects.Context, r game.CoinFlipped) error {
	if effects.WonFirstFlip(r) {
		return effects.CreateToken{Template: effects.TokenCard("5/5 colorless Djinn artifact with flying"), N: 1}.Apply(ctx)
	}
	return effects.DealDamage{Source: ctx.Item.SourceCardID, Target: ctx.Controller(), Amount: 5}.Apply(ctx)
})
