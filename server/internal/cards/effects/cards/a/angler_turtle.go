package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Angler Turtle — Creature — Turtle {5}{U}{U}, 5/7 (M19 Gift Pack,
// #5524):
//
//	"Hexproof
//	 Creatures your opponents control attack each combat if able."
//
// Grand Melee's attack half (AttacksEachCombatWhere, CR 508.1d), scoped
// to creatures a player other than the Turtle's controller controls,
// read at every layer pass, so a creature an opponent casts or gains
// control of later is reached too. The requirement is the plain
// "attacks each combat if able": at a multiplayer table it is obeyed by
// attacking any player, planeswalker or battle the creature can attack,
// not only the Turtle's controller. A creature that can't attack, or
// could only by paying a cost, is not made to (CR 508.1d). The
// requirement belongs to the Turtle, so it is attributed to it in a
// refusal and ends when the Turtle leaves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "a09da13e-f8a3-410e-941a-9912d2cfe7de",
		Name:            "Angler Turtle",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"hexproof"},
		Static: []game.StaticAbility{
			effects.AttacksEachCombatWhere(func(target *game.Card, g *game.Game, source *game.Card) bool {
				return g.IsOpponent(source.Controller, target.Controller)
			}),
		},
	})
}
