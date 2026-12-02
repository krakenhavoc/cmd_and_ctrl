package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Conjurer's Bauble — Artifact {1} (Fifth Dawn, #5604):
//
//	"{T}, Sacrifice this artifact: Put up to one target card from your
//	 graveyard on the bottom of your library. Draw a card."
//
// Up to one target, so the ability may be activated with none and still
// draws. A target that is no longer in the graveyard is not moved
// (CR 608.2b); the draw happens regardless.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4fd493b3-63f9-4633-8f88-8755e489da32",
		Name:         "Conjurer's Bauble",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}, Sacrifice this artifact: Put up to one target card from your graveyard on the bottom of your library. Draw a card.",
			Purpose: game.Purpose{Answers: game.AnswerValue, Draws: 1},
			Cost:    effects.Plus(effects.TapCost(), effects.SacrificeThis()),
			Targets: effects.TargetCardInGraveyard("up to one target card from your graveyard", effects.YouOwn()).WithCount(0, 1),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				for _, t := range ctx.LegalTargets() {
					if t.Kind != game.TargetCard {
						continue
					}
					if err := g.TuckToLibraryForEffect(t.ID, true); err != nil {
						return err
					}
					break
				}
				return effects.DrawCards{N: 1}.Apply(ctx)
			},
		}},
	})
}
