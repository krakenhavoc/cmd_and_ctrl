package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Killian, Spotlight Chaser — Legendary Creature — Human Bard {B}{R}, 2/2
// (Alchemy: Forgotten Realms, S82 GAP7 batch f108, #6479):
//
//	"Whenever a source you control deals noncombat damage to an opponent,
//	 seek a card with mana value equal to the damage dealt. Discard that
//	 card at the beginning of the next end step."
//
// Each damage event is one trigger, with the amount that opponent was dealt.
// The seek (seek.go, seam S7-03) picks one card of exactly that mana value
// (a land, for 0), and a delayed trigger discards it at the next end step if
// it is still in the hand (SeekDiscardLater).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "42ad6fc9-09ff-4bf6-87d2-e3dc83eb4425",
		Name:         "Killian, Spotlight Chaser",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventDealDamage, effects.ASourceYouControlDealtNoncombatDamageToAnOpponent,
				"Killian, Spotlight Chaser — seek a card with mana value equal to the damage dealt; discard that card at the beginning of the next end step",
				func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil {
						return nil
					}
					n := item.Trigger.Event.Amount
					return effects.SeekDiscardLater{Matches: []func(c game.Card) bool{
						func(c game.Card) bool { return c.ManaValue() == n },
					}}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
