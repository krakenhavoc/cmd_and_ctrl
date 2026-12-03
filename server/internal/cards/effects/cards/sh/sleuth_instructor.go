package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sleuth Instructor — Creature — Elephant Detective {1}{W}, 3/2 (Alchemy:
// Murders at Karlov Manor, S82 GAP7 batch f109, #6479):
//
//	"Disguise {1}{W}
//	 Whenever Sleuth Instructor or another permanent you control is turned
//	 face up, seek a non-Elephant creature card with mana value 3 or less
//	 and cloak it. This ability triggers only once."
//
// Disguise is the alternative cost. The trigger watches any permanent its
// controller controls turning face up, itself included, and is spent for the
// life of the object (CR 400.7: a new object may trigger again). The seek
// (seek.go, seam S7-03) takes one non-Elephant creature card with mana value
// 3 or less at random and cloaks it: it goes from the library straight onto
// the battlefield face down as a 2/2 with ward {2} (CR 701.58a), never
// passing through the hand.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "f1405552-b39c-4460-9563-b9f14ee483e0",
		Name:             "Sleuth Instructor",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Disguise("{1}{W}")},
		Purpose:          game.Purpose{Tutors: 1},
		Triggered: []game.TriggeredAbility{
			effects.TriggersOnlyOnce(effects.On(game.EventTurnedFaceUp, effects.S82F109AnyPermanentYouControlTurnedFaceUp,
				"Sleuth Instructor — seek a non-Elephant creature card with mana value 3 or less and cloak it",
				effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					elephant := ctx.TextSubtype("Elephant")
					return effects.S82F109SeekOnto(ctx, ctx.Controller(), func(c game.Card) bool {
						return c.IsCreature() && !c.HasSubtype(elephant) && c.ManaValue() <= 3
					}, 1, game.ZoneEntryOptions{FaceDown: game.FaceDownCloaked})
				})))),
		},
	})
}
