package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Erebos's Intervention — Instant {X}{B} (Theros Beyond Death, #5514):
//
//	"Choose one —
//	 • Target creature gets -X/-X until end of turn. You gain X life.
//	 • Exile up to twice X target cards from graveyards."
//
// The second bullet's count is UpToTwiceXTargets
// (variable_target_counts.go): the announced X times two is the ceiling,
// fixed before targets are chosen (CR 601.2c), and zero is legal. Each
// target still legal as the spell resolves is exiled.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e078585e-7058-4746-a884-3c9a14630a1b",
		Name:         "Erebos's Intervention",
		XMatters:     true,
		Completeness: effects.CompletenessFull,
		Modes: effects.ChooseOne(
			effects.ModeWithPurpose(effects.ModeDoing("Target creature gets -X/-X until end of turn. You gain X life.",
				effects.TargetCreature("target creature"),
				func(_ *game.StackItem, ctx *effects.Context, occ int) error {
					x := ctx.X()
					for _, t := range ctx.ModeTargets(occ) {
						if t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
							continue
						}
						if err := (effects.BoostUntilEOT{Target: t.ID, Power: -x, Toughness: -x, Label: "Erebos's Intervention — -X/-X"}).Apply(ctx); err != nil {
							return err
						}
					}
					return effects.GainLife{Player: ctx.Controller(), Amount: x}.Apply(ctx)
				}), effects.ForTargets(effects.HarmUntilEOT(0, 0, 0))),
			effects.ModeWithPurpose(effects.ModeDoing("Exile up to twice X target cards from graveyards.",
				effects.UpToTwiceXTargets(effects.TargetCardInGraveyard("up to twice X target cards from graveyards")),
				func(_ *game.StackItem, ctx *effects.Context, occ int) error {
					for _, t := range ctx.ModeTargets(occ) {
						if t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
							continue
						}
						if err := (effects.ExileTarget{Target: t.ID}).Apply(ctx); err != nil {
							return err
						}
					}
					return nil
				}), game.Purpose{Answers: game.AnswerRemove}),
		),
	})
}
