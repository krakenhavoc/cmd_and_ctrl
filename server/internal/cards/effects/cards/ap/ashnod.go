package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ashnod — Vanguard (Vanguard series, hand +1, life -8):
//
//	"Whenever a creature deals damage to you, destroy it."
//
// A trigger of a vanguard, working from its owner's command zone (CR 902.7,
// ADR 0232): No Mercy's, for any creature's damage to its owner, combat or not,
// an opponent's creature or its own. The creature rides the trigger and is
// destroyed as it resolves if it is still on the battlefield; it is not
// targeted, so hexproof does not save it, and indestructible does. One trigger
// for each creature that dealt damage. No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "094f6b9c-a3f0-4bb4-9973-b234143f449d",
		Name:         "Ashnod",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventDealDamage},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.B13CreatureDealtDamageToYou(ev, source, g)
			},
			Key:                  "Ashnod — destroy the creature that damaged you",
			Effect:               effects.DestroyTheCreatureThatDealtTheDamage,
			SubjectIsEventSource: true,
		}},
	})
}
