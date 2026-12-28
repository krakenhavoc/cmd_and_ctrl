package cardsp

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Pack Attack — Instant {2}{R} (Commander Legends: Battle for Baldur's Gate,
// S82 GAP #5948):
//
//	"Attacking creatures get +X/+0 until end of turn, where X is the number of
//	 players being attacked.
//	 Draw a card."
//
// X is the number of distinct players being attacked (a creature attacking a
// planeswalker or a battle attacks no player, CR 508.6), counted once as the
// spell resolves; the pump is fixed for the creatures that are attacking then
// (CR 611.2c). With no attackers X is 0 and the spell is a cantrip.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "84b385cd-9dfd-4513-af3c-20fc1cc8fea0",
		Name:         "Pack Attack",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 1, Answers: game.AnswerPump},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if x := len(effects.PlayersBeingAttacked(ctx.Game, uuid.Nil)); x > 0 {
				if err := (effects.BoostUntilEOT{Match: effects.AttackingCreature(), Power: x, Label: "Pack Attack — attacking creatures get +X/+0"}).Apply(ctx); err != nil {
					return err
				}
			}
			return effects.DrawCards{Player: item.Controller, N: 1}.Apply(ctx)
		},
	})
}
