package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dragonfly Pilot — Creature — Fox Pilot {W}, 1/1 (Alchemy):
//
//	"When this creature enters, conjure a card named Dragonfly Suit into
//	 your hand.
//	 This creature crews Vehicles as though its power were 2 greater."
//
// The crew bonus is the Pilot token's static (CrewsAsThoughPowerGreater): the
// creature's own ability, so it counts extra only while it has it. Dragonfly
// Suit is a real conjured card (ADR 0099 amendment 2026-11-24).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1d5f2d48-621f-4104-90b6-41bf31606265",
		Name:         "Dragonfly Pilot",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.CrewsAsThoughPowerGreater(2, game.CostPowerCrew)},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Dragonfly Pilot — conjure a card named Dragonfly Suit into your hand",
				effects.Do(effects.CheckConjure("Dragonfly Pilot",
					effects.Conjure{Names: []string{"Dragonfly Suit"}, Zone: game.ZoneHand}))),
		},
	})
}
