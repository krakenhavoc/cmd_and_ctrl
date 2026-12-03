package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mirror Mirror — Artifact {7} (Unglued, gap7 f047, #6479):
//
//	"This artifact enters tapped.
//	 {7}, {T}, Sacrifice this artifact: Choose target player. At the beginning
//	 of the next end step, exchange life totals with that player, exchange
//	 control of all permanents you and that player control, and exchange cards
//	 in your hands, cards in your libraries, and cards in your graveyards."
//
// The ability chooses the player as it is announced (a target, CR 115) and
// sets up a delayed trigger of its controller (ExchangeEverythingWithPlayer):
// at the next end step the two exchange life totals, then every permanent each
// controls (read once, so the sets cross cleanly), then hands, libraries and
// graveyards. The artifact is sacrificed as a cost, so it is not among the
// permanents exchanged.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f0ba392b-fd12-441c-a68b-a53dffe27f7f",
		Name:         "Mirror Mirror",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.SelfEntersTapped()},
		Activated: []effects.ActivatedAbility{{
			Label:   "{7}, {T}, Sacrifice this artifact: Choose target player. At the beginning of the next end step, exchange life totals with that player, exchange control of all permanents you and that player control, and exchange cards in your hands, cards in your libraries, and cards in your graveyards.",
			Cost:    effects.Plus(effects.ManaCost("{7}"), effects.TapCost(), effects.SacrificeThis()),
			Targets: effects.TargetPlayer("target player"),
			Effect:  effects.ScheduleExchangeEverythingAtNextEndStep("Mirror Mirror — exchange life totals, permanents, hands, libraries and graveyards with that player"),
		}},
	})
}
