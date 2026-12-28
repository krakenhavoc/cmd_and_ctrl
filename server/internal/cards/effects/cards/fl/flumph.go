package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Flumph — Creature — Jellyfish {1}{W}, 0/4 (EDHREC rank 2919):
//
//	"Defender, flying
//	 Whenever this creature is dealt damage, you and target opponent
//	 each draw a card."
//
// The group-hug wall. Defender and flying ride PrintedKeywords; the
// draw is a targeted trigger on EventDealDamage aimed at the Flumph
// (b17SourceDealtDamageToSelf — combat or not, any source), with
// "target opponent" as its target clause, so the controller picks
// the opponent when the trigger fires. Both draw at resolution, the
// controller first.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "bc328acc-8521-4581-88c3-99a7cb2c1cdb",
		Name:            "Flumph",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"defender", "flying"},
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventDealDamage},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return effects.B17SourceDealtDamageToSelf(ev, source)
			},
			Targets: effects.TargetPlayer("target opponent", effects.Opponent()),
			// You draw one, and so does the opponent you aim it at.
			Purpose: game.Purpose{Draws: 1, Targets: game.ForTargets(game.TargetPurpose{Slot: 0, Draws: 1})},
			Key:     "Flumph — you and target opponent each draw a card",
			// One trigger however many sources dealt it damage at once (its ruling).
			AtBatchEnd: effects.ThatMuchDamage(),
			// The opponent's draw waits for a prompt your draw asks (CR 608.2c, #4155).
			Effect: effects.YouAndTargetOpponentEachDraw(),
		}},
	})
}
