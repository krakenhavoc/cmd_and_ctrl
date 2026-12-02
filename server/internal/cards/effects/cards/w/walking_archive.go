package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Walking Archive — Artifact Creature — Golem {3}, 1/1 (Dissension, S82 gap batch
// d076, #5598):
//
//	"Defender (This creature can't attack.)
//	 This creature enters with a +1/+1 counter on it.
//	 At the beginning of each player's upkeep, that player draws a card for each
//	 +1/+1 counter on this creature.
//	 {2}{W}{U}: Put a +1/+1 counter on this creature."
//
// The entry counter is a CR 614.1c self-replacement (B10EntersWithCounters), so
// it is there as the Archive enters and a doubler sees it. The upkeep trigger is
// Rivalry's: "that player" is the player whose upkeep it begins, not the Archive's
// controller, and the cards are counted as it resolves (CR 608.2h) from the
// counters the Archive has then, or had if it has left. Zero counters draw
// nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "e2998b41-0822-4e9c-b8b1-f47c400176e9",
		Name:            "Walking Archive",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"defender"},
		Purpose:         game.Purpose{Draws: 1},
		Replacements: []game.ReplacementEffect{
			effects.B10EntersWithCounters(game.CounterPlusOne, 1, "Walking Archive: enters with a +1/+1 counter"),
		},
		Triggered: []game.TriggeredAbility{
			effects.AtEachUpkeep("Walking Archive — that player draws a card for each +1/+1 counter on it",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					player := effects.TriggeringActor(item)
					info, ok := ctx.SourcePermanent()
					if player == [16]byte{} || !ok {
						return nil
					}
					n := info.Counters[game.CounterPlusOne]
					if n <= 0 {
						return nil
					}
					return effects.DrawCards{Player: player, N: n}.Apply(ctx)
				}),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}{W}{U}: Put a +1/+1 counter on this creature.",
			Purpose: game.Purpose{Answers: game.AnswerPump, SourceCounters: 1},
			Cost:    effects.ManaCost("{2}{W}{U}"),
			Effect:  effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1}),
		}},
	})
}
