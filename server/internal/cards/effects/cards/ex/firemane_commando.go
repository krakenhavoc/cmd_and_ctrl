package cardsex

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

const (
	b17FiremaneYouLabel   = "Firemane Commando — you attacked with two or more creatures: draw a card"
	b17FiremaneOtherLabel = "Firemane Commando — another player attacked with two or more creatures: they draw if none attacked you"
)

// Firemane Commando — Creature — Angel Soldier {3}{W}, 4/3 (EDHREC
// rank 1852):
//
//	"Flying
//	 Whenever you attack with two or more creatures, draw a card.
//	 Whenever another player attacks with two or more creatures, they
//	 draw a card if none of those creatures attacked you."
//
// The political Angel: you draw for going wide, and everyone else
// draws for going wide somewhere other than at you. Both triggers
// fire once per attack declaration with two or more creatures
// (WheneverAPlayerAttacksWithAtLeast, Aurelia's shape), in every
// combat of the turn. The second ability's "if none of those creatures attacked
// you" is not an intervening if — it is checked
// as the trigger resolves, against the attack as it was declared. A
// creature that attacked your planeswalker or a battle you protect
// didn't attack you, so they still draw (the card's rulings).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "ac675899-25bb-4f06-9c8c-bf188024495f",
		Name:            "Firemane Commando",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouAttackWithAtLeast(2, b17FiremaneYouLabel, effects.Do(effects.DrawCards{N: 1})),
			effects.WheneverAPlayerAttacksWithAtLeast(2, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return ev.Kind == game.EventAttack && ev.Actor != uuid.Nil && ev.Actor != source.Controller
			}, b17FiremaneOtherLabel, func(g *game.Game, item *game.StackItem) error {
				attacker := item.Trigger.Event.Actor
				if !effects.B17AttackersAllAvoid(g, attacker, item.Controller) {
					return nil
				}
				return effects.DrawCards{Player: attacker, N: 1}.Apply(effects.NewContext(g, item))
			}),
		},
	})
}
