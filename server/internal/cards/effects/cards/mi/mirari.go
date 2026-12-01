package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mirari — Legendary Artifact {5} (Commander 2013, S82 gap batch c016, #5560):
//
//	"Whenever you cast an instant or sorcery spell, you may pay {3}. If you do,
//	 copy that spell. You may choose new targets for the copy."
//
// Riku of Two Reflections's copy trigger for {3}: asked as the trigger resolves,
// so mana can be floated in response; the copy is made from last-known
// information once the spell has resolved (CR 707.10, CR 608.2h) and its
// controller may choose new targets.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8f6a2fce-719e-4745-80d3-aabce5c9bafa",
		Name:         "Mirari",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.InstantOrSorceryCastByYou(ev, source, g)
			}, "Mirari — you may pay {3} to copy that spell",
				effects.S82OldB455MayPayToCopyThatSpell("{3}", "Mirari — pay {3} to copy that spell?")),
		},
	})
}
