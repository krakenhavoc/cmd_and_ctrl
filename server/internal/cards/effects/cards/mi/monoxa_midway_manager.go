package cardsmi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Monoxa, Midway Manager — Legendary Creature — Vampire Employee {2}{B}{R},
// 3/3 (Unfinity, S82 gap7 batch f024):
//
//	"Whenever you roll a 3 or higher, Monoxa gains first strike until end of
//	 turn. If the roll was 4 or higher, it gains menace until end of turn. If
//	 the roll was 5 or higher, it gains lifelink until end of turn.
//	 {6}: Roll a six-sided die."
//
// One trigger per die you roll, read on its result with the instruction's
// modifier (CR 706.2); a planar die has no number (CR 706.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d8e6cdab-234a-46b9-8b6c-164034cf2bc7",
		Name:         "Monoxa, Midway Manager",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventRollDie},
			Key:     "Monoxa — first strike on a 3 or higher, menace on a 4 or higher, lifelink on a 5 or higher",
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return ev.Kind == game.EventRollDie && ev.PlanarFace == "" && ev.Actor != uuid.Nil && ev.Actor == source.Controller && ev.RollResult() >= 3
			},
			Effect: func(g *game.Game, item *game.StackItem) error {
				if item.Trigger == nil || effects.SourceIsNewObject(g, item) {
					return nil
				}
				if _, ok := effects.BattlefieldCardForEffect(g, item.SourceCardID); !ok {
					return nil
				}
				kws := []string{"first strike"}
				r := item.Trigger.Event.RollResult()
				if r >= 4 {
					kws = append(kws, "menace")
				}
				if r >= 5 {
					kws = append(kws, "lifelink")
				}
				return effects.GrantKeywordUntilEOT{Target: item.SourceCardID, Keywords: kws, Label: "Monoxa — gains abilities until end of turn"}.Apply(effects.NewContext(g, item))
			},
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "{6}: Roll a six-sided die.",
			Purpose: game.Purpose{Answers: game.AnswerCombatGrant},
			Cost:    effects.ManaCost("{6}"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.RollDice{Sides: 6, N: 1}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
