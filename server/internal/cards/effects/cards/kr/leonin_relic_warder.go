package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Leonin Relic-Warder — Creature — Cat Cleric {W}{W}, 2/2:
//
//	"When this creature enters, you may exile target artifact or
//	 enchantment.
//	 When this creature leaves the battlefield, return the exiled card to
//	 the battlefield under its owner's control."
//
// Fiend Hunter's two linked triggers, not Banishing Light's "until" (CR
// 607.2a): the return is a trigger of its own that uses the stack, and one
// that leaves before its entry trigger resolves finds nothing to return, so
// the target is then exiled for good (the printed ruling).
//
// No simplification.
func init() {
	const label = "Leonin Relic-Warder — you may exile target artifact or enchantment"
	effects.Register(effects.Spec{
		OracleID:     "8e720216-a980-4a34-8aef-62ac3ef15a6e",
		Name:         "Leonin Relic-Warder",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			{
				Watches:        []game.EventKind{game.EventETB},
				AppliesTo:      effects.Self,
				OptionalPrompt: &game.TriggerOptionalPrompt{Question: "Leonin Relic-Warder — exile target artifact or enchantment?"},
				Targets:        effects.TargetPermanent("target artifact or enchantment", effects.Or(effects.Artifact(), effects.Enchantment())),
				Key:            label,
				Effect:         effects.ExileLinkedTargetsEffect,
			},
			effects.On(game.EventLTB, effects.Self, "Leonin Relic-Warder — return the exiled card", effects.B41ReturnCardsExiledWithToTheBattlefield(label)),
		},
	})
}
