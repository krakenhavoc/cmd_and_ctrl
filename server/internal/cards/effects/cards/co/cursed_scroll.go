package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cursed Scroll — Artifact {1} (Tempest, S82 OLD batch 757, #5628):
//
//	"{3}, {T}: Choose a card name, then reveal a card at random from your
//	 hand. If that card has the chosen name, this artifact deals 2 damage
//	 to any target."
//
// The target is chosen as the ability goes on the stack (CR 601.2c), before
// the name is. Naming is free text (CR 201.2), asked as it resolves; the
// random card comes from the game's keyed random stream and is revealed to
// the table (Planeswalker's Mischief's reveal). An empty hand reveals
// nothing and deals no damage. A target that has become illegal takes none
// (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "514752ea-d453-41d4-97cf-b1dcdb4b4a08",
		Name:         "Cursed Scroll",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}, {T}: Choose a card name, then reveal a card at random from your hand. If that card has the chosen name, this artifact deals 2 damage to any target.",
			Purpose: effects.ForTargets(effects.DamageToTarget(0, 2)),
			Cost:    effects.Plus(effects.ManaCost("{3}"), effects.TapCost()),
			Targets: effects.TargetAny(),
			Effect:  effects.NameThenRevealForTwoDamage("Cursed Scroll"),
		}},
	})
}
