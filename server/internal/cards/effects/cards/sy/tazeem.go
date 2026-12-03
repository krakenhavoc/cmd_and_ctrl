package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tazeem — Plane — Zendikar (Planechase Anthology):
//
//	"Creatures can't block.
//	 Whenever chaos ensues, draw a card for each land you control."
//
// Bedlam's block rule, on a plane (CR 901.7: the face-up plane's statics
// affect the game). "You" on the chaos ability is the planar controller.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "97f708de-9271-4137-a9fe-dda25b922900",
		Name:         "Tazeem",
		Completeness: effects.CompletenessFull,
		BlockRules: []game.BlockRule{
			effects.CantBlockAttackers(effects.OnMatching(effects.Creature()), effects.OnMatching(effects.Creature()), "Tazeem: creatures can't block"),
		},
		Triggered: []game.TriggeredAbility{
			effects.WheneverChaosEnsues("Tazeem — draw a card for each land you control",
				func(g *game.Game, item *game.StackItem) error {
					n := 0
					for _, c := range g.BattlefieldCardsForEffect() {
						if c.Controller == item.Controller && c.IsLand() {
							n++
						}
					}
					return effects.DrawCards{N: n}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
