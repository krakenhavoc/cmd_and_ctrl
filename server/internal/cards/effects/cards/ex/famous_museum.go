package cardsex

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Famous Museum — Artifact {3} (Unknown Event, S82 gap7 batch f057, #6479):
//
//	"Whenever a creature you control dies, put an art counter on Famous Museum.
//	 {T}: Add {C}, plus an additional {C} for each art counter on Famous Museum."
//
// The trigger is Wickersmith's Tools' counter on this permanent, off a creature
// you control dying. The mana ability reads the counters at activation (CR 605.3):
// one {C} plus one per art counter, as City of Shadows reads its storage counters.
// An art counter is a free-form counter name (game/counter_types.go).
//
// No simplification.
const famousMuseumCounter = "art"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "f175d659-4f1e-4a72-a6d8-12ec9293db67",
		Name:         "Famous Museum",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WatchingCreaturesLeave(effects.WheneverACreatureYouControlDies("Famous Museum — put an art counter on this artifact",
				effects.Do(effects.CounterOnThis{Kind: famousMuseumCounter, N: 1}))),
		},
		ManaAbilities: []effects.ManaAbility{{
			Cost: effects.ManaAbilityCost{Tap: true},
			ProducedAmount: func(g *game.Game, _, source uuid.UUID) game.ManaAmount {
				c, ok := g.LookupCardForEffect(source)
				if !ok {
					return game.ManaAmount{}
				}
				return game.ManaAmount{Options: []string{"C"}, N: 1 + c.Counters[famousMuseumCounter]}
			},
			Label: "{T}: Add {C}, plus an additional {C} for each art counter on this artifact.",
		}},
	})
}
