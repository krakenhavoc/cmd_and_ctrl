package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Oona's Blackguard — Creature — Faerie Rogue {1}{B} 1/1 (Jumpstart, S82 older-set gap c007, #5510):
//
//	"Flying
//	 Each other Rogue creature you control enters with an additional +1/+1
//	 counter on it.
//	 Whenever a creature you control with a +1/+1 counter on it deals combat
//	 damage to a player, that player discards a card."
//
// The entry line is a CR 614 replacement on each other Rogue creature you control
// (Sage of Fables' shape, so Hardened Scales and Doubling Season see the counter).
// The discard is Bident of Thassa's combat-damage watch, narrowed to a source
// that has a +1/+1 counter on it as the damage is dealt (a creature that deals
// combat damage and dies in the same step still triggers it); the damaged player
// chooses the card they discard.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "b72cedc2-73b3-4e7f-8b58-8db532a69f6e",
		Name:            "Oona's Blackguard",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Replacements: []game.ReplacementEffect{
			effects.OldC007OtherRoguesEnterWithACounter("Oona's Blackguard: enters with an additional +1/+1 counter"),
		},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventDealDamage, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if !effects.CombatDamageToPlayerBy(ev, source.Controller, g) {
					return false
				}
				dealer, ok := g.LookupCardForEffect(ev.Source)
				return ok && dealer.Counters[game.CounterPlusOne] > 0
			}, "Oona's Blackguard — that player discards a card", func(g *game.Game, item *game.StackItem) error {
				if item.Trigger == nil {
					return nil
				}
				g.QueueDiscardChoiceForEffect(game.DiscardPrompt{Player: item.Trigger.Event.Target, Source: item.SourceCardID, N: 1})
				return nil
			}),
		},
	})
}
