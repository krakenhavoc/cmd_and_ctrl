package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Questing Cosplayer — Creature — Human Bard {1}{G}, 1/1 (Mystery Booster
// 2 playtest card, S82 #5465):
//
//	When Questing Cosplayer enters the battlefield, create a Questing Role
//	token and attach it to target creature. (If you control another Role
//	on it, put that one into the graveyard. Enchanted creature has all the
//	abilities of Questing Beast.)
//
// The Questing Role (RoleQuesting) grants the enchanted creature Questing
// Beast's keywords and the bundle of its other abilities
// (QuestingBeastAbilities): the block restriction and the "damage can't be
// prevented" static travel in the bundle (AbilityGrant.BlockRules,
// AbilityGrant.DamageCantBePrevented), so "Questing Beast" is the enchanted
// creature and "you" is its controller, and all of it ends when the Role
// leaves or the creature loses its abilities.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1cf823e6-ef87-4aea-9166-70ed5d351f28",
		Name:         "Questing Cosplayer",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisEnters("Questing Cosplayer — create a Questing Role token attached to target creature",
					effects.CreateRoleOnFirstTarget(effects.RoleQuesting)),
				effects.TargetCreature("target creature")),
		},
	})
}
