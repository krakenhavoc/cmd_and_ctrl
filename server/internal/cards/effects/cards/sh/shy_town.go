package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Shy Town — Plane — Chicago (Unknown Event, S82 #6479):
//
//	"Whenever you planeswalk here and whenever chaos ensues, for each
//	 opponent, put a shy counter on up to one target creature they control.
//	 That creature becomes a Coward in addition to its other types.
//	 At the beginning of your upkeep, create a 2/2 red Warrior creature token
//	 with haste and "Cowards can't block Warriors.""
//
// A plane (ADR 0216 §6). The first ability is ONE trigger with two
// conditions (WhenYouPlaneswalkToThisOrChaosEnsues) and one "up to one" clause
// per opponent (PerOpponentClauses, Lich's Relic's shape), each bound to its
// opponent. The Coward type is Antarctic Research Base's Plant and The
// Cheetah Planet's Cat: pinned to the creature with no duration. The Warrior
// is a catalog token whose block rule is the Boldwyr Intimidator's.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "05226c5f-1f56-4608-b09a-614d0198ad1b",
		Name:         "Shy Town",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenYouPlaneswalkToThisOrChaosEnsues("Shy Town — for each opponent, put a shy counter on up to one target creature they control; it becomes a Coward in addition to its other types",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, t := range ctx.LegalTargets() {
						if t.Kind != game.TargetCard {
							continue
						}
						if err := (effects.AddCounter{Target: t.ID, Kind: "shy", N: 1}).Apply(ctx); err != nil {
							return err
						}
						if err := (effects.ScopedEffectFor{
							Target:   t.ID,
							Mods:     []game.Mod{game.AddSubtypesMod(ctx.TextSubtype("Coward"))},
							Duration: g.PinnedTo(game.IndefiniteDuration(), t.ID),
							Label:    "Shy Town — a Coward in addition to its other types",
						}).Apply(ctx); err != nil {
							return err
						}
					}
					return nil
				}),
				effects.PerOpponentClauses(game.MaxPlayers-1, "creature", effects.Creature())),
			effects.AtYourUpkeep("Shy Town — create a 2/2 red Warrior creature token with haste and \"Cowards can't block Warriors.\"",
				effects.Do(effects.CreateToken{Template: effects.ShyTownWarriorToken(), N: 1})),
		},
	})
}
