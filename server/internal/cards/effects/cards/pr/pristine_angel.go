package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Pristine Angel — Creature — Angel {4}{W}{W} 4/4 (Commander 2019, S82 older-set gap c008, #5517):
//
//	"Flying
//	 As long as this creature is untapped, it has protection from artifacts and
//	 from each color.
//	 Whenever you cast a spell, you may untap this creature."
//
// The protection is a layer 6 grant to the Angel itself, read live on every pass
// (CR 611.3a) and applying only while it is untapped (Spectral Guardian's grant
// shape): protection from artifacts (Angelic Curator's keyword) and from each of the
// five colours (Iridescent Angel's five protections, CR 702.16h). The untap is a
// "you may" on every spell its controller casts, asked as the trigger resolves.
//
// No simplification.
func init() {
	grant := game.StaticAbility{
		Layer: game.Layer6Ability,
		Label: "As long as this creature is untapped, it has protection from artifacts and from each color.",
		AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
			return source != nil && target.InstanceID == source.InstanceID && !source.Tapped
		},
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
			for _, kw := range append([]string{"protection from artifacts"}, effects.OdyProtectionFromEachColor()...) {
				c.Abilities = game.AppendKeywordAbility(c.Abilities, kw)
			}
		},
	}
	effects.Register(effects.Spec{
		OracleID:        "275f70e9-a5b8-4eeb-935d-8f4cffc3293b",
		Name:            "Pristine Angel",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Static:          []game.StaticAbility{grant},
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.WheneverYouCast(nil, "Pristine Angel — you may untap this creature", effects.UntapThisPermanentEffect),
				"Pristine Angel — untap it?"),
		},
	})
}
