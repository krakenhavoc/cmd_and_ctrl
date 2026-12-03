package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Expedition Supplier — Creature — Human Warrior {2}{W}, 2/2 (Alchemy):
//
//	"Whenever one or more Humans and/or Warriors you control enter, conjure a
//	 card named Utility Knife onto the battlefield. This ability triggers only
//	 once each turn."
//
// One batch of entries (CR 603.2c) is one trigger, and the ability spends the
// turn's one use as it goes on the stack (a countered one still used it). The
// Supplier is itself a Human Warrior, so its own entry triggers it. Utility
// Knife is a real conjured card (ADR 0099 amendment 2026-11-24).
//
// No simplification.
func init() {
	const label = "Expedition Supplier — conjure a card named Utility Knife onto the battlefield"
	effects.Register(effects.Spec{
		OracleID:     "68e97db4-42ff-4972-9286-0ecc28d9e9de",
		Name:         "Expedition Supplier",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.TriggersOnlyOnceEachTurn(effects.OncePerBatch(effects.On(game.EventETB,
				func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
					c, ok := effects.EnteredUnderYourControl(ev, source, g, false)
					return ok && (c.HasSubtypeWord("Human") || c.HasSubtypeWord("Warrior"))
				}, label,
				effects.Do(effects.CheckConjure("Expedition Supplier",
					effects.Conjure{Names: []string{"Utility Knife"}, Zone: game.ZoneBattlefield}))))),
		},
	})
}
