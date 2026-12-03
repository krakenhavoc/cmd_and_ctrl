package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Alright Henge — {3}{G} Artifact (Unknown Event, S82 gap7 f071, #6479):
//
//	"{T}: Add {G}{G}.
//	 Whenever a nontoken creature enters the battlefield under your control,
//	 put a +1/+1 counter on it."
//
// A tap mana ability producing two green, and an enters trigger whose
// counter goes on the creature that entered (read at resolution).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "71a82009-e817-4cce-9b87-c8b6e15bfcab",
		Name:         "The Alright Henge",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{G}{G}",
			Label:    "Add {G}{G}",
		}},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				c, ok := effects.B26NontokenCreatureEntered(ev, g)
				return ok && c.Controller == source.Controller
			}, "The Alright Henge — put a +1/+1 counter on that creature", func(g *game.Game, item *game.StackItem) error {
				if item.Trigger == nil || item.Trigger.Event.CardID == uuid.Nil {
					return nil
				}
				return effects.AddCounter{Target: item.Trigger.Event.CardID, Kind: game.CounterPlusOne, N: 1}.Apply(effects.NewContext(g, item))
			}),
		},
	})
}
