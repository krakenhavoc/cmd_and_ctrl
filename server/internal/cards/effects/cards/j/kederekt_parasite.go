package cardsj

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Kederekt Parasite — Creature — Horror {B}, 1/1 (EDHREC rank 1998):
//
//	"Whenever an opponent draws a card, if you control a red
//	 permanent, you may have this creature deal 1 damage to that
//	 player."
//
// The Nekusar deck's one-drop. An intervening-if trigger (CR
// 603.4): "if you control a red permanent" is checked when the
// opponent draws — no red permanent, no trigger, no prompt — and
// checked again as the trigger resolves, so a red permanent that
// left in response makes the ability do nothing. Once per card
// drawn, as printed: a wheel is one prompt per card. "That player"
// is the draw event's Actor, read at resolution off the item's
// carried trigger context (item.Trigger.Event.Actor, #1223); the
// damage comes from the Parasite, so it is Parasite damage whether or
// not it is still on the battlefield.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fc7b46af-6c07-455a-99c7-f1bccaa2a5f4",
		Name:         "Kederekt Parasite",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventDrawCard},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.Actor == uuid.Nil || ev.Actor == source.Controller {
					return false
				}
				return effects.B18ControlsPermanentOfColor(g, source.Controller, source.TextColor("R"))
			},
			OptionalPrompt: &game.TriggerOptionalPrompt{Question: "Kederekt Parasite — deal 1 damage to the player who drew?"},
			Key:            "Kederekt Parasite — 1 damage to the player who drew",
			// The intervening "if" is checked again as it resolves,
			// before the "you may" is asked (CR 603.4, #3907).
			Effect: effects.Do(effects.If{
				Cond: effects.CondBoard{Name: "you control a red permanent", Test: func(ctx *effects.Context) bool {
					return effects.B18ControlsPermanentOfColor(ctx.Game, ctx.Controller(), ctx.TextColor("R"))
				}},
				Then: []effects.Applier{effects.DamageThePlayerWhoDrew{N: 1}},
			}),
		}},
	})
}
