package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Temporal Isolation — Enchantment — Aura {1}{W} (Time Spiral, #5596):
//
//	"Flash
//	 Enchant creature
//	 Enchanted creature has shadow. (It can block or be blocked by only
//	 creatures with shadow.)
//	 Prevent all damage that would be dealt by enchanted creature."
//
// Flash is the keyword. The grant of shadow is Air Bladder's (GrantToAttached, a
// layer 6 ability grant) and the prevention is Muzzle's CR 615.1a replacement:
// the source is the permanent the Aura is attached to, whatever it would hit.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "cb5ab978-d9b1-4f2f-bf3a-5e28e96b9e2e",
		Name:            "Temporal Isolation",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash"},
		Targets:         effects.EnchantCreature(),
		Purpose:         game.Purpose{Aura: game.AuraHarm, Answers: game.AnswerPrevent},
		Static:          []game.StaticAbility{effects.GrantToAttached("shadow")},
		Replacements: []game.ReplacementEffect{
			effects.PreventAllDamageDealtByAttached("Temporal Isolation: prevent all damage that would be dealt by enchanted creature."),
		},
	})
}
