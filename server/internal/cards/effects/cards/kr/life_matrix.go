package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Life Matrix — Artifact {4} (Legends, S82 OLD batch 873, #5639):
//
//	"{4}, {T}: Put a matrix counter on target creature and that creature gains
//	 'Remove a matrix counter from this creature: Regenerate this creature.'
//	 Activate only during your upkeep."
//
// The grant has no duration, so it lasts as long as the creature stays the same
// permanent (an indefinite layer-6 grant, CR 611.2a); the counter is the granted
// ability's cost, and the regeneration shield (CR 701.19) is made for the
// creature the ability belongs to.
func init() {
	const (
		kind  = "matrix"
		grant = "life-matrix/regenerate"
	)
	effects.Register(effects.Spec{
		OracleID:     "0fd1ddc3-65cc-489f-81b9-6c144843fc67",
		Name:         "Life Matrix",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: grant,
			Activated: []effects.ActivatedAbility{{
				Label:   "Remove a matrix counter from this creature: Regenerate this creature.",
				Purpose: game.Purpose{Answers: game.AnswerSurvive, SurvivesSourceOnly: true},
				Cost:    effects.RemoveCountersFromThis(kind, 1),
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.Regenerate{Target: item.SourceCardID}.Apply(effects.NewContext(g, item))
				},
			}},
			Text: "Remove a matrix counter from this creature: Regenerate this creature.",
		}},
		Activated: []effects.ActivatedAbility{{
			Label:     "{4}, {T}: Put a matrix counter on target creature and that creature gains \"Remove a matrix counter from this creature: Regenerate this creature.\" Activate only during your upkeep.",
			Cost:      effects.Plus(effects.ManaCost("{4}"), effects.TapCost()),
			Condition: effects.DuringYourUpkeep(),
			Targets:   effects.TargetCreature("target creature"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				t, ok := effects.B16FirstLegalTargetCard(ctx)
				if !ok {
					return nil
				}
				if err := (effects.AddCounter{Target: t, Kind: kind, N: 1}).Apply(ctx); err != nil {
					return err
				}
				return effects.GrantAbilitiesFor{
					Target:   t,
					Keys:     []string{grant},
					Duration: game.IndefiniteDuration(),
					Label:    "Life Matrix — it can regenerate",
				}.Apply(ctx)
			},
		}},
	})
}
