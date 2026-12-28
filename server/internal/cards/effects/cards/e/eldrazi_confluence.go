package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Eldrazi Confluence — Instant {2}{C}{C} (Modern Horizons 3 Commander,
// #5468):
//
//	"Choose three. You may choose the same mode more than once.
//	 • Target creature gets +3/-3 until end of turn.
//	 • Exile target nonland permanent, then return it to the battlefield
//	   tapped under its owner's control.
//	 • Create a 1/1 colorless Eldrazi Scion creature token with
//	   "Sacrifice this token: Add {C}.""
//
// The Confluence frame (Fiery Confluence's): three choices, repeats
// allowed, each targeted bullet with its own target group, resolved in
// the order chosen. The flicker is Eldrazi Displacer's (Flicker,
// returned tapped under the OWNER's control as a new object, CR 400.7),
// so the same permanent chosen for that bullet twice is flickered once:
// the second occurrence's target is gone (CR 608.2b). The Scion is the
// printed token, sacrifice ability included.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "01160cb5-6d83-4317-9522-74083b3a83bb",
		Name:         "Eldrazi Confluence",
		Purpose:      game.Purpose{Answers: game.AnswerSurvive | game.AnswerRemove | game.AnswerMakesBlocker},
		Completeness: effects.CompletenessFull,
		Modes: effects.ChooseNRepeating("Choose three. You may choose the same mode more than once.", 3, 3,
			effects.ModeWithPurpose(effects.ModeDoing("Target creature gets +3/-3 until end of turn.",
				effects.TargetCreature("target creature"),
				effects.BoostTheModesTarget(3, -3, "Eldrazi Confluence — +3/-3")),
				// #7086: a harm whose point is the toughness it takes;
				// three on one creature add up.
				effects.ForTargets(effects.HarmUntilEOT(0, 3, -3))),
			effects.ModeWithPurpose(effects.ModeDoing("Exile target nonland permanent, then return it to the battlefield tapped under its owner's control.",
				effects.TargetPermanent("target nonland permanent", effects.Nonland()),
				func(_ *game.StackItem, ctx *effects.Context, occ int) error {
					t, ok := effects.ModeTarget(ctx, occ)
					if !ok {
						return nil
					}
					return effects.Flicker{Target: t.ID, Tapped: true}.Apply(ctx)
				}), effects.ForTargets(effects.FlickersTappedTarget(0))), // #7086: removes only a token; #9691: tapped
			effects.ModeWithPurpose(effects.ModeDoing("Create a 1/1 colorless Eldrazi Scion creature token with \"Sacrifice this token: Add {C}.\"", nil,
				func(_ *game.StackItem, ctx *effects.Context, _ int) error {
					return effects.CreateToken{Template: effects.B28EldraziScionToken(), N: 1}.Apply(ctx)
				}), game.Purpose{Tokens: 1, CreatureTokens: 1}),
		),
	})
}
