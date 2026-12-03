package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hag of Ceaseless Torment — Creature — Hag Warlock {2}{B}, 2/2 (Alchemy
// Horizons: Baldur's Gate, S82 GAP7 f086, #6479):
//
//	"At the beginning of your upkeep, each opponent loses 3 life unless that
//	 player sacrifices a nonland permanent or discards a card."
//
// Thornplate Intimidator's three-way punisher (PunisherRepeat) asked once of
// each opponent in APNAP order, one question at a time: losing 3 life is always
// offered, the sacrifice only with a nonland permanent to give and the discard
// only with a card in hand (CR 608.2).
//
// No simplification.
func init() {
	effects.RegisterPunisher(hagOfCeaselessTormentPunisher, "hag-of-ceaseless-torment")
	effects.Register(effects.Spec{
		OracleID:     "0c595dc4-3692-424e-8699-9e8e663b32cc",
		Name:         "Hag of Ceaseless Torment",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Hag of Ceaseless Torment — each opponent loses 3 life unless that player sacrifices a nonland permanent or discards a card",
				func(g *game.Game, item *game.StackItem) error {
					return hagOfCeaselessTormentPunisher.Start(effects.NewContext(g, item), 1)
				}),
		},
	})
}

// hagOfCeaselessTormentPunisher is the printed punisher: 3 life a refusal.
var hagOfCeaselessTormentPunisher = effects.PunisherRepeat{Name: "Hag of Ceaseless Torment", Life: 3}
