package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lunar Hatchling — Creature — Alien Beast {4}{G}{U} 6/6 (Doctor Who, S82
// GAP9 h022):
//
//	"Flying, trample
//	 Basic landcycling {2}
//	 Escape—{4}{G}{U}, Exile a land you control, Exile five other cards
//	 from your graveyard."
//
// S9-12: an escape offer with a second, battlefield component
// (EscapeExilingAPermanent). The five graveyard cards ride alt_cost_ids
// as any escape's do, and the land rides exile_permanent_ids; both are
// paid with the spell on the stack (CR 601.2h), and the offer is withheld
// while the caster controls no land (CR 118.3).
func init() {
	effects.Register(effects.Spec{
		OracleID:         "cb2c8ea9-c125-4742-a562-b693254152e5",
		Name:             "Lunar Hatchling",
		Completeness:     effects.CompletenessFull,
		PrintedKeywords:  []string{"flying", "trample"},
		Activated:        []effects.ActivatedAbility{effects.BasicLandcycling("{2}")},
		CastableZones:    []game.ZoneKind{game.ZoneGraveyard},
		AlternativeCosts: []game.AlternativeCost{effects.EscapeExilingAPermanent("{4}{G}{U}", "a land you control", "land", 5)},
	})
}
