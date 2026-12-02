package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Spinnerette, Arachnobat — Legendary Creature — Spider Performer
// {3}{B}{G}, 2/4 (Unfinity):
//
//	"Reach
//	 When Spinnerette enters, open an Attraction.
//	 As long as you control three or more Attractions, Spinnerette gets
//	 +2/+0 and has menace."
//
// Two statics on the one count of Attractions its controller controls,
// re-read on every layer pass: the layer 7c pump and the layer 6 menace.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "9372f286-5ea6-4abb-b695-1ad5f46efe34",
		Name:            "Spinnerette, Arachnobat",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"reach"},
		Triggered:       []game.TriggeredAbility{effects.WhenThisEntersOpenAnAttraction("Spinnerette, Arachnobat")},
		Static: []game.StaticAbility{
			{
				Label:     "As long as you control three or more Attractions, Spinnerette gets +2/+0.",
				Layer:     game.Layer7PT,
				SubLayer:  game.SubLayer7C_Modify,
				AppliesTo: effects.SelfOnly,
				Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
					if controlsThreeAttractions(g, source) {
						c.Power += 2
					}
				},
			},
			effects.KeywordGrant(func(target *game.Card, g *game.Game, source *game.Card) bool {
				return effects.SelfOnly(target, g, source) && controlsThreeAttractions(g, source)
			}, "menace"),
		},
	})
}

// controlsThreeAttractions is "you control three or more Attractions".
func controlsThreeAttractions(g *game.Game, source *game.Card) bool {
	return len(effects.PermanentsControlledByMatching(g, source.Controller, effects.HasSubtype(game.AttractionSubtype))) >= 3
}
