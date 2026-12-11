package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Compound Fracture — Instant {B} (Arena Beta, S82 gap7 f083, #6479):
//
//	"Target creature gets -1/-1 until end of turn. It gets an additional
//	 -1/-1 until end of turn for each card named Compound Fracture in your
//	 graveyard."
//
// The cards named Compound Fracture are counted in the caster's graveyard as
// the spell resolves, so it does not count itself (it is still on the stack),
// and the shrink is one modifier of -(1 + n) (CR 611.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1722d6d0-b435-4d4a-af33-21aab2199f6c",
		Name:         "Compound Fracture",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		Purpose: game.Purpose{Targets: game.ForTargets(game.TargetPurpose{
			Slot: 0, UntilEndOfTurn: game.TargetHarm, Pump: &game.Pump{Power: -1, Toughness: -1},
		}), Answers: game.AnswerRemove},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			t, ok := ctx.ClauseTarget(0)
			if !ok || t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
				return nil
			}
			n := 1
			if p := ctx.Game.PlayerByIDForEffect(ctx.Controller()); p != nil {
				for _, c := range p.Graveyard.Cards {
					if game.HasName(c, "Compound Fracture") {
						n++
					}
				}
			}
			return effects.BoostUntilEOT{Target: t.ID, Power: -n, Toughness: -n, Label: "Compound Fracture — -1/-1 for each card named Compound Fracture"}.Apply(ctx)
		},
	})
}
