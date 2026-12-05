package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mer Man — Host Creature — Human Fish {4}{U}, 3/3 (Unstable, S82 GAP7 f153, #6479):
//
//	"When this creature enters, you may draw a card."
//
// A host (S7-09, game/augment.go): the enters trigger is its host ability. The "may" is asked as it resolves (CR 603.5).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "47eefb06-de0a-45a1-b3d4-c8196aff8e10",
		Name:         "Mer Man",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.HostETB(effects.WhenThisEnters("Mer Man — you may draw a card", func(g *game.Game, item *game.StackItem) error {
				return effects.MayChoice{Question: "Mer Man — draw a card?", Then: merManDraw}.Apply(effects.NewContext(g, item))
			})),
		},
	})
}

// merManDraw is the "yes": draw a card. An on-disk key: never renamed,
// never reused.
var merManDraw = effects.MayYes("confirm/mer-man-draw", func(ctx *effects.Context, r game.ConfirmAnswer) error {
	return effects.DrawCards{Player: r.Chooser, N: 1}.Apply(ctx)
})
