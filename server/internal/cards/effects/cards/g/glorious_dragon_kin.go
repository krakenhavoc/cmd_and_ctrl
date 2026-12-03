package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Glorious Dragon-Kin — Artifact Creature — Dragon {7}, 6/6 (Unknown Event, S82
// gap7 batch f058, #6479):
//
//	"Flying
//	 As Glorious Dragon-Kin enters the battlefield, choose a color.
//	 Artifact creatures and Dragons you control have protection from the chosen
//	 color."
//
// The colour is chosen as it enters (Voice of All's AsEnters, stored on the
// permanent) and the protection is a layer 6 grant over the controller's artifact
// creatures and Dragon creatures, itself included, read from that choice; before a
// colour is chosen none have it, the weaker direction.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "d7431781-a9ba-4c1e-8aca-e30b6efe04e3",
		Name:            "Glorious Dragon-Kin",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		AsEnters:        effects.ChooseColorAsEnters(game.ColorForProtection, "Glorious Dragon-Kin"),
		Static: []game.StaticAbility{{
			Layer: game.Layer6Ability,
			Label: "Artifact creatures and Dragons you control have protection from the chosen color.",
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target != nil && source != nil && source.ChosenColor != "" &&
					target.Controller == source.Controller && target.IsCreature() &&
					(target.IsArtifact() || target.HasSubtype(source.TextSubtype("Dragon")))
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
				if tok := game.ProtectionFromColor(source.ChosenColor); tok != "" {
					c.Abilities = game.AppendKeywordAbility(c.Abilities, tok)
				}
			},
		}},
	})
}
