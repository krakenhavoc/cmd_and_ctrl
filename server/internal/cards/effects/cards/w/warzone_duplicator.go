package cardsw

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Warzone Duplicator — Artifact Creature — Construct {6}, 6/6 (Alchemy: The
// Brothers' War; S82 GAP8 batch g061, seam S8-34, #6479):
//
//	"Prototype {3}{U} — 3/3
//	 When this creature enters, return target creature an opponent controls
//	 with power less than this creature's power to its owner's hand. If
//	 that creature wasn't a token, conjure a duplicate of it into your hand.
//	 It perpetually gains prismatic."
//
// Prototype is the layout's (CR 702.160): the creature is 3/3 when cast
// prototyped. The target compares powers with the source as it is
// (effects.LesserPower, read again as the trigger resolves, CR 608.2b).
// The return is a keyed bounce whose tail duplicates the card (S7-13) with
// prismatic (S8-34); a token has ceased to exist and duplicates nothing.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3a5b8972-7e50-42aa-a922-fa476260fafd",
		Name:         "Warzone Duplicator",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.Targeting(
				effects.WhenThisEnters("Warzone Duplicator — return target creature an opponent controls with lesser power to its owner's hand",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						id := effects.FirstLegalBattlefieldTarget(ctx)
						if id == uuid.Nil {
							return nil
						}
						return effects.BounceToHand{Target: id, ThenTail: effects.WithCarry(ctx.ItemTail(effects.ThenDuplicateTheCarriedCardWithPrismatic), id)}.Apply(ctx)
					}),
				effects.RelativeToSource(effects.TargetCreature("target creature an opponent controls with power less than this creature's power",
					effects.OpponentControls()), effects.LesserPower()),
			), game.Purpose{RemovesByBounce: true}),
		},
	})
}
