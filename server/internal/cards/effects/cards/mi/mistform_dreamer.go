package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mistform Dreamer — Creature — Illusion {2}{U}, 2/1 (Onslaught, S82 gap batch d047, #5610):
//
//	"Flying
//	 {1}: This creature becomes the creature type of your choice until end of turn."
//
// The shared Mistform ability: as it resolves you choose any creature type and the
// creature becomes that type until end of turn (CR 205.1a, 613.1d, 611.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "5c679c43-5990-4dcf-a36e-865c17bdea32",
		Name:            "Mistform Dreamer",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated:       []effects.ActivatedAbility{effects.MistformTypeAbility("Mistform Dreamer")},
	})
}
