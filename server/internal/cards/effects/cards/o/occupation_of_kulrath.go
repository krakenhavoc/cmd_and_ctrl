package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Occupation of Kulrath — Battle — Control Point {1}{R}, defense 2
// (Unknown Event playtest, GAP9 seam S9-18, #6479):
//
//	"(An opponent may attack this battle. When an opponent defeats it,
//	 exile it, then return it to the battlefield under their control.)
//	 When this battle enters, you may discard a card. If you do, draw a
//	 card.
//	 {T}: Add {R}."
//
// A Control Point chooses no protector, so its controller defends it and
// every opponent may attack it (game.IsControlPoint, CR 310.9a-b). The
// defeat trigger is WhenAnOpponentDefeatsThisControlPoint: the battle
// comes back under the defeater's control as a new object with its
// printed defense (CR 310.4b), and its entry trigger fires again for its
// new controller.
//
// No simplification.
func init() {
	const lootLabel = "Occupation of Kulrath — you may discard a card; if you do, draw a card"
	effects.Register(effects.Spec{
		OracleID:     "99763d8f-a251-47b9-83e6-153a023628c0",
		Name:         "Occupation of Kulrath",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters(lootLabel, func(g *game.Game, item *game.StackItem) error {
				return effects.B39MayDiscardThenDraw(1, false, lootLabel, effects.DrawOneIfDiscarded)(effects.NewContext(g, item))
			}),
			effects.WhenAnOpponentDefeatsThisControlPoint("Occupation of Kulrath — exile it, then return it under the defeater's control", 0),
		},
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{R}",
			Label:    "{T}: Add {R}",
		}},
	})
}
