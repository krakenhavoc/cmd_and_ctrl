package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Oblivion Ring — Enchantment {2}{W}:
//
//	"When this enchantment enters, exile another target nonland
//	 permanent.
//	 When this enchantment leaves the battlefield, return the exiled
//	 card to the battlefield under its owner's control."
//
// Fiend Hunter's two linked triggers, not Banishing Light's "until" (CR
// 607.2a): the return is a trigger of its own that uses the stack, and one
// that leaves before its entry trigger resolves finds nothing to return, so
// the target is then exiled for good (the printed ruling).
//
// "Another" excludes the enchantment itself, by instance. The target
// is chosen when the trigger goes on the stack, so a removal in
// response leaves the target where it was.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bd9b9772-f5f9-4c6b-913e-7193bea5d0a7",
		Name:         "Oblivion Ring",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			{
				Watches:   []game.EventKind{game.EventETB},
				AppliesTo: effects.Self,
				Targets:   effects.Another(effects.TargetPermanent("another target nonland permanent", effects.Nonland())),
				Key:       oblivionRingExileLabel,
				// #6771: the trigger removes its pick by exile, so a bot
				// holding removal reads it as already taken while this
				// is on the stack.
				Purpose: game.Purpose{Answers: game.AnswerRemove, RemovesByExile: true},
				Effect:  effects.ExileLinkedTargetsEffect,
			},
			effects.On(game.EventLTB, effects.Self, "Oblivion Ring — return the exiled card", effects.B41ReturnCardsExiledWithToTheBattlefield(oblivionRingExileLabel)),
		},
	})
}

const oblivionRingExileLabel = "Oblivion Ring — exile another target nonland permanent"
