package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Opal Guardian — Enchantment {W}{W}{W} (Time Spiral, #5596):
//
//	"When an opponent casts a creature spell, if this permanent is an
//	 enchantment, this enchantment becomes a 3/4 Gargoyle creature with flying
//	 and protection from red."
//
// Opal Gargoyle's shape (a CR 603.4 intervening "if": the cast is checked as the
// ability triggers and the enchantment as it resolves). The effect has no
// duration (CR 611.2a) and does not say "in addition", so the permanent stops
// being an enchantment (CR 205.1a) and the ability cannot trigger again; it
// keeps its colour. It gains flying and protection from red with the change.
//
// No simplification.
func init() {
	const label = "Opal Guardian — it becomes a 3/4 Gargoyle creature with flying and protection from red"
	effects.Register(effects.Spec{
		OracleID:     "b7c2c174-668d-4094-9aef-8b60c504b9b4",
		Name:         "Opal Guardian",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, effects.S82OldB721OpponentCastWhileEnchantment(effects.Creature()), label,
				effects.ThisEnchantmentBecomesACreature("Gargoyle", 3, 4, label,
					game.AddKeywordsMod("flying", game.ProtectionFromColor("R")))),
		},
	})
}
