package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Silumgar's Command — Instant {3}{U}{B} (Commander 2017, S82 gap batch c010,
// #5533):
//
//	"Choose two —
//	 • Counter target noncreature spell.
//	 • Return target permanent to its owner's hand.
//	 • Target creature gets -3/-3 until end of turn.
//	 • Destroy target planeswalker."
//
// Kayla's Command's "choose two" template (ChooseN 2..2): each chosen bullet
// has its own target group, checked again as the spell resolves (CR 608.2b),
// and the bullets run in printed order (CR 608.2c). A bullet whose target is
// gone does nothing while the other still resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7052fbd6-94df-41a9-a382-641701086804",
		Name:         "Silumgar's Command",
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Completeness: effects.CompletenessFull,
		Modes: effects.ChooseN("Choose two", 2, 2,
			effects.ModeDoing("Counter target noncreature spell.",
				effects.TargetSpell("target noncreature spell", effects.Noncreature()),
				effects.CounterTheModesTarget),
			effects.ModeWithPurpose(effects.ModeDoing("Return target permanent to its owner's hand.",
				effects.TargetPermanent("target permanent"),
				effects.BounceTheModesTarget), game.Purpose{RemovesByBounce: true}), // #7088: a bounce, which indestructible does not stop
			effects.ModeWithPurpose(effects.ModeDoing("Target creature gets -3/-3 until end of turn.",
				effects.TargetCreature("target creature"),
				func(_ *game.StackItem, ctx *effects.Context, occ int) error {
					t, ok := effects.ModeTarget(ctx, occ)
					if !ok || t.Kind != game.TargetCard {
						return nil
					}
					return effects.BoostUntilEOT{Target: t.ID, Power: -3, Toughness: -3, Label: "Silumgar's Command — -3/-3"}.Apply(ctx)
				}), effects.ForTargets(effects.HarmUntilEOT(0, -3, -3))),
			effects.ModeDoing("Destroy target planeswalker.",
				effects.TargetPermanent("target planeswalker", effects.Planeswalker()),
				effects.DestroyTheModesTarget),
		),
	})
}
