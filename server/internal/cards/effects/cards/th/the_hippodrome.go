package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Hippodrome — Plane — Segovia (Planechase Anthology):
//
//	"All creatures get -5/-0.
//	 Whenever chaos ensues, you may destroy target creature if its power
//	 is 0 or less."
//
// The condition on the target is read as the ability resolves (it is not an
// intervening "if"), so a creature whose power has come back above 0 is left
// alone; "you may" is asked after that check.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "cde8d8c4-5e2b-452f-b3e9-bb9f2e745ec9",
		Name:         "The Hippodrome",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.Labelled(effects.B16Anthem(func(target *game.Card, _ *game.Game, _ *game.Card) bool { return target.IsCreature() }, -5, 0), "All creatures get -5/-0."),
		},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverChaosEnsues("The Hippodrome — you may destroy target creature if its power is 0 or less",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					t, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok {
						return nil
					}
					c, found := g.LookupCardForEffect(t)
					if !found || c.CurrentPower() > 0 {
						return nil
					}
					return effects.MayChoice{
						Question: "The Hippodrome — destroy " + c.PublicName() + "?",
						Then:     theHippodromeDestroy,
						Carry:    []uuid.UUID{t},
					}.Apply(ctx)
				}),
				effects.TargetCreature("target creature")),
		},
	})
}

// theHippodromeDestroy is the "yes": the creature is destroyed. An on-disk
// key: never renamed, never reused.
var theHippodromeDestroy = effects.MayYes("confirm/the-hippodrome-destroy", func(ctx *effects.Context, r game.ConfirmAnswer) error {
	return effects.DestroyTarget{Target: effects.CarryAt(r, 0)}.Apply(ctx)
})
