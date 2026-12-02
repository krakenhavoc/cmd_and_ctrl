package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Evolution Vat — Artifact {3} (Dissension, S82 OLD gap d071, #5598):
//
//	"{3}, {T}: Tap target creature and put a +1/+1 counter on it. Until end of
//	 turn, that creature gains "{2}{G}{U}: Double the number of +1/+1 counters
//	 on this creature.""
//
// The tap and the counter are one resolution, then the creature gains the
// ability bundle until end of turn (Greater Stone Spirit's GrantAbilitiesFor).
// The granted row doubles the counters on its own source (Big Mother Mouser's
// DoublePlusOneCountersOnEach, one placement so a counter doubler applies).
//
// No simplification.
func init() {
	const bundle = "evolution-vat/double-counters"
	effects.Register(effects.Spec{
		OracleID:     "854e0e2c-06dc-4166-a48a-107e939ca91e",
		Name:         "Evolution Vat",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key:  bundle,
			Text: "{2}{G}{U}: Double the number of +1/+1 counters on this creature.",
			Activated: []effects.ActivatedAbility{{
				Label:   "{2}{G}{U}: Double the number of +1/+1 counters on this creature.",
				Purpose: game.Purpose{Answers: game.AnswerPump},
				Cost:    effects.ManaCost("{2}{G}{U}"),
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.DoublePlusOneCountersOnEach(g, item, func(c game.Card) bool { return c.InstanceID == item.SourceCardID })
				},
			}},
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}, {T}: Tap target creature and put a +1/+1 counter on it. Until end of turn, that creature gains \"{2}{G}{U}: Double the number of +1/+1 counters on this creature.\"",
			Purpose: game.Purpose{Answers: game.AnswerPump},
			Cost:    effects.Plus(effects.ManaCost("{3}"), effects.TapCost()),
			Targets: effects.TargetCreature("target creature"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				target, ok := effects.B16FirstLegalTargetCard(ctx)
				if !ok {
					return nil
				}
				if err := (effects.TapTarget{Target: target}).Apply(ctx); err != nil {
					return err
				}
				if err := (effects.AddCounter{Target: target, Kind: game.CounterPlusOne, N: 1}).Apply(ctx); err != nil {
					return err
				}
				return effects.GrantAbilitiesFor{Target: target, Keys: []string{bundle},
					Label: "Evolution Vat — \"{2}{G}{U}: Double the number of +1/+1 counters on this creature\" until end of turn"}.Apply(ctx)
			},
		}},
	})
}
