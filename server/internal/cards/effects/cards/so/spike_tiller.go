package cardsso

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Spike Tiller — Creature — Spike {3}{G}{G}, 0/0 (Time Spiral, #5596):
//
//	"This creature enters with three +1/+1 counters on it.
//	 {2}, Remove a +1/+1 counter from this creature: Put a +1/+1 counter on
//	 target creature.
//	 {2}, Remove a +1/+1 counter from this creature: Target land becomes a 2/2
//	 creature that's still a land. Put a +1/+1 counter on it."
//
// The Spike cycle's entry replacement and counter move (spike_counters.go), and
// a land animation with no stated duration (CR 611.2a): layer 4 adds the
// Creature type (the land keeps its land types and abilities) and layer 7b sets
// 2/2, pinned to that land as the object it is now so it lasts while it stays on
// the battlefield. The counter goes on the same land, after it is a creature, if
// it is still legal as the ability resolves (CR 608.2b).
//
// No simplification.
func init() {
	const name = "Spike Tiller"
	effects.Register(effects.Spec{
		OracleID:     "1efe7ed8-4e4a-48db-b1f2-6dfe349b98f5",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.SpikeEntersWith(name, "three", 3)},
		Activated: []effects.ActivatedAbility{
			effects.SpikeMovesACounter(),
			{
				Label:   "{2}, Remove a +1/+1 counter from this creature: Target land becomes a 2/2 creature that's still a land. Put a +1/+1 counter on it.",
				Purpose: game.Purpose{Answers: game.AnswerAnimate},
				Cost:    effects.Plus(effects.ManaCost("{2}"), effects.RemoveCountersFromThis(game.CounterPlusOne, 1)),
				Targets: effects.TargetPermanent("target land", effects.Land()),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					var land uuid.UUID
					for _, t := range ctx.LegalTargets() {
						if t.Kind == game.TargetCard {
							land = t.ID
							break
						}
					}
					if land == uuid.Nil {
						return nil
					}
					mods := append([]game.Mod{game.AddTypesMod("Creature")}, game.SetBasePTMods(2, 2)...)
					if err := (effects.ScopedEffectFor{
						Target:   land,
						Mods:     mods,
						Duration: g.PinnedTo(game.IndefiniteDuration(), land),
						Label:    "Spike Tiller — a 2/2 creature that's still a land",
					}).Apply(ctx); err != nil {
						return err
					}
					return effects.AddCounter{Target: land, Kind: game.CounterPlusOne, N: 1}.Apply(ctx)
				},
			},
		},
	})
}
