package cardsap

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Atomwheel Acrobats — Creature — Elf Performer {3}{G}, 3/2 (Unfinity,
// S82 gap7 batch f023):
//
//	"Whenever you roll a 1 or 2, put that many +1/+1 counters on this
//	 creature.
//	 {2}{G}: Roll a six-sided die."
//
// One trigger per die you roll (any source), on its result with the
// instruction's modifier (CR 706.2); a planar die has no number (CR 706.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0e9551ef-8aee-46ed-b21f-162c64213437",
		Name:         "Atomwheel Acrobats",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventRollDie},
			Key:     "Atomwheel Acrobats — that many +1/+1 counters on this creature",
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				if ev.Kind != game.EventRollDie || ev.PlanarFace != "" || ev.Actor == uuid.Nil || ev.Actor != source.Controller {
					return false
				}
				r := ev.RollResult()
				return r == 1 || r == 2
			},
			Effect: func(g *game.Game, item *game.StackItem) error {
				if item.Trigger == nil || effects.SourceIsNewObject(g, item) {
					return nil
				}
				if _, ok := effects.BattlefieldCardForEffect(g, item.SourceCardID); !ok {
					return nil
				}
				return effects.AddCounter{Target: item.SourceCardID, Kind: game.CounterPlusOne, N: item.Trigger.Event.RollResult()}.Apply(effects.NewContext(g, item))
			},
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}{G}: Roll a six-sided die.",
			Purpose: game.Purpose{Answers: game.AnswerPump},
			Cost:    effects.ManaCost("{2}{G}"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.RollDice{Sides: 6, N: 1}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
