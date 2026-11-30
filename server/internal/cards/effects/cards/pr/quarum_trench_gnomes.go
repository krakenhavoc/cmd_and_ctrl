package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Quarum Trench Gnomes — Creature — Gnome {3}{R}, 1/1 (Legends, S82 OLD
// b866, #5639):
//
//	"{T}: If target Plains is tapped for mana, it produces colorless mana
//	 instead of white mana. (This effect lasts indefinitely.)"
//
// A replacement effect on the target Plains (CR 614.1a, 106.12b) that lasts
// indefinitely (CR 611.2a): game.ModLandManaWhiteToColorless, pinned to that
// land (CR 400.7) so it ends when the Plains leaves the battlefield. Only
// white mana is replaced, one for one; the auto-tap planner prices it like
// any other production replacement. A tap ability, so summoning sickness
// applies.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ce5e52c9-4cb1-42aa-8403-bcd143d68704",
		Name:         "Quarum Trench Gnomes",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: If target Plains is tapped for mana, it produces colorless mana instead of white mana.",
			Purpose: game.Purpose{Answers: game.AnswerRestrict},
			Cost:    effects.TapCost(),
			Targets: effects.TargetPermanent("target Plains", effects.Subtype("Plains")),
			Effect:  effects.OldB866TargetPlainsProducesColorless,
		}},
	})
}
