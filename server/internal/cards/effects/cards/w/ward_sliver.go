package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ward Sliver — Creature — Sliver {4}{W} 2/2 (Secret Lair Drop, S82 older-set gap c005, #5462):
//
//	"As this creature enters, choose a color.
//	 All Slivers have protection from the chosen color."
//
// The colour is chosen as it enters (AsEnters, stored on the permanent) and the
// protection is a layer 6 grant to every Sliver on the battlefield, whoever
// controls it, read from that choice (Voice of All's grant, on the whole tribe).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7c259e83-1d85-4267-a2e6-1a0fbacae3fe",
		Name:         "Ward Sliver",
		Completeness: effects.CompletenessFull,
		AsEnters:     effects.ChooseColorAsEnters(game.ColorForProtection, "Ward Sliver"),
		Static: []game.StaticAbility{{
			Layer: game.Layer6Ability,
			Label: "All Slivers have protection from the chosen color.",
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return source.ChosenColor != "" && target.HasSubtype(source.TextSubtype("Sliver"))
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
				if tok := game.ProtectionFromColor(source.ChosenColor); tok != "" {
					c.Abilities = game.AppendKeywordAbility(c.Abilities, tok)
				}
			},
		}},
	})
}
