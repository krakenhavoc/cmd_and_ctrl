package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Quicksilver Lapidary — Creature — Phyrexian Artificer {U}{R}, 1/1 (Alchemy):
//
//	"When Quicksilver Lapidary enters, conjure a card named Mox Opal into
//	 your hand."
//
// Mox Opal is a real conjured card (ADR 0099 amendment 2026-11-24).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e7b3dab1-7d27-4e57-b66f-542442663b92",
		Name:         "Quicksilver Lapidary",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Quicksilver Lapidary — conjure a card named Mox Opal into your hand",
				effects.Do(effects.CheckConjure("Quicksilver Lapidary",
					effects.Conjure{Names: []string{"Mox Opal"}, Zone: game.ZoneHand}))),
		},
	})
}
