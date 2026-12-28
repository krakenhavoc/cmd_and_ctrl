package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Feeding Frenzy — Instant {2}{B} (Onslaught):
//
//	"Target creature gets -X/-X until end of turn, where X is the number of
//	 Zombies on the battlefield."
//
// X is counted as the spell resolves (CR 608.2h), through the spell's own
// text for the Zombie word (CR 612.2), and the target is checked by the
// usual resolution re-check.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d14fa263-a6ae-4ab4-b391-2f1ff356fa54",
		Name:         "Feeding Frenzy",
		Completeness: effects.CompletenessFull,
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.HarmUntilEOT(0, 0, 0)), game.AnswerRemove),
		Targets:      effects.TargetCreature("target creature"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			zombie := ctx.TextSubtype("Zombie")
			n := effects.CmdrB5CountBattlefield(ctx.Game, ctx.Controller(), func(c game.Card) bool { return c.HasSubtype(zombie) })
			return effects.BoostUntilEOT{Target: id, Power: -n, Toughness: -n, Label: "Feeding Frenzy — -X/-X"}.Apply(ctx)
		},
	})
}
