package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Old Fogey — Summon — Dinosaur {G}{G}, 7/7 (Unglued, #6479 f157):
//
//	"Phasing, cumulative upkeep {1}, echo {G}{G}, fading 3, bands with other
//	 Dinosaurs, protection from Homarids, snow-covered plainswalk, flanking,
//	 rampage 2"
//
// "Summon" is the obsolete word for a creature (CR Glossary), which the type
// line parser reads as one. The keywords are the engine's: the upkeep
// triggers and the fading replacement are the same rows other cards register,
// "bands with other Dinosaurs" a band quality by creature type
// (game.BandsWithOtherType), and "snow-covered plainswalk" the snow
// plainswalk token (a snow Plains is what the card means by a snow-covered
// one).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9fc8eeea-a146-44de-ab79-0f41c59003a5",
		Name:         "Old Fogey",
		Completeness: effects.CompletenessFull,
		PrintedKeywords: []string{
			"phasing", game.BandsWithOtherType("Dinosaur"), "protection from Homarids",
			"snow plainswalk", "flanking", "rampage 2",
		},
		Replacements: []game.ReplacementEffect{effects.Fading(3)},
		Triggered: []game.TriggeredAbility{
			effects.CumulativeUpkeep("Old Fogey — cumulative upkeep {1}", "{1}"),
			effects.Echo("Old Fogey", "{G}{G}"),
			effects.FadingUpkeep(),
		},
	})
}
