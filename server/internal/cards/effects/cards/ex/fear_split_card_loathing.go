package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Fear (split card) // Loathing — split card, oracle
// 9e02cefb-43f2-4c2a-8a26-c56b6cc99ea3 (Unknown Event, S82 gap7 batch f057,
// #6479):
//
//	Fear     — Sorcery {B}: "Target creature gains fear until end of turn. Draw a
//	           card."
//	Loathing — Sorcery {1}{B}: "Each player loses 2 life. Draw a card."
//	           Fuse (You may cast one or both halves of this card from your hand.)
//
// Both halves are ADR 0034 faces (Fear under the bare oracle ID, Loathing under
// "#1"); the fused cast is the engine's (CR 702.102), Fear resolving first.
//
// No simplification.
func init() {
	fear := effects.ForTargets(effects.BenefitUntilEOT(0, 0, 0, "fear"))
	fear.Draws = 1
	effects.Register(effects.Spec{
		OracleID:     "9e02cefb-43f2-4c2a-8a26-c56b6cc99ea3",
		Name:         "Fear (split card)",
		Completeness: effects.CompletenessFull,
		Purpose:      fear,
		Targets:      effects.TargetCreature("target creature"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			if id, ok := effects.B16FirstLegalTargetCard(ctx); ok {
				if err := (effects.GrantKeywordUntilEOT{Target: id, Keywords: []string{"fear"}, Label: "Fear — fear"}).Apply(ctx); err != nil {
					return err
				}
			}
			return effects.DrawCards{Player: ctx.Controller(), N: 1}.Apply(ctx)
		},
	})
	effects.Register(effects.Spec{
		OracleID:     "9e02cefb-43f2-4c2a-8a26-c56b6cc99ea3#1",
		Name:         "Loathing",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 1},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			for _, id := range effects.TablePlayers(ctx) {
				if err := ctx.Game.ChangePlayerLifeForEffect(ctx.Source(), id, -2); err != nil {
					return err
				}
			}
			return effects.DrawCards{Player: ctx.Controller(), N: 1}.Apply(ctx)
		},
	})
}
