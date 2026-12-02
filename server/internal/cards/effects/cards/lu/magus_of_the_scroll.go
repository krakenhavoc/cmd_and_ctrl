package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Magus of the Scroll — Creature — Human Wizard {R}, 1/1 (Time Spiral, #5596):
//
//	"{3}, {T}: Choose a card name, then reveal a card at random from your
//	 hand. If that card has the chosen name, this creature deals 2 damage to
//	 any target."
//
// Cursed Scroll on a body (NameThenRevealForTwoDamage): the target is chosen
// as the ability goes on the stack (CR 601.2c), before the name is. Naming is
// free text (CR 201.2), asked as it resolves; the random card comes from the
// game's keyed random stream and is revealed to the table. An empty hand
// reveals nothing. A target that has become illegal takes none (CR 608.2b). The
// {T} makes it unusable while summoning sick (CR 302.6).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "992df446-75a1-4174-9fde-9a912d332172",
		Name:         "Magus of the Scroll",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}, {T}: Choose a card name, then reveal a card at random from your hand. If that card has the chosen name, this creature deals 2 damage to any target.",
			Purpose: effects.ForTargets(effects.DamageToTarget(0, 2)),
			Cost:    effects.Plus(effects.ManaCost("{3}"), effects.TapCost()),
			Targets: effects.TargetAny(),
			Effect:  effects.NameThenRevealForTwoDamage("Magus of the Scroll"),
		}},
	})
}
