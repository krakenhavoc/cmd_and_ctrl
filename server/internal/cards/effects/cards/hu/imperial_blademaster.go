package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Imperial Blademaster — Creature — Human Samurai {1}{R}{W}, 2/3 (Alchemy:
// Kamigawa, Arena; S82 gap7 batch f211, #6479):
//
//	"Double strike
//	 Whenever a Samurai or Warrior you control attacks alone, draft a card
//	 from Imperial Blademaster's spellbook."
//
// The trigger is Kamigawa's shared "Samurai or Warrior attacks alone"
// condition (NeoB09SamuraiOrWarriorAttacksAlone, CR 506.5); the draft is
// the S7-18 seam (spellbooks.go).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "af33a600-f014-4388-b7c4-3773dcfeda2f",
		Name:            "Imperial Blademaster",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"double strike"},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventAttack, effects.NeoB09SamuraiOrWarriorAttacksAlone,
				"Imperial Blademaster — draft a card from Imperial Blademaster's spellbook",
				effects.Do(effects.DraftFromSpellbook{Book: effects.CheckSpellbook("Imperial Blademaster")})),
		},
	})
}
