package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Stensia — Plane — Innistrad (March of the Machine Commander, S82 gap7
// f003, #6479):
//
//	"Whenever a creature deals damage to one or more players for the
//	 first time each turn, put a +1/+1 counter on it.
//	 Whenever chaos ensues, each creature you control gains "{T}: This
//	 creature deals 1 damage to target player or planeswalker" until end
//	 of turn."
//
// A plane (ADR 0216 §6), "you" being the planar controller (CR 901.6). The
// first watches every creature, any player's, combat or noncombat damage,
// once per creature per turn (F003CreatureDealsDamageToPlayersForTheFirstTimeThisTurn).
// The chaos ability (CR 311.7) grants a catalog bundle until end of turn
// (Flame Fusillade's shape) to the creatures the planar controller
// controls as it resolves (CR 611.2c); the grant outlives the plane.
//
// No simplification.
func init() {
	const ping = "stensia/ping"
	effects.Register(effects.Spec{
		OracleID:     "38bdd034-0375-403c-97ca-6f93a5e12e54",
		Name:         "Stensia",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: ping,
			Activated: []effects.ActivatedAbility{{
				Label:   "{T}: This creature deals 1 damage to target player or planeswalker.",
				Cost:    effects.TapCost(),
				Targets: effects.TargetPlayerOrPlaneswalker(),
				Purpose: effects.ForTargets(effects.DamageToTarget(0, 1)),
				Effect:  effects.SourceDealsDamageToEachLegalTarget(1),
			}},
			Text: "{T}: This creature deals 1 damage to target player or planeswalker.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.F003CreatureDealsDamageToPlayersForTheFirstTimeThisTurn("Stensia — put a +1/+1 counter on it"),
			effects.WheneverChaosEnsues("Stensia — each creature you control gains \"{T}: 1 damage to target player or planeswalker\" until end of turn",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return effects.GrantAbilitiesFor{
						Match:    effects.And(effects.Creature(), effects.YouControl()),
						Keys:     []string{ping},
						Duration: effects.DurationUntilEndOfTurn(ctx),
						Label:    "Stensia — creatures you control gain \"{T}: This creature deals 1 damage to target player or planeswalker\"",
					}.Apply(ctx)
				}),
		},
	})
}
