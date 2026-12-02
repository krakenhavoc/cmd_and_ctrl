package cardsap

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// As Luck Would Have It — Enchantment {G} (The List, S82 gap7
// batch f021):
//
//	"Hexproof
//	 Whenever you roll a die, put a number of luck counters on this
//	 enchantment equal to the result. Then if there are 100 or more luck
//	 counters on this enchantment, you win the game. (Count both rolls if
//	 you reroll a die.)"
//
// One trigger per die (each EventRollDie of its controller), not per
// instruction: two dice put two batches of counters. The result is the
// natural result plus the instruction's modifier (CR 706.2); a planar die
// has no number (CR 706.7) and adds none. Rolls that were ignored never
// happened (CR 706.6) and are not announced.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "9ccdb6ca-4d7d-4312-9e4d-5e8644884cbe",
		Name:            "As Luck Would Have It",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"hexproof"},
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventRollDie},
			Key:     "As Luck Would Have It — luck counters equal to the result; win at 100",
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return ev.Kind == game.EventRollDie && ev.Actor != uuid.Nil && ev.Actor == source.Controller
			},
			Effect: func(g *game.Game, item *game.StackItem) error {
				if item.Trigger == nil || effects.SourceIsNewObject(g, item) {
					return nil
				}
				n := item.Trigger.Event.RollResult()
				if _, ok := effects.BattlefieldCardForEffect(g, item.SourceCardID); !ok {
					return nil
				}
				if n > 0 {
					if err := g.AddCounterForEffect(item.SourceCardID, "luck", n); err != nil {
						return err
					}
				}
				c, ok := effects.BattlefieldCardForEffect(g, item.SourceCardID)
				if !ok || c.Counters["luck"] < 100 {
					return nil
				}
				return effects.WinTheGame{Player: item.Controller}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
