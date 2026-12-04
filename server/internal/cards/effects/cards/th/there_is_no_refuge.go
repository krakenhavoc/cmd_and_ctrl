package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// There Is No Refuge — Scheme (Archenemy: Nicol Bolas, GAP7 batch f223, seam
// S7-19, #6479):
//
//	"When you set this scheme in motion, it deals 3 damage to up to one target
//	 creature. Create a 3/3 black Horror creature token."
//
// The scheme is the damage's source (CR 314.7). With no target, or one that has
// gone by resolution, only the Horror is created (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e83b1178-0e1b-4140-82d9-85284340d7aa",
		Name:         "There Is No Refuge",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenYouSetThisSchemeInMotion("There Is No Refuge — 3 damage to up to one target creature; create a 3/3 black Horror",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if victim := effects.FirstLegalBattlefieldTarget(ctx); victim != uuid.Nil {
						if err := (effects.DealDamage{Source: ctx.Source(), Target: victim, Amount: 3}).Apply(ctx); err != nil {
							return err
						}
					}
					return effects.CreateToken{Template: effects.F221HorrorToken(), N: 1}.Apply(ctx)
				}),
				effects.TargetCreature("up to one target creature").WithCount(0, 1)),
		},
	})
}
