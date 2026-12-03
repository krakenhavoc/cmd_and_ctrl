package cardssy

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tarnation — Plane — Thunder Junction (Unknown Event, S82 #6479):
//
//	"Whenever a player commits a crime, they may draw a card. (Targeting
//	 opponents, anything they control, and/or cards in their graveyards is a
//	 crime.)
//	 Whenever chaos ensues, Tarnation deals 1 damage to any target."
//
// A plane (ADR 0216 §6). The crime is the announcement event the other crime
// cards read (CR 700.13: ev.CrimeCommitted, once per spell or ability), but
// for ANY player: the one who committed it is the event's Actor, and they,
// not the planar controller, are asked, as Edric's "its controller may draw"
// asks the dealing creature's controller. The chaos half is a plain
// any-target ping with the plane as the damage source.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "08081904-4115-4afd-ac82-f00421e54038",
		Name:         "Tarnation",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 1},
		Triggered: []game.TriggeredAbility{
			effects.MayDraw(game.TriggeredAbility{
				Watches: []game.EventKind{game.EventBecomesTarget},
				AppliesTo: func(ev game.Event, _ *game.Card, _ game.Characteristic, _ *game.Game) bool {
					return ev.Kind == game.EventBecomesTarget && ev.CrimeCommitted && ev.Actor != uuid.Nil
				},
				Key: "Tarnation — the player who committed a crime may draw a card",
				Build: func(_ game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) *game.StackItem {
					return game.NewTriggeredItem(source, "Tarnation — the player who committed a crime may draw a card")
				},
				Effect: func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil {
						return nil
					}
					return effects.DrawCards{Player: item.Trigger.Event.Actor, N: 1}.Apply(effects.NewContext(g, item))
				},
				OptionalPrompt: &game.TriggerOptionalPrompt{
					Question: "Tarnation — draw a card?",
					Chooser: func(ev game.Event, _ *game.Card, _ *game.Game) uuid.UUID {
						return ev.Actor
					},
				},
			}, 1),
			effects.Targeting(effects.WheneverChaosEnsues("Tarnation — deals 1 damage to any target", effects.BnsB47DamageToAnyTarget(1)), effects.TargetAny()),
		},
	})
}
