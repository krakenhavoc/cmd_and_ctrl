package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Daru Spiritualist — Creature — Human Cleric {1}{W}, 1/1 (Scourge, S82
// older-set gap d026, #5608):
//
//	"Whenever a Cleric creature you control becomes the target of a spell or
//	 ability, it gets +0/+2 until end of turn."
//
// Task Force's watch on a creature becoming a target, for any Cleric you
// control (the Spiritualist is one). One trigger per targeting event; the
// creature is recorded as the object it was (CR 400.7) and a Cleric that has
// left by resolution is skipped.
//
// No simplification.
func init() {
	const label = "Daru Spiritualist — it gets +0/+2 until end of turn"
	t := effects.OldD026PumpTheTargetedCreature(label, 0, 2)
	t.AppliesTo = effects.OldD026ACreatureYouControlOfTypeBecameATarget("Cleric")
	effects.Register(effects.Spec{
		OracleID:     "e58a5631-dd00-4b1b-a2aa-2558bb0ff62f",
		Name:         "Daru Spiritualist",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{t},
	})
}
