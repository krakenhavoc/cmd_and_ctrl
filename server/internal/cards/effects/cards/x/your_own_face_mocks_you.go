package cardsx

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Your Own Face Mocks You — Scheme (Duskmourn Commander, GAP7 batch f218, seam
// S7-19, #6479):
//
//	"When you set this scheme in motion, choose up to two target creatures
//	 your opponents control. For each one, create a token that's a copy of it.
//	 If you created fewer than two tokens this way, create a number of 4/4
//	 colorless Scarecrow artifact creature tokens with vigilance equal to the
//	 difference."
//
// The copies are one creation, one group per target still legal as the
// ability resolves (CR 608.2b), made at the same time (CR 608.2f); the
// archenemy controls them. The tail counts the tokens that actually landed
// (a replacement can change the number) and makes Scarecrows for the shortfall
// from two, none when two or more were made; with no target at all that is
// two Scarecrows.
//
// No simplification.
func init() {
	const name = "Your Own Face Mocks You"
	trigger := effects.WhenYouSetThisSchemeInMotion(name+" — create a token copy of each target creature; create 4/4 Scarecrows for each fewer than two",
		func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			var copies []uuid.UUID
			for _, t := range ctx.LegalTargets() {
				if t.Kind == game.TargetCard {
					copies = append(copies, t.ID)
				}
			}
			if len(copies) == 0 {
				return yourOwnFaceScarecrows(ctx, 2)
			}
			return effects.CreateTokenCopiesTogether{
				Controller: item.Controller,
				Copies:     copies,
				Then:       ctx.ItemTail(yourOwnFaceShortfall),
			}.Apply(ctx)
		})
	trigger.Targets = effects.TargetCreature("up to two target creatures your opponents control", effects.OpponentControls()).WithCount(0, 2)
	effects.Register(effects.Spec{
		OracleID:     "d13e0d5a-d56e-4e55-8729-8715742e67f3",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 2},
		Triggered:    []game.TriggeredAbility{trigger},
	})
}

// yourOwnFaceShortfall is the "if you created fewer than two tokens" clause. An
// on-disk key: never renamed, never reused.
var yourOwnFaceShortfall = effects.CardTail("tail/your-own-face-mocks-you-shortfall", func(ctx *effects.Context, o game.TailOutcome) error {
	return yourOwnFaceScarecrows(ctx, 2-len(o.IDs))
})

func yourOwnFaceScarecrows(ctx *effects.Context, n int) error {
	if n <= 0 {
		return nil
	}
	return effects.CreateToken{Controller: ctx.Controller(), Template: effects.F215ScarecrowToken(), N: n}.Apply(ctx)
}
