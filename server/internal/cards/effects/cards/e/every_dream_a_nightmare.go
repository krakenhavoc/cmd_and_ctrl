package cardse

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Every Dream a Nightmare — Scheme (Archenemy: Nicol Bolas, GAP7 batch f223,
// seam S7-19, #6479):
//
//	"When you set this scheme in motion, each opponent discards a card. You draw
//	 a card for each land card discarded this way."
//
// Creeping Dread's keyed discard run: each opponent picks their own card, and
// once every discard has finished the archenemy draws for each land card that
// really reached a graveyard this way (a card keeps what it is as it is
// discarded).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "05f34af0-cb22-45dc-9228-145c5427d6c6",
		Name:         "Every Dream a Nightmare",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion("Every Dream a Nightmare — each opponent discards a card; you draw a card for each land card discarded this way",
				func(g *game.Game, item *game.StackItem) error {
					return g.EachPlayerDiscardsThenKeyedForEffect(item.Controller,
						game.DiscardPrompt{Source: item.SourceCardID, N: 1, Question: "Every Dream a Nightmare — discard a card"},
						everyDreamANightmareDraw, []uuid.UUID{item.Controller})
				}),
		},
	})
}

// everyDreamANightmareDraw is the draw once every opponent has discarded. An
// on-disk key: never renamed, never reused.
var everyDreamANightmareDraw = effects.RunThen("prompt-run/every-dream-a-nightmare-draw", func(ctx *effects.Context, r game.RunDone) error {
	if len(r.Carry) == 0 {
		return nil
	}
	lands := 0
	for _, id := range r.Discards().Cards() {
		if c, ok := ctx.Game.LookupCardForEffect(id); ok && c.IsLand() {
			lands++
		}
	}
	return effects.DrawCards{Player: r.Carry[0], N: lands}.Apply(ctx)
})
