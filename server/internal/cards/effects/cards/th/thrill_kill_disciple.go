package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Thrill-Kill Disciple — Creature — Human Mercenary {2}{R}, 3/2 (Fallout,
// S82 GAP batch 64, #6084):
//
//	"Squad—{1}, Discard a card. (As an additional cost to cast this spell,
//	 you may pay its squad cost any number of times. When this creature
//	 enters, create that many tokens that are copies of it.)
//	 When this creature dies, create a Junk token."
//
// Squad with a non-mana cost (SquadDiscard): each payment charges {1} and
// discards a card of the caster's choice, named on discard_ids and
// discarded with the spell on the stack, and the squad trigger makes one
// token copy per payment. Each copy has the dies trigger, so each makes
// its own Junk when it dies.
//
// The announcement is capped at 20 payments (SquadMana's reason); squad is
// unbounded in paper.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:      "7273118b-08af-41cd-a316-6bf61dc45b6c",
		Name:          "Thrill-Kill Disciple",
		Completeness:  effects.CompletenessFull,
		OptionalCosts: []game.AdditionalCost{effects.SquadDiscard("{1}", 1, 20)},
		Triggered: []game.TriggeredAbility{
			effects.Squad("Thrill-Kill Disciple"),
			// #8834: the Junk it leaves is declared.
			effects.TriggerWithPurpose(effects.WhenThisDies("Thrill-Kill Disciple — create a Junk token", effects.Do(effects.CreateToken{Template: effects.JunkToken(), N: 1})),
				game.Purpose{Fires: game.FiresSelfDies, Tokens: 1}),
		},
	})
}
