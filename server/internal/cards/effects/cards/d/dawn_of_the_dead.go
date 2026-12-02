package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dawn of the Dead — Enchantment {2}{B}{B}{B} (Torment, S82 gap d002, #5612):
//
//	"At the beginning of your upkeep, you lose 1 life.
//	 At the beginning of your upkeep, you may return target creature card from your
//	 graveyard to the battlefield. That creature gains haste until end of turn.
//	 Exile it at the beginning of the next end step."
//
// Two upkeep triggers, one each. The second targets as it is put on the stack
// and asks "you may" as it resolves; the creature is Whip of Erebos' return with
// haste until end of turn and a delayed exile.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "309e61f5-1fc7-4481-8d3a-9b35d335c99f",
		Name:         "Dawn of the Dead",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Dawn of the Dead — you lose 1 life", effects.Do(effects.YouLoseLife(1))),
			effects.Optional(effects.Targeting(
				effects.AtYourUpkeep("Dawn of the Dead — you may return target creature card from your graveyard to the battlefield; it gains haste until end of turn; exile it at the beginning of the next end step",
					effects.S82OldD002DawnOfTheDeadReanimate),
				effects.TargetCardInGraveyard("target creature card from your graveyard", effects.Creature(), effects.YouOwn())),
				"Dawn of the Dead — return the creature card to the battlefield?"),
		},
	})
}
