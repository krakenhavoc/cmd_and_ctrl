package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Doomsday Confluence — Sorcery {X}{X}{B} (Doctor Who, #5473):
//
//	"Choose X. You may choose the same mode more than once.
//	 • Each player sacrifices a nonartifact creature of their choice.
//	 • Create a 3/3 black Dalek artifact creature token with menace.
//	 • Each opponent discards a card."
//
// ChooseXRepeating (#6125): the number of modes is the announced X, each mode
// may repeat (CR 700.2d), and they resolve in the order printed (CR 700.2).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "01bc8bfa-2e46-4324-a848-cc68bc9330d0",
		Name:         "Doomsday Confluence",
		Completeness: effects.CompletenessFull,
		Modes: effects.ChooseXRepeating(
			effects.ModeDoing("Each player sacrifices a nonartifact creature of their choice.", nil,
				func(_ *game.StackItem, ctx *effects.Context, _ int) error {
					return effects.EachPlayerSacrifices{Match: effects.And(effects.Creature(), effects.Not(effects.Artifact())), Label: "a nonartifact creature"}.Apply(ctx)
				}),
			effects.ModeDoing("Create a 3/3 black Dalek artifact creature token with menace.", nil,
				func(_ *game.StackItem, ctx *effects.Context, _ int) error {
					return effects.CreateToken{Template: effects.TokenCard("3/3 black Dalek artifact with menace"), N: 1}.Apply(ctx)
				}),
			effects.ModeDoing("Each opponent discards a card.", nil,
				func(item *game.StackItem, ctx *effects.Context, _ int) error {
					return effects.EachOpponentDiscardsOne(ctx.Game, item)
				}),
		),
	})
}
