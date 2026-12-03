package cardsu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Uktabi Kong — Creature — Ape {5}{G}{G}{G}, 8/8 (Unhinged, S82 gap batch f050,
// #6479):
//
//	"Trample
//	 When this creature enters, destroy all artifacts.
//	 Tap two untapped Apes you control: Create a 1/1 green Ape creature token."
//
// The enter trigger destroys every artifact, anyone's, as one event (Bane of
// Progress's sweep). The ability's cost taps two untapped Apes the activator
// controls; with no "another" the Kong may be one of them, and a creature
// tapped for a cost that is not the {T} symbol need not be free of summoning
// sickness (CR 302.6). Tapping it is a cost, so the token is made as the
// ability resolves, whatever happens to the Apes after.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "e2438ff9-f260-454d-a256-e38c22446f49",
		Name:            "Uktabi Kong",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		Purpose:         game.Purpose{Sweep: game.Sweep{Matches: game.SweepArtifacts, How: game.SweepDestroy}},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Uktabi Kong — destroy all artifacts",
				func(g *game.Game, item *game.StackItem) error {
					return effects.DestroyAllMatching{Match: effects.Artifact()}.Apply(effects.NewContext(g, item))
				}),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "Tap two untapped Apes you control: Create a 1/1 green Ape creature token.",
			Purpose: game.Purpose{Answers: game.AnswerValue, Tokens: 1},
			Cost: game.AbilityCost{TapOthers: &game.TapOthersCost{
				Count:  2,
				Filter: effects.TargetCreature("two untapped Apes you control", effects.HasSubtype("Ape")),
				Label:  "two untapped Apes you control",
			}},
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.CreateToken{Template: effects.TokenCard("1/1 green Ape"), N: 1}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
