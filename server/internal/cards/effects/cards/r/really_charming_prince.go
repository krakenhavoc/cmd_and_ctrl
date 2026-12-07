package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Really Charming Prince — {1}{U} Creature — Faerie Noble 2/1 (Unknown
// Event, GAP8 batch g010, #6479):
//
//	"Flying
//	 When Really Charming Prince enters the battlefield, choose one of the
//	 following four cards at random: Piracy Charm, Sapphire Charm, Trickery
//	 Charm, and Vision Charm. You may create a copy of the chosen card and
//	 cast that copy without paying its mana cost."
//
// The charm is drawn from the keyed pick stream over the four catalog
// entries; the copy is made outside the game from its catalog template
// (CR 707.13, seam S8-03) and offered for a free cast during the trigger's
// resolution (CR 707.12, CR 608.2g). "You may create … and cast" is one
// choice: declining the cast leaves no copy (CR 707.10a). Flying is printed.
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bb3a8e94-b9f8-41dd-96a1-80c826d325ea",
		Name:         "Really Charming Prince",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Really Charming Prince — choose one of four charms at random; you may cast a copy of it without paying its mana cost",
				func(g *game.Game, item *game.StackItem) error {
					return effects.CopyRandomOneOfAndMayCastFree(effects.NewContext(g, item), []string{
						"dffde884-15bc-4985-90e2-a0888ef4cb48", // Piracy Charm
						"2ea2bf6c-a427-4d0c-b447-159959327697", // Sapphire Charm
						"bb97f7c6-6a75-4f4e-b74e-c57ce98a08fc", // Trickery Charm
						"c56d2c5b-c3e3-4236-bc38-286e250aa4f7", // Vision Charm
					})
				}),
		},
	})
}
