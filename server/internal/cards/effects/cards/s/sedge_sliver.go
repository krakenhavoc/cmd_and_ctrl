package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

const (
	sedgeSliverPumpGrant  = "sedge-sliver/swamp-pump"
	sedgeSliverRegenGrant = "sedge-sliver/regenerate"
)

// Sedge Sliver — Creature — Sliver {2}{R}, 2/2 (Secret Lair Drop):
//
//	"All Sliver creatures have "This creature gets +1/+1 as long as you control a
//	 Swamp."
//	 All Slivers have "{B}: Regenerate this permanent.""
//
// Two grants to every Sliver at the table (ADR 0093). The first is a granted static in
// layer 7c ("This creature gets +1/+1 as long as you control a Swamp", Arctic Aven's
// land-type pump: any permanent its controller controls with the Swamp subtype counts,
// "you" the Sliver's controller), which a layer-6 grant may carry. The second is Clot
// Sliver's granted {B}-for-regeneration ability, each Sliver shielding itself.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "027b0223-173f-4f8b-a38c-59bab391f472",
		Name:         "Sedge Sliver",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{
			{
				Key: sedgeSliverPumpGrant,
				Static: []game.StaticAbility{{
					Label:     "This creature gets +1/+1 as long as you control a Swamp.",
					Layer:     game.Layer7PT,
					SubLayer:  game.SubLayer7C_Modify,
					AppliesTo: effects.SelfWhileYouControlA(effects.Subtype("Swamp")),
					Apply:     effects.PumpBy(1, 1),
				}},
				Text: "This creature gets +1/+1 as long as you control a Swamp.",
			},
			{
				Key: sedgeSliverRegenGrant,
				Activated: []effects.ActivatedAbility{{
					Label:   "{B}: Regenerate this permanent.",
					Purpose: game.Purpose{Answers: game.AnswerSurvive, SurvivesSourceOnly: true},
					Cost:    effects.ManaCost("{B}"),
					Effect: func(g *game.Game, item *game.StackItem) error {
						return effects.Regenerate{Target: item.SourceCardID}.Apply(effects.NewContext(g, item))
					},
				}},
				Text: "{B}: Regenerate this permanent.",
			},
		},
		Static: []game.StaticAbility{
			effects.TribalAbilityGrant(effects.TribeFilter{Tribes: []string{"Sliver"}}, sedgeSliverPumpGrant),
			effects.TribalAbilityGrant(effects.TribeFilter{Tribes: []string{"Sliver"}}, sedgeSliverRegenGrant),
		},
	})
}
