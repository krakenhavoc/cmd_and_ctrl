package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Immobilizing Ink — Enchantment — Aura {1}{U} (Odyssey, S82 gap batch d015,
// #5613):
//
//	"Enchant creature
//	 Enchanted creature doesn't untap during its controller's untap step.
//	 Enchanted creature has "{1}, Discard a card: Untap this creature.""
//
// Bitter Chill's untap-step restriction on the host, and Presence of Gond's
// granted activated ability: the creature, not the Aura, is the source, so its
// controller pays and discards, and the ability is lost with the Aura. The
// untap is of the creature that has the ability, and only while it is still the
// permanent that was activated (CR 400.7).
//
// No simplification.
func init() {
	const grant = "immobilizing-ink/untap"
	const text = "{1}, Discard a card: Untap this creature."
	effects.Register(effects.Spec{
		OracleID:     "154e865f-1aab-4d72-9e84-44e5316bbf3c",
		Name:         "Immobilizing Ink",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Grants: []effects.AbilityGrant{{
			Key: grant,
			Activated: []effects.ActivatedAbility{{
				Label:   text,
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Cost:    effects.Plus(effects.ManaCost("{1}"), effects.DiscardACard()),
				Effect:  effects.UntapThisPermanentEffect,
			}},
			Text: text,
		}},
		UntapStepRestrictions: []game.UntapStepRestriction{effects.EnchantedDoesntUntap()},
		Static:                []game.StaticAbility{effects.GrantAbilitiesToAttached(grant)},
	})
}
