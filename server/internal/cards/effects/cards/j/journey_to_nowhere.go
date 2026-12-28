package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Journey to Nowhere — Enchantment {1}{W}:
//
//	"When this enchantment enters, exile target creature.
//	 When this enchantment leaves the battlefield, return the exiled
//	 card to the battlefield under its owner's control."
//
// Oblivion Ring's two linked triggers over any creature (CR 607.2a): a
// Journey that leaves before its entry trigger resolves finds nothing to
// return, and the creature is then exiled for good (the printed ruling).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2bfec482-be0d-4768-84e7-1c2c74ea1373",
		Name:         "Journey to Nowhere",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			{
				Watches:   []game.EventKind{game.EventETB},
				AppliesTo: effects.Self,
				Targets:   effects.TargetCreature("target creature"),
				Key:       journeyToNowhereExileLabel,
				Effect:    effects.ExileLinkedTargetsEffect,
			},
			effects.On(game.EventLTB, effects.Self, "Journey to Nowhere — return the exiled card", effects.B41ReturnCardsExiledWithToTheBattlefield(journeyToNowhereExileLabel)),
		},
	})
}

const journeyToNowhereExileLabel = "Journey to Nowhere — exile target creature"
