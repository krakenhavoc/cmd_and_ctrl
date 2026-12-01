package cardsri

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Righteous Cause — Enchantment {3}{W}{W} (Commander 2011, S82 OLD gap batch
// c018, #5574):
//
//	"Whenever a creature attacks, you gain 1 life."
//
// One trigger per attacking creature (an attack event names each creature),
// whoever controls it and whatever it attacks, so three attackers are three
// life. A creature put onto the battlefield attacking never "attacks" (CR
// 508.3a) and gains nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "218f835b-4195-4ee8-a4ef-e5ba58fa5374",
		Name:         "Righteous Cause",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventAttack, func(ev game.Event, _ *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return ev.Kind == game.EventAttack && ev.CardID != uuid.Nil
			}, "Righteous Cause — you gain 1 life", effects.Do(effects.GainLife{Amount: 1})),
		},
	})
}
