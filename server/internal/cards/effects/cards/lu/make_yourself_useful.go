package cardslu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Make Yourself Useful — Scheme (Archenemy: Nicol Bolas, GAP7 batch f223,
// seam S7-19, #6479):
//
//	"When you set this scheme in motion, destroy target creature an opponent
//	 controls. If a creature is destroyed this way, you gain life equal to its
//	 toughness."
//
// Acolyte Hybrid's keyed destruction: the life gain is a tail that runs only
// for a creature that really was destroyed (an indestructible one, or one a
// replacement kept off the graveyard, gains nothing). The toughness is its
// last-known toughness, read as the destruction is made (CR 608.2h), and
// nothing is gained for a toughness of zero or less (CR 107.1b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1e502010-4cea-485b-ac89-abcbc725ba13",
		Name:         "Make Yourself Useful",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenYouSetThisSchemeInMotion("Make Yourself Useful — destroy target creature an opponent controls; if it is destroyed, gain life equal to its toughness",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					victim := effects.FirstLegalBattlefieldTarget(ctx)
					if victim == uuid.Nil {
						return nil
					}
					c, ok := g.LookupCardForEffect(victim)
					if !ok {
						return nil
					}
					return g.DestroyPermanentsKeyedForEffect([]uuid.UUID{victim},
						effects.WithN(ctx.ItemTail(makeYourselfUsefulGain), c.CurrentToughness()))
				}),
				effects.TargetCreature("target creature an opponent controls", effects.OpponentControls())),
		},
	})
}

// makeYourselfUsefulGain is the life gain for the toughness carried, only when
// the creature was destroyed. An on-disk key: never renamed, never reused.
var makeYourselfUsefulGain = effects.CardTail("then/make-yourself-useful-gain-life", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 || o.Tail.N <= 0 {
		return nil
	}
	return effects.GainLife{Player: ctx.Controller(), Amount: o.Tail.N}.Apply(ctx)
})
