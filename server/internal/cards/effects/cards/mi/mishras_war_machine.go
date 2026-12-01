package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mishra's War Machine — Artifact Creature — Juggernaut {7}, 5/5 (Antiquities, S82 OLD b885, #5640):
//
//	"Banding
//	 At the beginning of your upkeep, this creature deals 3 damage to you unless you discard a
//	 card. If it deals damage to you this way, tap it."
//
// Banding is the engine's (game/banding.go, ADR 0224). The upkeep asks for a discard; declining, or
// having no card to discard, makes the War Machine deal 3 damage to you (as it last existed if it
// has left, CR 608.2h), and it taps only if that damage was dealt, so a prevented point leaves it untapped.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "18b1f96f-de35-4f0a-8b0e-81576471fd15",
		Name:            "Mishra's War Machine",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordBanding},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Mishra's War Machine — 3 damage to you unless you discard a card", effects.OldB885MishrasWarMachineUpkeep),
		},
	})
}
