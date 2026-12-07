package cardsgr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Growing Detective — Creature — Dryad Detective {2}{G}, 3/3 (Unknown Event playtest):
//
//	"At the beginning of your upkeep, if all your commanders have been revealed, put a +1/+1 counter on Growing Detective."
//
// An intervening "if" (CR 603.4): asked as the upkeep begins and again as the ability resolves.
//
// "If all your commanders have been revealed" is the engine's CommandersAllRevealedForEffect: every commander
// begins the game face up (CR 903.6), so it is yes for every seated player (S7-22, docs/adding-cards.md).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0b03c468-aaa6-4056-a16f-ade967a6884b",
		Name:         "Growing Detective",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.InterveningIfYou("all your commanders have been revealed",
				func(g *game.Game, you uuid.UUID) bool { return g.CommandersAllRevealedForEffect(you) },
				effects.AtYourUpkeep("Growing Detective — put a +1/+1 counter on it",
					effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1}))),
		},
	})
}
