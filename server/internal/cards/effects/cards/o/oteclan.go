package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Oteclán — Plane — Ixalan (Unknown Event):
//
//	"When you planeswalk to Oteclán and at the beginning of your upkeep,
//	 chaos ensues.
//	 Whenever chaos ensues, discover 3. (Exile cards from the top of your
//	 library until you exile a nonland card with that mana value or less.
//	 Cast it without paying its mana cost or put it into your hand. Put the
//	 rest on the bottom in a random order.)"
//
// The first ability makes chaos ensue for the planar controller (CR 311.7,
// game.ChaosEnsuesForEffect), which triggers every face-up plane's chaos
// ability, this one's included: Oteclán's own trigger is on the stack above
// the chaos ability it caused. Discover is "you" the planar controller.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "24b2ba5b-c1cb-4c73-89bf-94d47f468622",
		Name:         "Oteclán",
		Completeness: effects.CompletenessFull,
		Discovers:    true,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouPlaneswalkToThisAndAtYourUpkeep("Oteclán — chaos ensues",
				func(g *game.Game, item *game.StackItem) error {
					g.ChaosEnsuesForEffect(item.Controller, item.SourceCardID)
					return nil
				}),
			effects.WheneverChaosEnsues("Oteclán — discover 3", effects.Do(effects.Discover{N: 3})),
		},
	})
}
