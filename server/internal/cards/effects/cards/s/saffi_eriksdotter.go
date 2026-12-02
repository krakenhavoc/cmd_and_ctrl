package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Saffi Eriksdotter — Legendary Creature — Human Scout {G}{W}, 2/2 (Time
// Spiral, #5596):
//
//	"Sacrifice Saffi Eriksdotter: When target creature is put into your
//	 graveyard this turn, return that card to the battlefield."
//
// Adarkar Valkyrie's delayed trigger about the target as the object it is when
// the ability resolves (CR 603.7a, 603.7c): a creature that left and came back is
// a new object and never fires it. The ability's cost is the sacrifice, so Saffi
// may target herself or be gone before it resolves. The trigger fires when that
// creature dies into the graveyard of the ability's controller (the creature's
// owner, CR 404.2), and not when it dies into another player's graveyard; it
// returns the card only while it is still there. The default "this turn"
// duration ends it at cleanup (CR 514.2).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "84ba3e2c-ea96-470b-92c6-b937dc87549b",
		Name:         "Saffi Eriksdotter",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "Sacrifice Saffi Eriksdotter: When target creature is put into your graveyard this turn, return that card to the battlefield.",
			Purpose: game.Purpose{Answers: game.AnswerSurvive},
			Cost:    effects.SacrificeThis(),
			Targets: effects.TargetCreature("target creature"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				target := effects.FirstLegalBattlefieldTarget(ctx)
				return effects.WhenThatCreatureDiesThisTurnIf(ctx, target,
					"Saffi Eriksdotter — return that card to the battlefield",
					effects.ThatCreatureWasPutIntoYourGraveyardCondition, effects.SaffiReturnBody)
			},
		}},
	})
}
