package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Phyrexian Chimney Imp — Creature — Phyrexian Imp {4}{B/P}, 2/3 (Unknown
// Event, S82 gap7 f066, #6479):
//
//	"({B/P} can be paid with either {B} or 2 life.)
//	 Flying
//	 When Phyrexian Chimney Imp dies, target opponent puts two cards from their
//	 hand on top of their library in any order."
//
// Chimney Imp's put-back with two cards: the targeted opponent chooses the
// cards and their order (PutFromHandOnTopInAnyOrder, N = 2); an opponent with
// fewer cards in hand puts back what they have.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "c518f551-112c-4504-a905-e6cb42423638",
		Name:            "Phyrexian Chimney Imp",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisDies("Phyrexian Chimney Imp — target opponent puts two cards from their hand on top of their library in any order",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, t := range ctx.LegalTargets() {
						if t.Kind == game.TargetPlayer {
							return effects.PutFromHandOnTopInAnyOrder{
								Player: t.ID,
								N:      2,
								Label:  "Phyrexian Chimney Imp — put two cards from your hand on top of your library",
							}.Apply(ctx)
						}
					}
					return nil
				}),
				effects.TargetPlayer("target opponent", effects.Opponent())),
		},
	})
}
