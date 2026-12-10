package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Morinfen Avatar — Vanguard (MTGO Vanguard, hand +0, life +30):
//
//	"At the beginning of your upkeep, you lose 1 life for each permanent
//	 you control."
//
// A triggered ability of a vanguard (CR 902.7, ADR 0232). The permanents
// are counted as the ability resolves (CR 608.2h). No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a3406efc-9926-44df-ac29-e91f1ff42e90",
		Name:         "Morinfen Avatar",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Morinfen Avatar — you lose 1 life for each permanent you control",
				func(g *game.Game, item *game.StackItem) error {
					n := effects.CountControlled(g, item.Controller, func(game.Card) bool { return true })
					if n <= 0 {
						return nil
					}
					return g.ChangePlayerLifeForEffect(item.SourceCardID, item.Controller, -n)
				}),
		},
	})
}
