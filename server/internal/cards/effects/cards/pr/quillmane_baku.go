package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Quillmane Baku — Creature — Spirit {4}{U}, 3/3:
//
//	"Whenever you cast a Spirit or Arcane spell, you may put a ki
//	 counter on this creature.
//	 {1}, {T}, Remove X ki counters from this creature: Return target
//	 creature with mana value X or less to its owner's hand."
//
// ADR 0109 §9 (#1842). X is the number of ki counters the cost
// removes, announced with the activation (CR 602.2b, 107.3a) before
// the target is chosen, so the target clause is a mana-value bound
// whose input is the counters removed
// (WithManaValueAtMostX().BoundByTheCountersRemoved()), re-checked as
// the ability resolves (CR 608.2b). X may be 0, which returns a
// creature with mana value 0 — a token, most often.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "736168bb-0a5c-4b29-9f82-1319cd112873",
		Name:         "Quillmane Baku",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.WheneverYouCast(effects.Or(effects.Subtype("Spirit"), effects.Subtype("Arcane")),
				"Quillmane Baku — put a ki counter on this creature", effects.PutACounterOnThis("ki")),
				"Quillmane Baku — put a ki counter on it?"),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}, {T}, Remove X ki counters from this creature: Return target creature with mana value X or less to its owner's hand.",
			Purpose: game.Purpose{RemovesByBounce: true},
			Cost:    effects.Plus(effects.ManaCost("{1}"), effects.TapCost(), effects.RemoveCountersXFromThis("ki", 0)),
			Targets: effects.TargetCreature("target creature with mana value X or less").
				WithManaValueAtMostX().BoundByTheCountersRemoved(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				if id, ok := effects.B16FirstLegalTargetCard(ctx); ok {
					return effects.BounceToHand{Target: id}.Apply(ctx)
				}
				return nil
			},
		}},
	})
}
