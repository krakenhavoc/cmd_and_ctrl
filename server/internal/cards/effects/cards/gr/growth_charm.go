package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Growth Charm — Instant {1}{G}{G} (Mystery Booster 2 playtest, S82 gap7 f039,
// #6479):
//
//	"Choose one —
//	 • Rampant Growth
//	 • Giant Growth
//	 • Regrowth"
//
// Each bullet is the whole text of the named card, so each mode is that card's
// body: Rampant Growth's basic-land search onto the battlefield tapped, Giant
// Growth's +3/+3 on a target creature until end of turn, Regrowth's return of a
// target card from your graveyard to your hand. The targets are checked as the
// spell is cast and again as it resolves (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8899224a-b9da-45a9-945a-a066912caa6b",
		Name:         "Growth Charm",
		Completeness: effects.CompletenessFull,
		Modes: effects.ChooseOne(
			effects.ModeWithPurpose(effects.ModeDoing("Rampant Growth — search your library for a basic land card, put that card onto the battlefield tapped, then shuffle.", nil,
				func(item *game.StackItem, ctx *effects.Context, _ int) error {
					return effects.RampantGrowthSearch()(item, ctx)
				}), game.Purpose{Lands: 1}),
			effects.ModeWithPurpose(effects.ModeDoing("Giant Growth — target creature gets +3/+3 until end of turn.",
				effects.TargetCreature("target creature"),
				func(_ *game.StackItem, ctx *effects.Context, occ int) error {
					t, ok := effects.ModeTarget(ctx, occ)
					if !ok || t.Kind != game.TargetCard {
						return nil
					}
					return effects.BoostUntilEOT{Target: t.ID, Power: 3, Toughness: 3, Label: "Growth Charm — +3/+3"}.Apply(ctx)
				}), effects.WithAnswers(effects.ForTargets(effects.BenefitUntilEOT(0, 3, 3)), game.AnswerPump)),
			effects.ModeDoing("Regrowth — return target card from your graveyard to your hand.",
				effects.TargetCardInGraveyard("target card in your graveyard", effects.YouOwn()),
				effects.NeoB08ReturnTheModesTargetToHand),
		),
	})
}
