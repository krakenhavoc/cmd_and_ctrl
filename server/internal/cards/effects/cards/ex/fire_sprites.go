package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Fire Sprites — Creature — Faerie {1}{G}, 1/1 (Legends, S82 OLD batch 882, #5639):
//
//	"Flying
//	 {G}, {T}: Add {R}."
//
// Flying is a printed keyword. The mana ability costs {G} and the tap, a filter
// into red; the {G} is paid from the pool or another source before it
// resolves (CR 605.3a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "fc5e42b5-4da2-4777-828b-138c0a5d234f",
		Name:            "Fire Sprites",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true, Mana: "{G}"},
			Produced: "{R}",
			Label:    "{G}, {T}: Add {R}",
		}},
	})
}
