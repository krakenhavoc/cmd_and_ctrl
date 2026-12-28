package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Descent into Avernus — Enchantment {2}{R} (EDHREC top 1,000, #3654):
//
//	"At the beginning of your upkeep, put two descent counters on this
//	 enchantment. Then each player creates X Treasure tokens and this
//	 enchantment deals X damage to each player, where X is the number of
//	 descent counters on this enchantment."
//
// X is read after the two counters have landed (the "then"), from the
// enchantment's own counters at that point, so a doubler that changed
// how many were placed is counted. Every player makes their Treasures
// first, then every player takes the damage, the enchantment being the
// source of it. An enchantment that left before the trigger resolved
// does nothing.
//
// No simplification.
func init() {
	const label = "Descent into Avernus — put two descent counters, then each player creates X Treasures and takes X damage"
	effects.Register(effects.Spec{
		OracleID:     "1313da2f-92bb-4862-9153-373972cc1520",
		Name:         "Descent into Avernus",
		Completeness: effects.CompletenessFull,
		// #6793: the damage its upkeep deals every player, its controller
		// among them, declared for a bot's price.
		Purpose: game.Purpose{UpkeepDamageEachPlayerGrows: 2},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventStepBegan, effects.StepBegan(game.StepUpkeep, true), label, effects.Do(
				// The Treasures wait for a prompt the counters ask (CR 608.2c, #4155).
				effects.CounterOnThis{Kind: "descent", N: 2},
				effects.EachPlayerTokensAndDamagePerCounter{Kind: "descent", Template: effects.TreasureToken()},
			)),
		},
	})
}
