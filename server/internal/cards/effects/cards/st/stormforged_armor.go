package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Stormforged Armor — Legendary Artifact — Equipment {1}{R}{R} (Alchemy):
//
//	"Equipped creature has 'Whenever this creature attacks, conjure a card
//	 named Ball Lightning onto the battlefield tapped and attacking.'
//	 Equip—Pay 3 life"
//
// The grant is a triggered ability the equipped creature has (CR 613.1f), so
// the creature's controller conjures. The Ball Lightning enters tapped and
// attacking the player or planeswalker its controller chooses (CR 508.4),
// never declared as an attacker. Equip—Pay 3 life is Dark Knight's
// Greatsword's cost. Ball Lightning is a real conjured card (ADR 0099
// amendment 2026-11-24).
//
// No simplification.
func init() {
	const grant = "stormforged-armor/conjure-ball-lightning"
	const text = "Whenever this creature attacks, conjure a card named Ball Lightning onto the battlefield tapped and attacking."
	conjure := effects.CheckConjureTappedAndAttacking("Stormforged Armor", effects.ConjureTappedAndAttacking{Name: "Ball Lightning"})
	effects.Register(effects.Spec{
		OracleID:     "d026f5f1-8b75-4818-a30a-0ecccdc3f55a",
		Name:         "Stormforged Armor",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: grant,
			Triggered: []game.TriggeredAbility{
				effects.WheneverThisAttacks("Stormforged Armor — conjure a card named Ball Lightning onto the battlefield tapped and attacking",
					func(g *game.Game, item *game.StackItem) error { return conjure.Apply(effects.NewContext(g, item)) }),
			},
			Text: text,
		}},
		Static:    []game.StaticAbility{effects.GrantAbilitiesToAttached(grant)},
		Activated: []effects.ActivatedAbility{effects.EquipPayingAbility("Equip—Pay 3 life", effects.PayLife(3))},
	})
}
