package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Realms Befitting My Majesty — Scheme (Archenemy: Nicol Bolas, GAP7 batch
// f221, seam S7-19, #6479):
//
//	"When you set this scheme in motion, search your library for up to two
//	 basic land cards, put them onto the battlefield tapped, then shuffle."
//
// Migration Path's search (CmdrB21UpToTwoBasicsTapped), run by the scheme's
// controller.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1b2b25fa-cf36-48ae-8731-20af8407b27f",
		Name:         "Realms Befitting My Majesty",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.WhenYouSetThisSchemeInMotion("Realms Befitting My Majesty — search for up to two basic lands, put them onto the battlefield tapped",
				func(g *game.Game, item *game.StackItem) error {
					return effects.CmdrB21UpToTwoBasicsTapped(effects.NewContext(g, item), "Realms Befitting My Majesty")
				}), game.Purpose{Lands: 2}),
		},
	})
}
