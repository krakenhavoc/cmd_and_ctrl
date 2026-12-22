package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Crosis's Charm — Instant {U}{B}{R} (Planeshift, #5615):
//
//	"Choose one —
//	 • Return target permanent to its owner's hand.
//	 • Destroy target nonblack creature. It can't be regenerated.
//	 • Destroy target artifact."
//
// A modal spell (CR 700.2) whose bullets are the catalog's mode bodies:
// BounceTheModesTarget to the OWNER's hand, so a stolen permanent goes
// home; Malice's destruction, which a regeneration shield does not stop
// (CR 701.19c); and DestroyTheModesTarget. Each bullet's target is
// checked against its own clause at announce and again at resolution
// (CR 608.2b), so a creature that turned black in response survives.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e59d70a2-40ac-45b0-995d-65b9caa290c8",
		Name:         "Crosis's Charm",
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Completeness: effects.CompletenessFull,
		Modes: effects.ChooseOne(
			effects.ModeWithPurpose(effects.ModeDoing("Return target permanent to its owner's hand.",
				effects.TargetPermanent("target permanent"),
				effects.BounceTheModesTarget), game.Purpose{RemovesByBounce: true}), // #7088: a bounce, which indestructible does not stop
			effects.ModeDoing("Destroy target nonblack creature. It can't be regenerated.",
				effects.TargetCreature("target nonblack creature", effects.NonBlack()),
				func(_ *game.StackItem, ctx *effects.Context, occ int) error {
					t, ok := effects.ModeTarget(ctx, occ)
					if !ok {
						return nil
					}
					return effects.DestroyTarget{Target: t.ID, CantBeRegenerated: true}.Apply(ctx)
				}),
			effects.ModeDoing("Destroy target artifact.",
				effects.TargetPermanent("target artifact", effects.Artifact()),
				effects.DestroyTheModesTarget),
		),
	})
}
