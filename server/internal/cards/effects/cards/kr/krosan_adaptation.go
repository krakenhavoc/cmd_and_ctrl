package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Krosan Adaptation — Enchantment — Aura {G} (Mystery Booster 2 playtest, S82
// gap7 f040, #6479):
//
//	"Enchant creature
//	 Storm (When you cast this spell, copy it for each spell cast before it this
//	 turn. You may choose new targets for the copies. The copies enter as tokens.)
//	 Enchanted creature gets +1/+0 and has vigilance."
//
// Wings of Aesthir's static (+1/+0 and a keyword) with the shared Storm trigger
// (CR 702.40). Each copy of the Aura spell is a token Aura that enters
// attached to the creature it targets.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6121d856-2dc9-4a43-b2b3-16af889eaa1f",
		Name:         "Krosan Adaptation",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Triggered:    []game.TriggeredAbility{effects.Storm()},
		Static:       []game.StaticAbility{effects.PumpAttached(1, 0), effects.GrantToAttached("vigilance")},
	})
}
