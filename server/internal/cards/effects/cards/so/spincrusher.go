package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Spincrusher — Artifact Creature — Construct {2}, 0/2 (Darksteel, S82 OLD gap
// batch d067, #5605):
//
//	"Whenever this creature blocks, put a +1/+1 counter on it.
//	 Remove a +1/+1 counter from this creature: This creature can't be blocked this
//	 turn."
//
// One counter per declaration however many attackers it blocks (CR 509.3a, Wall of
// Junk's SelfBlocksOnce), and Blockade Runner's can't-be-blocked grant paid with
// RemoveCountersFromThis: the counter is gone as the ability is activated.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1932a19a-0c2b-4d16-a2ba-34ed136d8e70",
		Name:         "Spincrusher",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBlock, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return effects.SelfBlocksOnce(ev, source)
			}, "Spincrusher — put a +1/+1 counter on it", effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1})),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "Remove a +1/+1 counter from this creature: This creature can't be blocked this turn.",
			Purpose: game.Purpose{Answers: game.AnswerCombatGrant},
			Cost:    effects.RemoveCountersFromThis(game.CounterPlusOne, 1),
			Effect: func(g *game.Game, item *game.StackItem) error {
				if !effects.SourceIsStillThisPermanent(g, item) {
					return nil
				}
				return effects.RestrictUntilEOT{Target: item.SourceCardID, Restrictions: game.CantBeBlocked,
					Label: "Spincrusher — can't be blocked this turn"}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
