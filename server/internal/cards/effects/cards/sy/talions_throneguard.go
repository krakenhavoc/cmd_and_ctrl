package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Talion's Throneguard — Creature — Faerie Wizard {2}{U}{U}, 4/2 (Alchemy:
// Wilds of Eldraine, S82 GAP7 f133, #6479):
//
//	"Flash
//	 Bargain (You may sacrifice an artifact, enchantment, or token as you
//	 cast this spell.)
//	 Flying
//	 When Talion's Throneguard enters, return up to one target spell or
//	 nonland permanent to its owner's hand. If Talion's Throneguard was
//	 bargained, that card perpetually gains 'This spell costs {2} more to
//	 cast.'"
//
// Sink into Stupor's one pick across two zones (a spell is returned, not
// countered; a permanent is bounced), up to one. If the creature was
// bargained, the card that reached the hand perpetually gains a bundle this
// card registers (S7-04): one self cost modifier that adds {2} wherever the
// card is cast from.
//
// No simplification.
func init() {
	const grant = "talions-throneguard/costs-two-more"
	effects.Register(effects.Spec{
		OracleID:        "f46f8959-6c99-4801-87a7-ec18d391e802",
		Name:            "Talion's Throneguard",
		Purpose:         game.Purpose{Answers: game.AnswerRemove | game.AnswerMakesBlocker},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash", "flying"},
		OptionalCosts:   []game.AdditionalCost{effects.G2Bargain()},
		Grants:          []effects.AbilityGrant{effects.Gap7SpellCostGrant(grant, 2, false)},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.Targeting(
				effects.CapturingBargained(effects.On(game.EventETB, effects.Self,
					"Talion's Throneguard — return up to one target spell or nonland permanent to its owner's hand; if it was bargained, that card perpetually gains \"This spell costs {2} more to cast.\"",
					effects.Gap7ReturnSpellOrPermanentThenGrant(grant, effects.Gap7SourceWasBargained))),
				effects.TargetSpellOrPermanent("up to one target spell or nonland permanent", nil, effects.Nonland()).WithCount(0, 1)), game.Purpose{RemovesByBounce: true}),
		},
	})
}
