package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mistform Skyreaver — Creature — Illusion {5}{U}{U}, 6/6 (Onslaught, S82 gap batch d047, #5610):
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
		OracleID:        "6a291cf5-13cc-4e04-a565-f36650fbe5a1",
		Name:            "Mistform Skyreaver",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated:       []effects.ActivatedAbility{effects.MistformTypeAbility("Mistform Skyreaver")},
	})
}
