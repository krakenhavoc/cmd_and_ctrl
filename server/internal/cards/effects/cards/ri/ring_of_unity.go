package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const ringOfUnityGrant = "ring-of-unity/artifact-mana"

// Ring of Unity — Artifact {7} (NAU, S82 gap batch e002, #6479):
//
//	"Artifacts you control have "{T}: Add {C}{C}.""
//
// Battery Bearer's grant on every artifact its controller controls, itself
// included: a mana ability with a tap cost that adds two colourless.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "27833a39-7a80-4cb4-9c57-88c4b323709a",
		Name:         "Ring of Unity",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: ringOfUnityGrant,
			Mana: []effects.ManaAbility{{
				Cost:     effects.ManaAbilityCost{Tap: true},
				Produced: "{C}{C}",
				Label:    "{T}: Add {C}{C}",
			}},
			Text: "{T}: Add {C}{C}.",
		}},
		Static: []game.StaticAbility{effects.Labelled(effects.GrantAbilities(func(target *game.Card, _ *game.Game, source *game.Card) bool {
			return target.IsArtifact() && target.Controller == source.Controller
		}, ringOfUnityGrant), "Artifacts you control have \"{T}: Add {C}{C}.\"")},
	})
}
