package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Pili-Pala — Artifact Creature — Scarecrow {2}, 1/1 (Shadowmoor, #5591):
//
//	"Flying
//	 {2}, {Q}: Add one mana of any color. ({Q} is the untap symbol.)"
//
// A mana ability (CR 605.1a) whose cost untaps it (CR 107.6; #5458, S82,
// game.ManaAbilityShape.UntapCost): it can be paid only while Pili-Pala is
// tapped, and not while it is summoning sick (CR 302.6). Untapping is not
// tapping for mana, so no "tapped for mana" trigger sees it. The colour is
// any of the five, not narrowed to the commander's identity. The
// auto-tapper never plans it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "ad97333e-733c-402f-8ca3-e836c96b843c",
		Name:            "Pili-Pala",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Untap: true, Mana: "{2}"},
			Produced: "{W|U|B|R|G}",
			Label:    "{2}, {Q}: Add one mana of any color",
		}},
	})
}
