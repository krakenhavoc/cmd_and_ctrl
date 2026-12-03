package cardsex

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Fields of Summer — Plane — Moag (Planechase Anthology, S82 gap7, #6479):
//
//	"Whenever a player casts a spell, that player may gain 2 life.
//	 Whenever chaos ensues, you may gain 10 life."
//
// A plane (ADR 0216 §6). The gain belongs to the caster, not to the planar
// controller: the trigger is Edric's shape, the player read off the cast event's
// Actor and asked as the ability resolves (CR 603.5). The chaos ability
// (CR 311.7) is the planar controller's own "you may".
//
// No simplification.
func init() {
	const castKey = "Fields of Summer — the player who cast the spell may gain 2 life"
	effects.Register(effects.Spec{
		OracleID:     "81a0d96a-7ac8-4947-8779-2102c9b33d38",
		Name:         "Fields of Summer",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			{
				Watches: []game.EventKind{game.EventCast},
				Key:     castKey,
				AppliesTo: func(ev game.Event, _ *game.Card, _ game.Characteristic, _ *game.Game) bool {
					return ev.Kind == game.EventCast && ev.Actor != uuid.Nil
				},
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.GainLife{Player: item.Trigger.Event.Actor, Amount: 2}.Apply(effects.NewContext(g, item))
				},
				OptionalPrompt: &game.TriggerOptionalPrompt{
					Question: "Fields of Summer — gain 2 life?",
					Chooser: func(ev game.Event, _ *game.Card, _ *game.Game) uuid.UUID {
						return ev.Actor
					},
				},
			},
			effects.Optional(effects.WheneverChaosEnsues("Fields of Summer — you may gain 10 life", effects.Do(effects.GainLife{Amount: 10})),
				"Fields of Summer — gain 10 life?"),
		},
	})
}
