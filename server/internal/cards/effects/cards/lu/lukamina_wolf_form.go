package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lukamina, Wolf Form — Legendary Creature — Wolf Druid {2}{R}{G}, 4/4
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f141, #6479), a specialized
// Lukamina, Moon Druid (S7-07):
//
//	"Menace
//	 Whenever this creature specializes or attacks, create a 2/2 green Wolf
//	 creature token.
//	 When Lukamina, Wolf Form dies, it unspecializes. If it unspecializes this
//	 way, return it to the battlefield tapped."
//
// One ability with two conditions: the specialization (EventSpecialize) or the
// attack (EventAttack).
func init() {
	effects.Register(effects.Spec{
		OracleID:        "e0157b20-172e-4656-a70d-bb00510302fa",
		Name:            "Lukamina, Wolf Form",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"menace"},
		Triggered: []game.TriggeredAbility{
			effects.LukaminaWolfTrigger("Lukamina, Wolf Form"),
			effects.LukaminaDies("Lukamina, Wolf Form"),
		},
	})
}
