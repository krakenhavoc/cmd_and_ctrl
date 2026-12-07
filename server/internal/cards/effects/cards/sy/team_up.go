package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Team-Up! — Phenomenon (playtest planes, GAP8 seam S8-16, #6479):
//
//	"Whenever you encounter this Phenomenon, for the rest of the game,
//	 each player wins the game if the players to their left and right are
//	 eliminated. (Multiple players can win the game this way.)"
//
// A phenomenon (CR 312, ADR 0216 slice 5); the planar controller
// planeswalks away once it has resolved (CR 704.6f). The rule goes on
// the game (S8-16, Game.NeighboursOutWinSource) and is read at once and
// after every departure: each player still in the game whose two
// neighbouring seats have both left the game wins, all of them at once
// (CR 104.2b); a player a "can't win the game" effect stops doesn't. A
// second encounter changes nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7a7fbcc2-b139-44c7-a524-6d69651067d3",
		Name:         "Team-Up!",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouEncounterThis("Team-Up! — each player wins the game if the players to their left and right are eliminated", func(g *game.Game, item *game.StackItem) error {
				return effects.NeighboursOutWinForTheRestOfTheGame(effects.NewContext(g, item))
			}),
		},
	})
}
