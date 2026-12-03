package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Aetherflux Car — Artifact — Vehicle {2}, 3/2 (Unknown Event, S82 gap batch
// f050, #6479):
//
//	"Flying
//	 Whenever you cast a spell, put charge counters equal to four times that
//	 spell's mana value on this Vehicle.
//	 Remove 121 charge counters from this Vehicle: Take an extra turn after
//	 this one.
//	 Crew 1"
//
// The counters are four times the spell's mana value as it was cast, X
// counted (CR 202.3e, last-known information if the spell is gone). The
// second ability's cost is the counters themselves, 121 of them from this
// Vehicle, so it is refused with fewer (Baton of Courage's cost with a bigger
// number), and its effect is Avatar Kuruk's extra turn (CR 500.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "58e7e904-a925-48fb-998a-17c647a2c448",
		Name:            "Aetherflux Car",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCast(nil, "Aetherflux Car — put charge counters on this Vehicle equal to four times that spell's mana value",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					mv, ok := g.LastKnownSpellManaValueForEffect(ctx.Trigger().Event.CardID)
					if !ok || mv <= 0 {
						return nil
					}
					return effects.CounterOnThis{Kind: game.CounterCharge, N: 4 * mv}.Apply(ctx)
				}),
		},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "Remove 121 charge counters from this Vehicle: Take an extra turn after this one.",
				Purpose: game.Purpose{Answers: game.AnswerValue, ExtraTurns: 1},
				Cost:    effects.RemoveCountersFromThis(game.CounterCharge, 121),
				Effect:  effects.YouTakeAnExtraTurnEffect,
			},
			{
				Label:   "Crew 1",
				Cost:    effects.CrewCost(1),
				Purpose: game.Purpose{Answers: game.AnswerAnimate},
				Effect:  effects.CrewEffect("Aetherflux Car"),
			},
		},
	})
}
