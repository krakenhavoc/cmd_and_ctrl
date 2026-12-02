package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Shared Triumph — Enchantment {1}{W} (Onslaught, S82, #5610):
//
//	"As this enchantment enters, choose a creature type.
//	 Creatures of the chosen type get +1/+1."
//
// Brass Herald's anthem: the type is named as it enters (CR 614.12) and read
// through the layered subtypes, every creature of the type gets +1/+1
// whoever controls it, and until it is named nothing is pumped.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "64d022ab-5222-4a7a-ab8a-89749560f666",
		Name:         "Shared Triumph",
		Completeness: effects.CompletenessFull,
		AsEnters:     effects.ChooseCreatureTypeAsEnters("Shared Triumph"),
		Static: []game.StaticAbility{
			effects.TribalAnthem(effects.TribeFilter{Chosen: true}, 1, 1),
		},
	})
}
