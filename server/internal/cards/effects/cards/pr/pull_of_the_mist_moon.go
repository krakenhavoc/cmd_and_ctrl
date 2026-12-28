package cardspr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Pull of the Mist Moon — Enchantment {1}{W}{W} (Alchemy: Duskmourn, S82
// GAP7 f120, #6479):
//
//	"Kicker {1}{U}
//	 When Pull of the Mist Moon enters, exile target nonland permanent an
//	 opponent controls until Pull of the Mist Moon leaves the battlefield.
//	 When Pull of the Mist Moon enters, if it was kicked, choose a nonland
//	 permanent card in your hand. It perpetually gains "When this permanent
//	 enters, exile target nonland permanent an opponent controls until this
//	 permanent leaves the battlefield.""
//
// The kicked trigger is an intervening "if" (CR 603.4); the pick is a choice, not
// a target, and stays hidden. The gained ability is a bundle this card registers
// (S7-04, ADR 0093): the card has it from then on and it works as the permanent
// enters, as its own printed enters ability does.
//
// No simplification.
const pullOfTheMistMoonGrant = "pull-of-the-mist-moon/enters-exile"

var pullOfTheMistMoonPick = effects.Gap7ChooseInHand("choose-cards/gap7-f120-pull-of-the-mist-moon-grant",
	"Pull of the Mist Moon — choose a nonland permanent card in your hand; it perpetually gains \"When this permanent enters, exile target nonland permanent an opponent controls until this permanent leaves the battlefield\"",
	func(c game.Card) bool { return !c.IsLand() && effects.IsPermanentCard(c) },
	func(g *game.Game, id uuid.UUID) error {
		return g.PerpetuallyModifyForEffect(id, "Pull of the Mist Moon", game.GrantAbilitiesMod(pullOfTheMistMoonGrant))
	})

func pullOfTheMistMoonExile(label string) game.TriggeredAbility {
	return effects.TriggerWithPurpose(effects.Targeting(effects.WhenThisEnters(label,
		effects.ExileChosenTargetUntilThisLeaves(label)),
		effects.TargetPermanent("target nonland permanent an opponent controls", effects.Nonland(), effects.OpponentControls())), game.Purpose{ExilesUntilLeaves: true})
}

func init() {
	const label = "Pull of the Mist Moon — exile target nonland permanent an opponent controls until Pull of the Mist Moon leaves the battlefield"
	effects.Register(effects.Spec{
		OracleID:      "f640230f-0ccb-46a5-8178-d37baf77f45a",
		Name:          "Pull of the Mist Moon",
		Completeness:  effects.CompletenessFull,
		OptionalCosts: []game.AdditionalCost{effects.Kicker("{1}{U}")},
		Grants: []effects.AbilityGrant{{
			Key: pullOfTheMistMoonGrant,
			Triggered: []game.TriggeredAbility{
				pullOfTheMistMoonExile("This permanent — exile target nonland permanent an opponent controls until this permanent leaves the battlefield"),
			},
			Text: "When this permanent enters, exile target nonland permanent an opponent controls until this permanent leaves the battlefield.",
		}},
		Triggered: []game.TriggeredAbility{
			pullOfTheMistMoonExile(label),
			effects.WhenThisEntersIf(effects.AllOf(effects.ThisKickedAtLeast(1)),
				"Pull of the Mist Moon — choose a nonland permanent card in your hand; it perpetually gains an enters-exile ability",
				pullOfTheMistMoonPick),
		},
	})
}
