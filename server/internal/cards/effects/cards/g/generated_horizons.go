package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Generated Horizons — Enchantment {2}{G}{G} (Mystery Booster 2 playtest, S82
// gap7 f039, #6479):
//
//	"At the beginning of your upkeep, create a Forest land token."
//
// An upkeep trigger that makes a colourless basic-land token with the Forest
// subtype, which brings its intrinsic {T}: Add {G} (CR 305.6).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "aa471b7f-7431-48ec-b6e3-36458c472e29",
		Name:         "Generated Horizons",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Generated Horizons — create a Forest land token",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("colorless Forest land"), N: 1})),
		},
	})
}
