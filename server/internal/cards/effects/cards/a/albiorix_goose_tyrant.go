package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Albiorix, Goose Tyrant // Wild Goose Chase — Legendary Creature — Bird
// {1}{G}{U}, 3/3, and Instant — Adventure {G}{U} (Alchemy: Outlaws of
// Thunder Junction, S82 GAP7 f128, #6479):
//
//	"Flying, trample
//	 Ward {1}
//	 Whenever you sacrifice a token, Albiorix perpetually gets +1/+1. This
//	 ability also triggers if this card is in exile.
//	 // Wild Goose Chase: Draw two cards, then discard two cards. Create a
//	 Food token."
//
// The adventure lifecycle is the engine's (CR 715); this file registers both
// faces. The trigger watches from the battlefield and from exile (Zones; a
// card on an adventure is in exile) and its change is the card's own
// (Gap7F128AlbiorixGrows), so a Goose that grows while it waits on its
// adventure is bigger when it is cast. The sacrifice event fires before the
// token leaves, so it is read as the token it was.
//
// Wild Goose Chase draws, then asks for the two discards, and only then
// makes the Food (the steps wait on the discard prompt, CR 608.2c).
//
// No simplification.
func init() {
	const oracle = "eac8af5d-3deb-409b-8519-e9a8c3bbd856"
	grow := effects.On(game.EventSacrifice, effects.Gap7F128YouSacrificedAToken,
		"Albiorix — perpetually gets +1/+1", effects.Gap7F128AlbiorixGrows)
	grow.Zones = []game.ZoneKind{game.ZoneBattlefield, game.ZoneExile}
	effects.Register(effects.Spec{
		OracleID:        oracle,
		Name:            "Albiorix, Goose Tyrant",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "trample"},
		Triggered: []game.TriggeredAbility{
			effects.Ward(effects.WardMana("{1}"), "Albiorix, Goose Tyrant — ward {1}"),
			grow,
		},
	})
	effects.Register(effects.Spec{
		OracleID:     oracle + "#1",
		Name:         "Wild Goose Chase",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 2, Answers: game.AnswerValue},
		OnResolve: effects.ResolveSteps(
			effects.Instruction(func(ctx *effects.Context) error {
				return effects.DrawThenDiscard(ctx.Game, ctx.Controller(), ctx.Source(), 2, 2, "")
			}),
			effects.Instruction(func(ctx *effects.Context) error {
				return effects.CreateToken{Controller: ctx.Controller(), Template: effects.FoodToken(), N: 1}.Apply(ctx)
			}),
		),
	})
}
