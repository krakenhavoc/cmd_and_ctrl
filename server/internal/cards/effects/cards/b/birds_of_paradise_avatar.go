package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Birds of Paradise Avatar — Vanguard (MTGO Vanguard, hand +0, life -3):
//
//	"Lands you control have "{T}: Add one mana of any color.""
//
// A static ability of a vanguard (CR 902.7, ADR 0232): it grants a mana
// ability to its owner's lands, in the same way a permanent's would. No
// simplification.
func init() {
	const grantKey = "birds-of-paradise-avatar/any-color"
	effects.Register(effects.Spec{
		OracleID:     "3a51a1e3-bb9f-4464-8878-22c1698b8db3",
		Name:         "Birds of Paradise Avatar",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key:  grantKey,
			Text: "{T}: Add one mana of any color.",
			Mana: []effects.ManaAbility{{
				Cost:     effects.ManaAbilityCost{Tap: true},
				Produced: "{W|U|B|R|G}",
				Label:    "Add one mana of any color",
			}},
		}},
		Static: []game.StaticAbility{effects.Labelled(effects.GrantAbilities(effects.LandsYouControl, grantKey), "Lands you control have \"{T}: Add one mana of any color.\"")},
	})
}
