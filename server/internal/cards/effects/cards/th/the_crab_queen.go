package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Crab Queen — {3}{U} Legendary Creature — Crab Human 1/6 (Unknown
// Event, GAP8 batch g010, #6479):
//
//	"Whenever The Crab Queen attacks, create a token that's a copy of one of
//	 the following at random: Skitter Eel; Skittering Crustacean; Ruin Crab;
//	 Charix, the Raging Isle; Scuttletide; or Heartstone."
//
// One draw from the keyed pick stream over the six cards' catalog entries and
// a token copy of the one drawn (CR 707.2, seam S8-03 / f275's
// CreateTokenCopyOfRandomOneOf). No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "232df79b-b848-4148-a0a6-2c7a91d7bf84",
		Name:         "The Crab Queen",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks("The Crab Queen — create a token that's a copy of one of six cards at random",
				func(g *game.Game, item *game.StackItem) error {
					return effects.CreateTokenCopyOfRandomOneOf(effects.NewContext(g, item), []string{
						"75132177-0881-4158-9d65-73f5ba9d4402", // Skitter Eel
						"9a6d8d37-fcf9-4974-89f5-3500e9da3518", // Skittering Crustacean
						"8afc00d4-a1c6-4329-af2c-a7f58a0c33e7", // Ruin Crab
						"c38cc5fe-936a-4d61-a816-9be773ae1d02", // Charix, the Raging Isle
						"2be9c1e6-0226-497a-b548-21bf1cfbc286", // Scuttletide
						"8f8ebf49-37c5-4da0-9cee-84ad22ab5d37", // Heartstone
					})
				}),
		},
	})
}
