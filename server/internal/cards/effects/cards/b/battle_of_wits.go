package cardsb

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Battle of Wits — Enchantment {3}{U}{U} (Secret Lair Drop):
//
//	"At the beginning of your upkeep, if you have 200 or more cards in your
//	 library, you win the game."
//
// Felidar Sovereign's win (CR 104.2b) over the size of the controller's
// library. The trigger has an intervening "if" (CR 603.4): it triggers only when
// the library holds 200 or more cards as the upkeep begins, and the count is
// read again as it resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9b544415-841d-4038-841b-efb0cede5c24",
		Name:         "Battle of Wits",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBeginUpkeep, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return ev.Actor == source.Controller && battleOfWitsLibrary(g, source.Controller)
			}, "Battle of Wits — if you have 200 or more cards in your library, you win the game",
				func(g *game.Game, item *game.StackItem) error {
					if !battleOfWitsLibrary(g, item.Controller) {
						return nil
					}
					return effects.WinTheGame{Player: item.Controller}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

// battleOfWitsLibrary is the intervening "if": the player's library holds 200 or
// more cards.
func battleOfWitsLibrary(g *game.Game, player uuid.UUID) bool {
	p := g.PlayerByIDForEffect(player)
	return p != nil && !p.Eliminated && p.Library != nil && len(p.Library.Cards) >= 200
}
