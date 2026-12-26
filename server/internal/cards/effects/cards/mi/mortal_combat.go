package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mortal Combat — Enchantment {2}{B}{B} (Torment, S82 gap d004, #5612):
//
//	"At the beginning of your upkeep, if twenty or more creature cards are in your
//	 graveyard, you win the game."
//
// Battle of Wits' upkeep win with an intervening "if" (CR 603.4), checked when the
// upkeep begins and again as the trigger resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "dc9d1d0c-5310-460a-a3cd-1ff1f4f83c8f",
		Name:         "Mortal Combat",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{WinsGame: &game.WinCondition{Kind: game.WinGraveyardCreaturesAtLeast, N: 20}},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBeginUpkeep, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return ev.Actor == source.Controller && effects.S82OldD004CreatureCardsInYourGraveyardAtLeast(g, source.Controller, 20)
			}, "Mortal Combat — if twenty or more creature cards are in your graveyard, you win the game",
				func(g *game.Game, item *game.StackItem) error {
					if !effects.S82OldD004CreatureCardsInYourGraveyardAtLeast(g, item.Controller, 20) {
						return nil
					}
					return effects.WinTheGame{Player: item.Controller}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
