package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Decaying Soil — Enchantment {1}{B}{B} (Odyssey, S82 gap batch d012, #5613):
//
//	"At the beginning of your upkeep, exile a card from your graveyard.
//	 Threshold — As long as there are seven or more cards in your graveyard, this
//	 enchantment has \"Whenever a nontoken creature is put into your graveyard from
//	 the battlefield, you may pay {1}. If you do, return that card to your hand.\""
//
// The upkeep exile is chosen by the controller. The granted trigger is a layer 6
// grant on the enchantment itself while its controller is at threshold; it fires
// for a nontoken creature card its controller owns that went from the
// battlefield to the graveyard, and the card returns only if it is still there.
//
// No simplification.
func init() {
	const key = "decaying-soil/threshold-return"
	const text = "Whenever a nontoken creature is put into your graveyard from the battlefield, you may pay {1}. If you do, return that card to your hand."
	effects.Register(effects.Spec{
		OracleID:     "3a58d68c-7683-4543-a929-8ef12641a564",
		Name:         "Decaying Soil",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Decaying Soil — exile a card from your graveyard", effects.OldD012ExileFromYourGraveyard(1)),
		},
		Grants: []effects.AbilityGrant{{
			Key: key,
			Triggered: []game.TriggeredAbility{
				effects.WatchingCreaturesLeave(effects.On(game.EventLTB, effects.OldD012YourNontokenCreatureDied, "Decaying Soil — you may pay {1}; return that card to your hand", effects.OldD012DecayingSoilReturn)),
			},
			Text: text,
		}},
		Static: []game.StaticAbility{effects.OldD012ThresholdSelfGrant(key, text, "enchantment")},
	})
}
