package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Megaflora Jungle — Plane — Gargantikar (March of the Machine Commander, S82
// gap7 f002, #6479):
//
//	"Each creature with mana value 2 or less gets +2/+2.
//	 Whenever chaos ensues, create a 1/1 green Insect creature token with
//	 flying named Butterfly."
//
// A plane (ADR 0216 §6): the static is a layer-7c anthem over every creature
// on the battlefield, any player's, whose mana value is 2 or less (a token
// that is not a copy has mana value 0, CR 202.3), read from the command zone
// while the plane is face up (CR 901.7). The chaos ability (CR 311.7) makes
// the printed Butterfly for the planar controller.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c907333b-eae8-444f-9da3-b193289f19e2",
		Name:         "Megaflora Jungle",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1},
		Static: []game.StaticAbility{
			effects.Labelled(effects.B16Anthem(func(target *game.Card, _ *game.Game, _ *game.Card) bool {
				return target.IsCreature() && target.ManaValue() <= 2
			}, 2, 2), "Each creature with mana value 2 or less gets +2/+2."),
		},
		Triggered: []game.TriggeredAbility{
			effects.WheneverChaosEnsues("Megaflora Jungle — create a 1/1 green Insect creature token with flying named Butterfly",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 green Butterfly Insect with flying"), N: 1})),
		},
	})
}
