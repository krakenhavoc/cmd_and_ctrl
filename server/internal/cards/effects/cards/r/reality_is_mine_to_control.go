package cardsr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Reality Is Mine to Control — Ongoing Scheme (Duskmourn Commander, GAP7
// batch f217, seam S7-19, #6479):
//
//	"(An ongoing scheme remains face up until it's abandoned.)
//	 Whenever you cast a spell, you may abandon this scheme. If you do, copy
//	 that spell, and you may choose new targets for the copy. (A copy of a
//	 permanent spell becomes a token.)"
//
// The cast trigger asks "may abandon"; on a yes the scheme is abandoned
// (CR 701.33) and only if that succeeded is the spell copied, from last-known
// information should it have left the stack (CR 707.10, 608.2h), the new
// targets chosen by the archenemy.
//
// No simplification.
func init() {
	const name = "Reality Is Mine to Control"
	effects.Register(effects.Spec{
		OracleID:     "88255a71-35a0-43d4-93a2-51d4530a0f2b",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return ev.Kind == game.EventCast && ev.Actor == source.Controller
			}, name+" — you may abandon this scheme; if you do, copy that spell",
				func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil {
						return nil
					}
					return effects.MayChoice{
						Question: name + " — abandon this scheme to copy that spell?",
						Then:     realityIsMineToControlAbandon,
						Carry:    []uuid.UUID{item.Trigger.Event.CardID},
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

// realityIsMineToControlAbandon is the "yes": abandon the scheme, and if that
// happened copy the spell. Keyed (#4291).
var realityIsMineToControlAbandon = effects.MayYes("confirm/reality-is-mine-to-control-abandon", func(ctx *effects.Context, r game.ConfirmAnswer) error {
	spell := effects.CarryAt(r, 0)
	if !ctx.Game.AbandonSchemeForEffect(ctx.Source()) || spell == uuid.Nil {
		return nil
	}
	return effects.CopySpell{
		StackID:          spell,
		Controller:       ctx.Controller(),
		FromLastKnown:    true,
		ChooseNewTargets: true,
	}.Apply(ctx)
})
