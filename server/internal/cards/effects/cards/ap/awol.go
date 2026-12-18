package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// AWOL — Instant {2}{W} (Unfinity, S82 GAP7 f177, #6479):
//
//	"Exile target attacking creature. Then remove it from the game. Then put
//	 it into the absolutely-removed-from-the-freaking-game-forever zone."
//
// "Remove it from the game" is exile, so the first two sentences are one
// exile; the third takes the card out of the game for good
// (game/removed_forever.go). The last step runs as the exile's tail, so a
// commander's CR 903.9 choice is made first and only a card that reached
// exile is removed. If the target is illegal on resolution nothing happens.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3bf1ddcd-efde-4888-92f6-718be495b799",
		Name:         "AWOL",
		Purpose:      game.Purpose{Answers: game.AnswerRemove, RemovesByExile: true},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target attacking creature", effects.AttackingCreature()),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			t, ok := ctx.ClauseTarget(0)
			if !ok || t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
				return nil
			}
			return ctx.Game.ExileCardKeyedForEffect(t.ID, game.KeyedTail{Ref: awolRemoveForever, Player: ctx.Controller(), Source: ctx.Source()})
		},
	})
}

// awolRemoveForever is the last step: every card that reached exile leaves
// the game for good. An on-disk key: never renamed, never reused.
var awolRemoveForever = game.RegisterTail("tail/awol-remove-forever", func(g *game.Game, o game.TailOutcome) error {
	for _, id := range o.IDs {
		g.RemoveFromGameForeverForEffect(id)
	}
	return nil
})
