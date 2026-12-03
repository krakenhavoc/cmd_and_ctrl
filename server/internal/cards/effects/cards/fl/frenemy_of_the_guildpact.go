package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Frenemy of the Guildpact — Creature — Spirit {1}{G}, 3/2 (Mystery Booster 2
// playtest, S82 gap7 f038, #6479):
//
//	"Protection from enemy-colored multicolored (This creature can't be blocked,
//	 targeted, dealt damage, enchanted, or equipped by anything that's two enemy
//	 colors, such as blue and green.)"
//
// A closed-grammar protection quality (game.ProtectionQualityEnemyColoredMulticolored):
// the source is exactly two colours that are enemy colours (white-black,
// blue-red, black-green, red-white, green-blue; CR 105.1). The engine's
// protection checks (CR 702.16: damage, enchanting and equipping, blocking,
// targeting) read it like any other quality, off the source's colours after the
// layers. An ally pair, a monocoloured source and a three-colour source are not
// stopped.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "ab438a12-ec35-460d-ab70-b3dd854c4287",
		Name:            "Frenemy of the Guildpact",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.ProtectionFromEnemyColoredMulticolored},
	})
}
