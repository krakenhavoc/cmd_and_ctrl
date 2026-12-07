package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Skirk Volcanist — Creature — Goblin {3}{R}, 3/1 (Scourge, #5608, #6479):
//
//	"Morph—Sacrifice two Mountains. (You may cast this card face down as a
//	 2/2 creature for {3}. Turn it face up any time for its morph cost.)
//	 When this creature is turned face up, it deals 3 damage divided as you
//	 choose among one, two, or three target creatures."
//
// The morph cost is Fathom Seer's pick of two permanents with a land subtype,
// sacrificed rather than returned (effects.MorphSacrifice,
// game.FaceUpReturnCost.Sacrifice): the turn_face_up action names the two
// Mountains, only Mountains that can be sacrificed are offered, and they are
// sacrificed as the cost before the permanent turns face up (CR 702.37e). The
// trigger divides 3 damage among one to three target creatures as it is put
// on the stack (CR 603.3d, 601.2d), as Bogardan Hellkite divides.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "cbcf6924-3e97-4940-867a-3cedd4052c9f",
		Name:             "Skirk Volcanist",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.MorphSacrifice("Mountain", 2)},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisIsTurnedFaceUp("Skirk Volcanist — 3 damage divided among one, two, or three target creatures",
					func(g *game.Game, item *game.StackItem) error {
						return effects.DealDividedDamage(effects.NewContext(g, item))
					}),
				effects.TargetCreature("one, two, or three target creatures").WithCount(1, 3).Dividing(effects.Divide(3))),
		},
	})
}
